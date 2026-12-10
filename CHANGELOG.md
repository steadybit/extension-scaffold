# Changelog

## Unreleased

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: wording of the Log action description, the robot maintenance advice and its instructions
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

## v1.0.24

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: stop passing the unused token to ghcr-cleanup (#206)
- fix: teach quieter logging in the example action
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.0.23

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/extension-kit
- build(deps): bump the steadybit group across 1 directory with 3 updates
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#198)
- ci: restart test environments without the deployer token (#202)
- ci: stop passing unused secrets to the shared workflow (#200)

## v1.0.22

- chore(deps): bump golang.org/x/net to v0.62.0

## v1.0.21

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_api/v2

## v1.0.20

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/extension-kit

## v1.0.19

- Maintenance release

## v1.0.18

- chore(deps): bump golang.org/x/net to v0.61.0

## v1.0.17

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/preflight-kit/go/preflight_kit_api

## v1.0.16

- Add OpenTelemetry tracing support
- Refuse to start when a required parameter is set but empty
- Depend on extension-kit v1.12.1
- Update dependencies

## v1.0.15

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0

## v1.0.14

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.13

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- build(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1
- build(deps): bump golang from 1.26-alpine to 1.27-alpine

## v1.0.12

- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0
- chore(deps): bump steadybit kits and drop Go patch pin (#180)

## v1.0.11

- build(deps): bump github.com/steadybit/preflight-kit/go/preflight_kit_api
- feat: support filtering targets out of discovery

## v1.0.10

- chore(deps): update dependencies

## v1.0.9

- build(deps): bump alpine from 3.23 to 3.24
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- build(deps): bump github.com/steadybit/advice-kit/go/advice_kit_sdk
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- build(deps): bump github.com/steadybit/event-kit/go/event_kit_api
- build(deps): bump github.com/steadybit/extension-kit
- build(deps): bump github.com/steadybit/preflight-kit/go/preflight_kit_sdk/v2
- chore(deps): bump go to 1.26.5 (#175)
- chore(deps): bump go-openapi/swag/loading to fix go mod tidy (#177)
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#164)
- chore: add Claude Code workflows (#169)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- ci: skip build on .trivyignore.yml-only changes [skip ci]
- feat: drop "Monday" from workflow name and add release_type input
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#176)

## v1.0.8

- Update dependencies

## v1.0.7

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.0.6

- Bump Go to 1.26.3
- Update dependencies

## v1.0.5

- Bump Go to 1.25.9
- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.0.4

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.0.3

- Update dependencies

## v1.0.2

- Update dependencies

## v1.0.1

- Update dependencies

## v1.0.0

 - Initial release
