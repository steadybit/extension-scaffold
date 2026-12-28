# Changelog

## Unreleased

- feat: the maintenance window check reads a configured time window and the clock, instead of the experiment name
- feat: new preflight action "Change ticket check" that reads an experiment property, asks a change system, writes a property back to the run and can stop a running experiment
- feat: the simple preflight is gone, and the maintenance window check has the id `com.steadybit.extension_scaffold.preflight.maintenance-window`
- docs: the preflight requests in `README.http` pass the state from one call to the next
- feat: Helm values under `preflight` for the maintenance window and the change ticket check
- fix: the log action no longer treats the message as a format string, so a message without `%s` is logged as it is
- fix: the robot maintenance advice uses the robot icon
- fix: the requests for attribute descriptions and advice in `README.http` use the paths the extension serves
- fix: the GitHub Codespaces setup starts the extension again
- fix: the Helm chart version is 1.1.0, so that `helm install` no longer picks the chart 1.0.32 from January 2025
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.0.26

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.0.25

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: wording of the Log action description, the robot maintenance advice and its instructions
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- alpine 3.24 → 3.25
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- github.com/steadybit/preflight-kit/go/preflight_kit_sdk/v2 v2.2.1 → v2.2.2
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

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
