// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2023 Steadybit GmbH

package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/advice-kit/go/advice_kit_sdk"
)

// Specification is the configuration specification for the extension. Configuration values can be applied
// through environment variables. Learn more through the documentation of the envconfig package.
// https://github.com/kelseyhightower/envconfig
type Specification struct {
	// This is just a sample configuration value. You can remove it. To be set, you would set the environment
	// variable STEADYBIT_EXTENSION_ROBOT_NAMES="R2-D2,C-3PO".
	RobotNames []string `json:"robotNames" split_words:"true" required:"true" default:"Bender,Terminator,R2-D2"`
	// variable STEADYBIT_EXTENSION_DISCOVERY_ATTRIBUTES_EXCLUDES_ROBOT="robot.label.a,robot.tags.*".
	DiscoveryAttributesExcludesRobot []string `json:"discoveryAttributesExcludesRobot" split_words:"true" required:"false"`
	// variable STEADYBIT_EXTENSION_ACTIVE_ADVICE_LIST="robot_maintenance". To activate all advice, set the value to "*". To exclude some advice, set the value to e.g. "com.steadybit.extension_scaffold.advice.robot-maintenance".
	advice_kit_sdk.AdviceConfig
	// The maintenance window preflight lets experiments run between these two times of day (HH:MM) in the
	// given timezone. A window whose end is before its start runs over midnight. To be set through the
	// variables STEADYBIT_EXTENSION_MAINTENANCE_WINDOW_START, ..._END and ..._TIMEZONE.
	MaintenanceWindowStart    string `json:"maintenanceWindowStart" split_words:"true" required:"false" default:"20:00"`
	MaintenanceWindowEnd      string `json:"maintenanceWindowEnd" split_words:"true" required:"false" default:"06:00"`
	MaintenanceWindowTimezone string `json:"maintenanceWindowTimezone" split_words:"true" required:"false" default:"UTC"`
	// The change ticket preflight reads the ticket from the experiment property with this key.
	// variable STEADYBIT_EXTENSION_CHANGE_TICKET_PROPERTY_KEY="changeTicket".
	ChangeTicketPropertyKey string `json:"changeTicketPropertyKey" split_words:"true" required:"false" default:"changeTicket"`
	// The change ticket preflight writes who approved the ticket to the property with this key. Empty by
	// default, which writes nothing: the property must exist in Steadybit and be editable in the experiment
	// run. variable STEADYBIT_EXTENSION_CHANGE_APPROVED_BY_PROPERTY_KEY="changeApprovedBy".
	ChangeApprovedByPropertyKey string `json:"changeApprovedByPropertyKey" split_words:"true" required:"false"`
	// The mock change system reports an incident this long after an experiment started, so that you can
	// watch a preflight cancel a running experiment. It only has an effect when the change ticket check is
	// used with the trigger "While the experiment is running". Set it to 0 to never report an incident.
	// variable STEADYBIT_EXTENSION_SIMULATED_INCIDENT_AFTER="45s".
	SimulatedIncidentAfter time.Duration `json:"simulatedIncidentAfter" split_words:"true" required:"false" default:"45s"`
}

var (
	Config Specification
)

func ParseConfiguration() {
	err := envconfig.Process("steadybit_extension", &Config)
	if err != nil {
		log.Fatal().Err(err).Msgf("Failed to parse configuration from environment.")
	}
}

func ValidateConfiguration() {
	// envconfig's `required:"true"` only checks that the variable is *set*: an empty
	// value satisfies it, so the extension would start with a blank configuration and
	// fail much later against the target system. Reject blank values here instead.
	if len(Config.RobotNames) == 0 {
		log.Fatal().Msg("STEADYBIT_EXTENSION_ROBOT_NAMES must not be empty.")
	}
}
