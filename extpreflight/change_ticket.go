// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extpreflight

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
	"github.com/steadybit/extension-scaffold/config"
	"github.com/steadybit/preflight-kit/go/preflight_kit_api"
	"github.com/steadybit/preflight-kit/go/preflight_kit_sdk/v2"
)

const changeTicketIcon = "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj4KPHBhdGggZD0iTTYgM0gxNEwxOCA3VjIxSDZWM1oiIHN0cm9rZT0iIzE4MTgxOCIgc3Ryb2tlLXdpZHRoPSIyIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiLz4KPHBhdGggZD0iTTkgMTMuNUwxMSAxNS41TDE1IDExLjUiIHN0cm9rZT0iIzE4MTgxOCIgc3Ryb2tlLXdpZHRoPSIyIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiLz4KPC9zdmc+Cg=="

// ChangeTicketPreflight only lets experiments run that carry an approved change ticket.
//
// It shows what a preflight can do with the experiment run it is asked about:
//
//   - read an experiment property (the change ticket),
//   - keep state between the start and the status calls,
//   - write a property back to the run (who approved the ticket),
//   - stop a running experiment when it is used with the trigger "While the experiment is running"
//     (an incident opened during the run),
//   - tell a "no" (failed) from a technical problem (errored).
type ChangeTicketPreflight struct {
	changes changeSystem
	// now is the clock. Tests replace it.
	now func() time.Time
}

// ChangeTicketPreflightState is what the preflight remembers between the calls of one execution.
//
// The preflight keeps nothing itself. Steadybit sends the state returned by one call along with
// the next call, so the preflight also works when the extension restarts or runs with several
// replicas. Only exported fields are part of the state. (For a preflight with a cancel endpoint,
// the SDK remembers the state of the executions in progress, to cancel them when the extension
// shuts down.)
type ChangeTicketPreflightState struct {
	TicketId string
	// ExperimentStarted is when the experiment run started. It is not set for a check before the start.
	ExperimentStarted *time.Time
}

func NewChangeTicketPreflight() *ChangeTicketPreflight {
	return &ChangeTicketPreflight{
		changes: &mockChangeSystem{incidentAfter: config.Config.SimulatedIncidentAfter},
		now:     time.Now,
	}
}

// Make sure the preflight implements all required interfaces
var (
	_ preflight_kit_sdk.Preflight[ChangeTicketPreflightState]           = (*ChangeTicketPreflight)(nil)
	_ preflight_kit_sdk.PreflightWithCancel[ChangeTicketPreflightState] = (*ChangeTicketPreflight)(nil)
)

func (preflight *ChangeTicketPreflight) Describe() preflight_kit_api.PreflightDescription {
	return preflight_kit_api.PreflightDescription{
		Id: "com.steadybit.extension_scaffold.preflight.change-ticket",
		// Steadybit ignores changes to a description as long as the version stays the same.
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Label:       "Change ticket check",
		Description: "Lets experiments run only with an approved change ticket, and stops them when an incident opens.",
		Icon:        extutil.Ptr(changeTicketIcon),
		// The attributes of the experiment's targets that Steadybit should send along. This
		// preflight decides on the experiment's properties, so it asks for none.
		TargetAttributeIncludes: []string{},
		Start:                   preflight_kit_api.MutatingEndpointReference{},
		Status: preflight_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: extutil.Ptr("1s"),
		},
		// Declaring the cancel endpoint is optional. Steadybit calls it at the end of every execution
		// of the preflight, whether it passed, said no, or was abandoned half way.
		Cancel: &preflight_kit_api.MutatingEndpointReference{},
	}
}

func (preflight *ChangeTicketPreflight) NewEmptyState() ChangeTicketPreflightState {
	return ChangeTicketPreflightState{}
}

// Start receives the experiment run. It must answer within a few seconds, so it only checks
// what it can decide right away and remembers the rest for Status.
func (preflight *ChangeTicketPreflight) Start(_ context.Context, state *ChangeTicketPreflightState, request preflight_kit_api.StartPreflightRequestBody) (*preflight_kit_api.StartResult, error) {
	propertyKey := config.Config.ChangeTicketPropertyKey
	ticketId := readTextProperty(request.ExperimentExecution.Properties, propertyKey)
	if ticketId == "" {
		// An error in the result with the status failed means: the check worked, and the answer is no.
		return &preflight_kit_api.StartResult{
			Error: &preflight_kit_api.PreflightKitError{
				Title:  "No change ticket",
				Detail: extutil.Ptr(fmt.Sprintf("Set the property %q of the experiment to an approved change ticket, for example CHG-1001. If the experiment has no such property, ask an admin to create it under Settings > Properties.", propertyKey)),
				Status: extutil.Ptr(preflight_kit_api.Failed),
			},
		}, nil
	}

	state.TicketId = ticketId
	// With the trigger "While the experiment is running", Steadybit starts a new execution of this
	// preflight at every interval. The run's start time tells such a check from the one before the start.
	state.ExperimentStarted = request.ExperimentExecution.Started
	return &preflight_kit_api.StartResult{}, nil
}

