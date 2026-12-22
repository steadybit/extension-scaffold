// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extpreflight

import (
	"context"
	"fmt"
	"time"
	// Bundles the timezone database, so that timezones other than UTC work in a container image without one.
	_ "time/tzdata"

	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
	"github.com/steadybit/extension-scaffold/config"
	"github.com/steadybit/preflight-kit/go/preflight_kit_api"
	"github.com/steadybit/preflight-kit/go/preflight_kit_sdk/v2"
)

const maintenanceWindowIcon = "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj4KPHBhdGggZD0iTTEyIDIxQzE2Ljk3MDYgMjEgMjEgMTYuOTcwNiAyMSAxMkMyMSA3LjAyOTQ0IDE2Ljk3MDYgMyAxMiAzQzcuMDI5NDQgMyAzIDcuMDI5NDQgMyAxMkMzIDE2Ljk3MDYgNy4wMjk0NCAyMSAxMiAyMVoiIHN0cm9rZT0iIzE4MTgxOCIgc3Ryb2tlLXdpZHRoPSIyIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiLz4KPHBhdGggZD0iTTEyIDYuNzVWMTJINi43NjgwMSIgc3Ryb2tlPSIjMTgxODE4IiBzdHJva2Utd2lkdGg9IjIiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIgc3Ryb2tlLWxpbmVqb2luPSJyb3VuZCIvPgo8L3N2Zz4K"

// MaintenanceWindowPreflight only lets experiments run inside a configured time window.
//
// It is the smallest useful preflight: it needs nothing from the experiment and keeps no state.
// The rule comes from the extension's configuration and the clock. Because it is evaluated on
// every call, it also works for the trigger "While the experiment is running": when the window
// closes during a run, the next check fails and Steadybit cancels the experiment.
type MaintenanceWindowPreflight struct {
	// now is the clock. Tests replace it.
	now func() time.Time
}

// MaintenanceWindowPreflightState is empty: this preflight does not need to remember anything
// between the start and the status call.
type MaintenanceWindowPreflightState struct {
}

func NewMaintenanceWindowPreflight() *MaintenanceWindowPreflight {
	return &MaintenanceWindowPreflight{now: time.Now}
}

// Make sure the preflight implements all required interfaces
var (
	_ preflight_kit_sdk.Preflight[MaintenanceWindowPreflightState] = (*MaintenanceWindowPreflight)(nil)
)

func (preflight *MaintenanceWindowPreflight) Describe() preflight_kit_api.PreflightDescription {
	return preflight_kit_api.PreflightDescription{
		Id: "com.steadybit.extension_scaffold.preflight.maintenance-window",
		// Steadybit ignores changes to a description as long as the version stays the same.
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Label:       "Maintenance window check",
		Description: "Lets experiments run only inside the configured maintenance window.",
		Icon:        extutil.Ptr(maintenanceWindowIcon),
		// The attributes of the experiment's targets that Steadybit should send along. This
		// preflight looks at the clock only, so it asks for none.
		TargetAttributeIncludes: []string{},
		Start:                   preflight_kit_api.MutatingEndpointReference{},
		Status: preflight_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: extutil.Ptr("1s"),
		},
	}
}

func (preflight *MaintenanceWindowPreflight) NewEmptyState() MaintenanceWindowPreflightState {
	return MaintenanceWindowPreflightState{}
}

// Start must answer within a few seconds. There is nothing to prepare here, the decision is made in Status.
func (preflight *MaintenanceWindowPreflight) Start(_ context.Context, _ *MaintenanceWindowPreflightState, _ preflight_kit_api.StartPreflightRequestBody) (*preflight_kit_api.StartResult, error) {
	return &preflight_kit_api.StartResult{}, nil
}

// Status decides. Steadybit calls it until the result says `Completed: true`.
func (preflight *MaintenanceWindowPreflight) Status(_ context.Context, _ *MaintenanceWindowPreflightState) (*preflight_kit_api.StatusResult, error) {
	window, err := parseWindow(config.Config.MaintenanceWindowStart, config.Config.MaintenanceWindowEnd, config.Config.MaintenanceWindowTimezone)
	if err != nil {
		// A returned error is a technical problem: Steadybit shows the preflight as errored, not as failed.
		return nil, err
	}

	now := preflight.now().In(window.location)
	if window.contains(now) {
		return &preflight_kit_api.StatusResult{Completed: true}, nil
	}

	// The rule said no. People read the title and the detail in the experiment run, so say
	// what the rule is and what they can do about it.
	return &preflight_kit_api.StatusResult{
		Completed: true,
		Error: &preflight_kit_api.PreflightKitError{
			Title: "Outside maintenance window",
			Detail: extutil.Ptr(fmt.Sprintf("Experiments may run between %s and %s (%s). It is %s now. Run the experiment inside the window.",
				window.start, window.end, window.location, now.Format("15:04"))),
			Status: extutil.Ptr(preflight_kit_api.Failed),
		},
	}, nil
}

type dailyWindow struct {
	start    string
	end      string
	location *time.Location
}

func parseWindow(start, end, timezone string) (*dailyWindow, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, fmt.Errorf("maintenance window timezone %q is unknown: %w", timezone, err)
	}
	for _, value := range []string{start, end} {
		if _, err := time.Parse("15:04", value); err != nil {
			return nil, fmt.Errorf("maintenance window time %q is not in the format HH:MM: %w", value, err)
		}
	}
	return &dailyWindow{start: start, end: end, location: location}, nil
}

// contains reports whether the time of day of t lies in the window. The start is part of the
// window, the end is not. A window whose end is before its start runs over midnight, and a
// window whose start equals its end covers the whole day.
func (w *dailyWindow) contains(t time.Time) bool {
	timeOfDay := t.Format("15:04")
	if w.start == w.end {
		return true
	}
	if w.start < w.end {
		return w.start <= timeOfDay && timeOfDay < w.end
	}
	return timeOfDay >= w.start || timeOfDay < w.end
}
