// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extpreflight

import (
	"context"
	"testing"
	"time"

	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extutil"
	"github.com/steadybit/extension-scaffold/config"
	"github.com/steadybit/preflight-kit/go/preflight_kit_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testNow = time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)

func newTestChangeTicketPreflight(incidentAfter time.Duration) *ChangeTicketPreflight {
	config.Config.ChangeTicketPropertyKey = "changeTicket"
	config.Config.ChangeApprovedByPropertyKey = "changeApprovedBy"
	return &ChangeTicketPreflight{
		changes: &mockChangeSystem{incidentAfter: incidentAfter},
		now:     func() time.Time { return testNow },
	}
}

func startRequest(properties map[string]interface{}, started *time.Time) preflight_kit_api.StartPreflightRequestBody {
	return preflight_kit_api.StartPreflightRequestBody{
		ExperimentExecution: preflight_kit_api.ExperimentExecutionAO{
			Properties: &properties,
			Started:    started,
		},
	}
}

func Test_ChangeTicketPreflight_Start(t *testing.T) {
	t.Run("fails without a change ticket", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)
		state := preflight.NewEmptyState()

		result, err := preflight.Start(context.Background(), &state, startRequest(map[string]interface{}{"changeTicket": "  "}, nil))

		require.NoError(t, err)
		require.NotNil(t, result.Error)
		assert.Equal(t, "No change ticket", result.Error.Title)
		assert.Equal(t, "Set the property \"changeTicket\" of the experiment to an approved change ticket, for example CHG-1001. If the experiment has no such property, ask an admin to create it under Settings > Properties.", *result.Error.Detail)
		assert.Equal(t, preflight_kit_api.Failed, *result.Error.Status)
	})

	t.Run("fails when the experiment has no properties at all", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)
		state := preflight.NewEmptyState()

		result, err := preflight.Start(context.Background(), &state, preflight_kit_api.StartPreflightRequestBody{})

		require.NoError(t, err)
		require.NotNil(t, result.Error)
	})

	t.Run("remembers the ticket for the status calls", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)
		state := preflight.NewEmptyState()

		result, err := preflight.Start(context.Background(), &state, startRequest(map[string]interface{}{"changeTicket": " CHG-1001 "}, nil))

		require.NoError(t, err)
		assert.Nil(t, result.Error)
		assert.Equal(t, "CHG-1001", state.TicketId)
		assert.Nil(t, state.ExperimentStarted)
	})
}

func Test_ChangeTicketPreflight_Status(t *testing.T) {
	t.Run("passes with an approved ticket and writes the approver to the run", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)
		state := ChangeTicketPreflightState{TicketId: "CHG-1001"}

		result, err := preflight.Status(context.Background(), &state)

		require.NoError(t, err)
		assert.True(t, result.Completed)
		assert.Nil(t, result.Error)
		assert.Equal(t, "Change ticket CHG-1001 is approved by Change Advisory Board.", result.Summary.Text)
		require.NotNil(t, result.Modifications)
		assert.Equal(t, preflight_kit_api.ExecutionModifications{
			preflight_kit_api.ExecutionModificationSetPropertyValue{
				Type:        preflight_kit_api.SetPropertyValue,
				PropertyKey: "changeApprovedBy",
				Value:       "Change Advisory Board",
			},
		}, *result.Modifications)
	})

	t.Run("writes nothing back when no property key is configured", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)
		config.Config.ChangeApprovedByPropertyKey = ""
		state := ChangeTicketPreflightState{TicketId: "CHG-1001"}

		result, err := preflight.Status(context.Background(), &state)

		require.NoError(t, err)
		assert.True(t, result.Completed)
		assert.Nil(t, result.Modifications)
	})

	t.Run("fails with a ticket that is not approved yet", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)

		result, err := preflight.Status(context.Background(), &ChangeTicketPreflightState{TicketId: "CHG-1002"})

		require.NoError(t, err)
		assert.True(t, result.Completed)
		assert.Equal(t, "Change ticket not approved yet", result.Error.Title)
		assert.Equal(t, preflight_kit_api.Failed, *result.Error.Status)
	})

	t.Run("fails with a rejected ticket", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)

		result, err := preflight.Status(context.Background(), &ChangeTicketPreflightState{TicketId: "CHG-1003"})

		require.NoError(t, err)
		assert.True(t, result.Completed)
		assert.Equal(t, "Change ticket rejected", result.Error.Title)
		assert.Equal(t, preflight_kit_api.Failed, *result.Error.Status)
	})

	t.Run("fails with a ticket the change system does not know", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)

		result, err := preflight.Status(context.Background(), &ChangeTicketPreflightState{TicketId: "JIRA-1"})

		require.NoError(t, err)
		assert.Equal(t, "Change ticket not found", result.Error.Title)
	})

	t.Run("reports an unreachable change system as a technical error", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)

		result, err := preflight.Status(context.Background(), &ChangeTicketPreflightState{TicketId: "CHG-9999"})

		assert.Nil(t, result)
		// The SDK looks for a pointer, as checked here. Anything else it shows as "Failed to read preflight status".
		var extensionError *extension_kit.ExtensionError
		require.ErrorAs(t, err, &extensionError)
		assert.Equal(t, "Failed to look up change ticket CHG-9999", extensionError.Title)
		assert.Equal(t, "change system did not answer", *extensionError.Detail)
	})
}

func Test_ChangeTicketPreflight_Status_while_the_experiment_is_running(t *testing.T) {
	t.Run("passes without writing to the run again", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(45 * time.Second)
		state := ChangeTicketPreflightState{TicketId: "CHG-1001", ExperimentStarted: extutil.Ptr(testNow.Add(-30 * time.Second))}

		result, err := preflight.Status(context.Background(), &state)

		require.NoError(t, err)
		assert.True(t, result.Completed)
		assert.Nil(t, result.Error)
		assert.Nil(t, result.Modifications)
	})

	t.Run("fails once the simulated incident is open", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(45 * time.Second)
		state := ChangeTicketPreflightState{TicketId: "CHG-1001", ExperimentStarted: extutil.Ptr(testNow.Add(-50 * time.Second))}

		result, err := preflight.Status(context.Background(), &state)

		require.NoError(t, err)
		assert.True(t, result.Completed)
		assert.Equal(t, "Incident opened during the run", result.Error.Title)
		assert.Equal(t, preflight_kit_api.Failed, *result.Error.Status)
	})

	t.Run("never reports an incident when the simulation is off", func(t *testing.T) {
		preflight := newTestChangeTicketPreflight(0)
		state := ChangeTicketPreflightState{TicketId: "CHG-1001", ExperimentStarted: extutil.Ptr(testNow.Add(-2 * time.Hour))}

		result, err := preflight.Status(context.Background(), &state)

		require.NoError(t, err)
		assert.Nil(t, result.Error)
	})
}
