// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2024 Steadybit GmbH

package robot_maintenance

import (
	"embed"
	"github.com/steadybit/advice-kit/go/advice_kit_api"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-scaffold/extadvice/advice_common"
	"github.com/steadybit/extension-scaffold/extrobots"
)

const RobotMaintenanceID = "com.steadybit.extension_scaffold.advice.robot-maintenance"

//go:embed *
var RobotMaintenanceContent embed.FS

func GetAdviceDescriptionRobotMaintenance() advice_kit_api.AdviceDefinition {
	return advice_kit_api.AdviceDefinition{
		Id:                        RobotMaintenanceID,
		Label:                     "Robot maintenance",
		Version:                   extbuild.GetSemverVersionStringOrUnknown(),
		Icon:                      extrobots.TargetIcon,
		Tags:                      &[]string{"robot", "maintenance"},
		AssessmentQueryApplicable: "target.type=\"" + extrobots.TargetType + "\"",
		Status: advice_kit_api.AdviceDefinitionStatus{
			ActionNeeded: advice_kit_api.AdviceDefinitionStatusActionNeeded{
				AssessmentQuery: "robot.needs.maintenance = \"true\"",
				Description: advice_kit_api.AdviceDefinitionStatusActionNeededDescription{
					Instruction: advice_common.ReadAdviceFile(RobotMaintenanceContent, "instructions.md"),
					Motivation:  advice_common.ReadAdviceFile(RobotMaintenanceContent, "motivation.md"),
					Summary:     advice_common.ReadAdviceFile(RobotMaintenanceContent, "action_needed_summary.md"),
				},
			},
			Implemented: advice_kit_api.AdviceDefinitionStatusImplemented{
				Description: advice_kit_api.AdviceDefinitionStatusImplementedDescription{
					Summary: advice_common.ReadAdviceFile(RobotMaintenanceContent, "implemented.md"),
				},
			},
			ValidationNeeded: advice_kit_api.AdviceDefinitionStatusValidationNeeded{
				Description: advice_kit_api.AdviceDefinitionStatusValidationNeededDescription{
					Summary: advice_common.ReadAdviceFile(RobotMaintenanceContent, "validation_needed.md"),
				},
				Validation: new([]advice_kit_api.Validation{
					{
						Id:               RobotMaintenanceID + ".experiment-1",
						Type:             "EXPERIMENT",
						Name:             "Robot maintenance",
						ShortDescription: "Check how ${target.attr('robot.name')} behaves when running a maintenance task.",
						Experiment:       new(advice_kit_api.Experiment(advice_common.ReadAdviceFile(RobotMaintenanceContent, "experiment_robot_maintenance.json"))),
					},
				}),
			},
		},
	}
}
