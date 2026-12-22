// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extrobots

import (
	"context"
	"testing"

	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_logAction_Prepare(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    string
	}{
		{name: "inserts the robot name", message: "Hello from %s", want: "Hello from R2-D2"},
		{name: "keeps a message without a placeholder as it is", message: "do maintenance", want: "do maintenance"},
		{name: "does not treat other percent signs as format verbs", message: "100% done", want: "100% done"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action := &logAction{}
			state := action.NewEmptyState()

			result, err := action.Prepare(context.Background(), &state, action_kit_api.PrepareActionRequestBody{
				Target: &action_kit_api.Target{Name: "R2-D2"},
				Config: map[string]interface{}{"message": tt.message},
			})

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, tt.want, state.FormattedMessage)
		})
	}
}