// Status decides. Steadybit calls it at the call interval until the result says `Completed: true`,
// which this preflight does with its first answer.
func (preflight *ChangeTicketPreflight) Status(_ context.Context, state *ChangeTicketPreflightState) (*preflight_kit_api.StatusResult, error) {
	if state.ExperimentStarted != nil && preflight.changes.hasOpenIncident(preflight.now().Sub(*state.ExperimentStarted)) {
		return failed("Incident opened during the run", "The change system reports an open incident. Experiments stop until it is resolved."), nil
	}

	ticket, err := preflight.changes.lookup(state.TicketId)
	if err != nil {
		// A returned error is a technical problem: Steadybit shows the preflight as errored, not as failed.
		return nil, extension_kit.ToError(fmt.Sprintf("Failed to look up change ticket %s", state.TicketId), err)
	}

	switch ticket.Status {
	case changeTicketPending:
		// The ticket has to be approved when the experiment starts, so a pending ticket is a no. A
		// preflight that can get its answer within seconds may instead return `Completed: false`:
		// Steadybit then calls Status again, until the preflight times out.
		return failed("Change ticket not approved yet", fmt.Sprintf("Change ticket %s is waiting for approval. Run the experiment once it is approved.", state.TicketId)), nil
	case changeTicketApproved:
		return preflight.approved(state, ticket), nil
	case changeTicketRejected:
		return failed("Change ticket rejected", fmt.Sprintf("Change ticket %s was rejected. Use a ticket that is approved.", state.TicketId)), nil
	default:
		return failed("Change ticket not found", fmt.Sprintf("The change system does not know the ticket %s. Check the value of the property %q.", state.TicketId, config.Config.ChangeTicketPropertyKey)), nil
	}
}

func (preflight *ChangeTicketPreflight) approved(state *ChangeTicketPreflightState, ticket changeTicket) *preflight_kit_api.StatusResult {
	result := &preflight_kit_api.StatusResult{
		Completed: true,
		// The summary is shown with the preflight in the experiment run.
		Summary: &preflight_kit_api.Summary{
			Level: preflight_kit_api.SummaryLevelInfo,
			Text:  fmt.Sprintf("Change ticket %s is approved by %s.", state.TicketId, ticket.ApprovedBy),
		},
	}

	// Write who approved the ticket to the run, once, with the check before the start. This is off
	// until a property key is configured: the property must exist in Steadybit and be editable in
	// the experiment run, otherwise Steadybit rejects the update and the preflight counts as errored.
	if key := config.Config.ChangeApprovedByPropertyKey; key != "" && state.ExperimentStarted == nil {
		result.Modifications = &preflight_kit_api.ExecutionModifications{
			preflight_kit_api.ExecutionModificationSetPropertyValue{
				Type:        preflight_kit_api.SetPropertyValue,
				PropertyKey: key,
				Value:       ticket.ApprovedBy,
			},
		}
	}
	return result
}

// Cancel is called at the end of every execution: after an answer, and also when Steadybit no
// longer needs one, for example because the experiment was canceled. A preflight that reserved
// something in Start, or that started work elsewhere, releases it here.
func (preflight *ChangeTicketPreflight) Cancel(_ context.Context, state *ChangeTicketPreflightState) (*preflight_kit_api.CancelResult, error) {
	log.Debug().Msgf("Change ticket check for %s ended. Nothing to clean up.", state.TicketId)
	return &preflight_kit_api.CancelResult{}, nil
}

func failed(title string, detail string) *preflight_kit_api.StatusResult {
	return &preflight_kit_api.StatusResult{
		Completed: true,
		Error: &preflight_kit_api.PreflightKitError{
			Title:  title,
			Detail: extutil.Ptr(detail),
			Status: extutil.Ptr(preflight_kit_api.Failed),
		},
	}
}

// readTextProperty returns the value of an experiment property as trimmed text, or "" when the
// experiment does not have it.
func readTextProperty(properties *map[string]interface{}, key string) string {
	if properties == nil {
		return ""
	}
	value, ok := (*properties)[key]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
