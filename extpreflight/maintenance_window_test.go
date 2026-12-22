// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extpreflight

import (
	"context"
	"testing"
	"time"

	"github.com/steadybit/extension-scaffold/config"
	"github.com/steadybit/preflight-kit/go/preflight_kit_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_dailyWindow_contains(t *testing.T) {
	tests := []struct {
		name      string
		start     string
		end       string
		timeOfDay string
		want      bool
	}{
		{name: "inside a window during the day", start: "09:00", end: "17:00", timeOfDay: "12:30", want: true},
		{name: "start is part of the window", start: "09:00", end: "17:00", timeOfDay: "09:00", want: true},
		{name: "end is not part of the window", start: "09:00", end: "17:00", timeOfDay: "17:00", want: false},
		{name: "before a window during the day", start: "09:00", end: "17:00", timeOfDay: "08:59", want: false},
		{name: "late evening in a window over midnight", start: "20:00", end: "06:00", timeOfDay: "23:15", want: true},
		{name: "early morning in a window over midnight", start: "20:00", end: "06:00", timeOfDay: "05:59", want: true},
		{name: "afternoon outside a window over midnight", start: "20:00", end: "06:00", timeOfDay: "14:00", want: false},
		{name: "same start and end covers the whole day", start: "00:00", end: "00:00", timeOfDay: "14:00", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			window, err := parseWindow(tt.start, tt.end, "UTC")
			require.NoError(t, err)
			now, err := time.Parse("2006-01-02 15:04", "2026-01-15 "+tt.timeOfDay)
			require.NoError(t, err)
			assert.Equal(t, tt.want, window.contains(now))
		})
	}
}

func Test_parseWindow_rejects_bad_configuration(t *testing.T) {
	_, err := parseWindow("8pm", "06:00", "UTC")
	assert.ErrorContains(t, err, "HH:MM")

	_, err = parseWindow("20:00", "06:00", "Mars/Olympus_Mons")
	assert.ErrorContains(t, err, "timezone")
}

func Test_MaintenanceWindowPreflight_Status(t *testing.T) {
	config.Config.MaintenanceWindowStart = "20:00"
	config.Config.MaintenanceWindowEnd = "06:00"
	config.Config.MaintenanceWindowTimezone = "Europe/Berlin"

	t.Run("passes inside the window", func(t *testing.T) {
		// 21:30 in Berlin
		preflight := &MaintenanceWindowPreflight{now: func() time.Time { return time.Date(2026, 1, 15, 20, 30, 0, 0, time.UTC) }}

		result, err := preflight.Status(context.Background(), &MaintenanceWindowPreflightState{})

		require.NoError(t, err)
		assert.True(t, result.Completed)
		assert.Nil(t, result.Error)
	})

	t.Run("fails outside the window and says when it is open", func(t *testing.T) {
		// 14:00 in Berlin
		preflight := &MaintenanceWindowPreflight{now: func() time.Time { return time.Date(2026, 1, 15, 13, 0, 0, 0, time.UTC) }}

		result, err := preflight.Status(context.Background(), &MaintenanceWindowPreflightState{})

		require.NoError(t, err)
		assert.True(t, result.Completed)
		require.NotNil(t, result.Error)
		assert.Equal(t, "Outside maintenance window", result.Error.Title)
		assert.Equal(t, preflight_kit_api.Failed, *result.Error.Status)
		assert.Equal(t, "Experiments may run between 20:00 and 06:00 (Europe/Berlin). It is 14:00 now. Run the experiment inside the window.", *result.Error.Detail)
	})

	t.Run("reports a bad configuration as a technical error", func(t *testing.T) {
		config.Config.MaintenanceWindowTimezone = "Mars/Olympus_Mons"
		defer func() { config.Config.MaintenanceWindowTimezone = "Europe/Berlin" }()
		preflight := NewMaintenanceWindowPreflight()

		result, err := preflight.Status(context.Background(), &MaintenanceWindowPreflightState{})

		assert.Nil(t, result)
		assert.Error(t, err)
	})
}
