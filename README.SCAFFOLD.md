# Steadybit extension-scaffold

TODO describe what your extension is doing here from a user perspective.

TODO optionally add your extension to the [Reliability Hub](https://hub.steadybit.com/) by creating
a [pull request](https://github.com/steadybit/reliability-hub-db) and add a link to this README.

## Configuration

| Environment Variable                                      | Helm value                           | Meaning                                                                                                               | Required | Default                 |
|-----------------------------------------------------------|--------------------------------------|-----------------------------------------------------------------------------------------------------------------------|----------|-------------------------|
| `STEADYBIT_EXTENSION_ROBOT_NAMES`                         |                                      | Comma-separated list of discoverable robots                                                                           | yes      | Bender,Terminator,R2-D2 |
| `STEADYBIT_EXTENSION_DISCOVERY_ATTRIBUTES_EXCLUDES_ROBOT` | `discovery.attributes.excludes.robot | List of Robot Attributes which will be excluded during discovery. Checked by key equality and supporting trailing "*" | no       |                         |
| `STEADYBIT_EXTENSION_MAINTENANCE_WINDOW_START`            | `preflight.maintenanceWindow.start` | Time of day (HH:MM) from which the maintenance window check lets experiments run                                      | no       | 20:00                   |
| `STEADYBIT_EXTENSION_MAINTENANCE_WINDOW_END`              | `preflight.maintenanceWindow.end` | Time of day (HH:MM) at which the maintenance window ends. An end before the start runs over midnight                  | no       | 06:00                   |
| `STEADYBIT_EXTENSION_MAINTENANCE_WINDOW_TIMEZONE`         | `preflight.maintenanceWindow.timezone` | Timezone of the maintenance window, for example `Europe/Berlin`                                                       | no       | UTC                     |
| `STEADYBIT_EXTENSION_CHANGE_TICKET_PROPERTY_KEY`          | `preflight.changeTicket.propertyKey` | Experiment property the change ticket check reads the ticket from                                                     | no       | changeTicket            |
| `STEADYBIT_EXTENSION_CHANGE_APPROVED_BY_PROPERTY_KEY`     | `preflight.changeTicket.approvedByPropertyKey` | Property the change ticket check writes the approver to. Empty writes nothing                                         | no       |                         |
| `STEADYBIT_EXTENSION_SIMULATED_INCIDENT_AFTER`            | `preflight.changeTicket.simulatedIncidentAfter` | How long after an experiment's start the mock change system reports an incident. `0` never reports one                | no       | 45s                     |

Beyond the settings above, this extension supports the configuration common to all Steadybit
extensions:

- [extension-kit](https://github.com/steadybit/extension-kit#environment-variables) — HTTP and
  health ports, TLS and mutual TLS, unix domain socket, logging, and pprof.
- [Target Filtering](https://github.com/steadybit/discovery-kit/blob/main/docs/target-filtering.md) —
  stop the extension reporting targets you do not want.
- [Group Matching](https://github.com/steadybit/discovery-kit/blob/main/docs/target-enrichment.md#group-matching) —
  tag discovered targets with a group, so enrichment rules only match within it.

## Installation

TODO this section describes two ways to install the extension on Kubernetes. Only one of them applies to
your extension. Keep that one and delete the other:

- **Extensions maintained by Steadybit** are part of the agent's Helm chart. Keep "Via the agent Helm chart".
- **All other extensions**, such as the one you build for your own organization, are not part of the agent's
  Helm chart. Keep "Via the extension's own Helm chart". You are free to distribute your extension in any other
  way as well; describe it here if you do.

### Kubernetes

Detailed information about agent and extension installation in kubernetes can also be found in
our [documentation](https://docs.steadybit.com/install-and-configure/install-agent/install-on-kubernetes).

#### Via the agent Helm chart (extensions maintained by Steadybit)

The extension is integrated in the
[helm-chart](https://github.com/steadybit/helm-charts/tree/main/charts/steadybit-agent) of the agent.

You must provide additional values to activate this extension.

```
--set extension-scaffold.enabled=true \
```

Additional configuration options can be found in
the [helm-chart](https://github.com/steadybit/extension-scaffold/blob/main/charts/steadybit-extension-scaffold/values.yaml) of the
extension.

If you need more control, you can also install the extension via its own Helm chart, as described below.

#### Via the extension's own Helm chart (all other extensions)

Install the extension via its
dedicated [helm-chart](https://github.com/steadybit/extension-scaffold/blob/main/charts/steadybit-extension-scaffold),
into the namespace of the agent.

TODO the Helm repository below is served from the `gh-pages` branch of your repository. Replace `steadybit.github.io`
with the GitHub Pages host of your organization.

```bash
helm repo add steadybit-extension-scaffold https://steadybit.github.io/extension-scaffold
helm repo update
helm upgrade steadybit-extension-scaffold \
    --install \
    --wait \
    --timeout 5m0s \
    --create-namespace \
    --namespace steadybit-agent \
    steadybit-extension-scaffold/steadybit-extension-scaffold
```

### Linux package

TODO this scaffold builds a container image and a Helm chart, but no Linux package: `build_linux_packages` is
switched off in `.github/workflows/ci.yml`, and there is no packaging configuration. The text below describes how
the extensions maintained by Steadybit are installed, from Steadybit's package repositories. If you package your
extension for Linux hosts yourself, describe here where to get your package and how to install it. If you do not,
delete this section.

Use
our [agent-linux.sh script](https://docs.steadybit.com/install-and-configure/install-agent/install-on-linux-hosts)
to install the extension on your Linux machine. The script will download the latest version of the extension and install
it using the package manager.

After installing, configure the extension by editing `/etc/steadybit/extension-scaffold` and then restart the service.

## Extension registration

Make sure that the extension is registered with the agent. In most cases this is done automatically. See
the [documentation](https://docs.steadybit.com/install-and-configure/install-agent/extension-registration) for more
information about extension registration and how to verify.

## Version and revision

The version and revision of the extension:
- are printed during the startup of the extension
- are added as a Docker label to the image
- are available via the `version.txt`/`revision.txt` files in the root of the image
