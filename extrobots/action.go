// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2023 Steadybit GmbH

package extrobots

import (
	"context"
	"fmt"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extconversion"
	"github.com/steadybit/extension-kit/extutil"
	"strings"
)

type logAction struct{}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[LogActionState]           = (*logAction)(nil)
	_ action_kit_sdk.ActionWithStatus[LogActionState] = (*logAction)(nil) // Optional, needed when the action needs a status method
	_ action_kit_sdk.ActionWithStop[LogActionState]   = (*logAction)(nil) // Optional, needed when the action needs a stop method
)

type LogActionState struct {
	FormattedMessage string
}

type LogActionConfig struct {
	Message string
}

func NewLogAction() action_kit_sdk.Action[LogActionState] {
	return &logAction{}
}

func (l *logAction) NewEmptyState() LogActionState {
	return LogActionState{}
}

// Describe returns the action description for the platform with all required information.
func (l *logAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.log", TargetType),
		Label:       "Log",
		Description: "Logs a message for the robot to the extension's console.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(TargetIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			// The target type this action is for
			TargetType: TargetType,
			// You can provide a list of target templates to help the user select targets.
			// A template can be used to pre-fill a selection
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label: "Robot name",
					Query: "robot.name=\"\"",
				},
			}),
		}),
		// Used to categorize the actions in the UI
		Technology: new("Scaffold"),
		//Optional sub-category
		Category: new("Robots"),

		// To clarify the purpose of the action, you can set a kind.
		//   Attack: Will cause harm to targets
		//   Check: Will perform checks on the targets
		//   LoadTest: Will perform load tests on the targets
		//   Other
		Kind: action_kit_api.Other,

		// How the action is controlled over time.
		//   External: The agent takes care and calls stop then the time has passed. Requires a duration parameter. Use this when the duration is known in advance.
		//   Internal: The action has to implement the status endpoint to signal when the action is done. Use this when the duration is not known in advance.
		//   Instantaneous: The action is done immediately. Use this for actions that happen immediately, e.g. a reboot.
		TimeControl: action_kit_api.TimeControlExternal,

		// The parameters for the action
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Duration",
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("10s"),
				Required:     new(true),
				Order:        new(0),
			},
			{
				Name:         "message",
				Label:        "Message",
				Description:  new("What should we log to the console? Use %s to insert the robot name."),
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new("Hello from %s"),
				Required:     new(true),
				Order:        new(0),
			},
		},
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("1s"),
		}),
		Stop: new(action_kit_api.MutatingEndpointReference{}),
	}
}

// Prepare is called before the action is started.
// It can be used to validate the parameters and prepare the action.
// It must not cause any harmful effects.
// The passed in state is included in the subsequent calls to start/status/stop.
// So the state should contain all information needed to execute the action and even more important: to be able to stop it.
func (l *logAction) Prepare(_ context.Context, state *LogActionState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	var config LogActionConfig
	if err := extconversion.Convert(request.Config, &config); err != nil {
		return nil, extension_kit.ToError("Failed to unmarshal the config", err)
	}

	state.FormattedMessage = formatMessage(config.Message, request.Target.Name)
	log.Info().Str("message", state.FormattedMessage).Msg("Logging in log action **prepare**")

	return &action_kit_api.PrepareResult{
		// Messages show up in the experiment run's log on the platform, where users and Steadybuddy read them.
		// The zerolog lines above only go to this extension's own log.
		Messages: new([]action_kit_api.Message{
			{
				Level:   extutil.Ptr(action_kit_api.Info),
				Message: fmt.Sprintf("Prepared logging \"%s\"", state.FormattedMessage),
			},
		})}, nil
}

// Start is called to start the action
// You can mutate the state here.
// You can use the result to return messages/errors/metrics or artifacts
func (l *logAction) Start(_ context.Context, state *LogActionState) (*action_kit_api.StartResult, error) {
	log.Info().Str("message", state.FormattedMessage).Msg("Logging in log action **start**")

	return &action_kit_api.StartResult{
		// Messages show up in the experiment run's log on the platform.
		Messages: new([]action_kit_api.Message{
			{
				Level:   extutil.Ptr(action_kit_api.Info),
				Message: fmt.Sprintf("Started logging \"%s\"", state.FormattedMessage),
			},
		})}, nil
}

// Status is optional.
// If you implement that it will be called periodically to check the status of the action.
// You can use the result to signal that the action is done and to return messages/errors/metrics or artifacts
// Status runs on every call interval (here every second), so log at debug level and only return
// Messages when something changed: each Message is a line in the experiment run's log.
func (l *logAction) Status(_ context.Context, state *LogActionState) (*action_kit_api.StatusResult, error) {
	log.Debug().Str("message", state.FormattedMessage).Msg("Logging in log action **status**")

	return &action_kit_api.StatusResult{
		//indicate that the action is still running
		Completed: false,
	}, nil
}

// Stop is called to stop the action
// It will be called even if the start method did not complete successfully.
// It should be implemented in an idempotent way, as the agent might retry if the stop method times out.
// You can use the result to return messages/errors/metrics or artifacts
func (l *logAction) Stop(_ context.Context, state *LogActionState) (*action_kit_api.StopResult, error) {
	log.Info().Str("message", state.FormattedMessage).Msg("Logging in log action **stop**")

	return &action_kit_api.StopResult{
		// Messages show up in the experiment run's log on the platform.
		Messages: new([]action_kit_api.Message{
			{
				Level:   extutil.Ptr(action_kit_api.Info),
				Message: fmt.Sprintf("Stopped logging \"%s\"", state.FormattedMessage),
			},
		})}, nil
}

// formatMessage inserts the robot name wherever the message says %s. The message is typed by the
// user, so it must not be used as a format string: a message without %s, or with another verb,
// would end up in the log with fmt's error markers.
func formatMessage(message string, robotName string) string {
	return strings.ReplaceAll(message, "%s", robotName)
}
