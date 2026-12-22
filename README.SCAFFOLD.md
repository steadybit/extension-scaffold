# Steadybit extension-scaffold

TODO describe what your extension is doing here from a user perspective.

TODO optionally add your extension to the [Reliability Hub](https://hub.steadybit.com/) by creating
a [pull request](https://github.com/steadybit/reliability-hub-db) and add a link to this README.

## Configuration

| Environment Variable                                      | Helm value                           | Meaning                                                                                                               | Required | Default                 |
|-----------------------------------------------------------|--------------------------------------|-----------------------------------------------------------------------------------------------------------------------|----------|-------------------------|
| `STEADYBIT_EXTENSION_ROBOT_NAMES`                         |                                      | Comma-separated list of discoverable robots                                                                           | yes      | Bender,Terminator,R2-D2 |
| `STEADYBIT_EXTENSION_DISCOVERY_ATTRIBUTES_EXCLUDES_ROBOT` | `discovery.attributes.excludes.robot | List of Robot Attributes which will be excluded during discovery. Checked by key equality and supporting trailing "*" | no       |                         |
| `STEADYBIT_EXTENSION_MAINTENANCE_WINDOW_START`            |                                      | Time of day (HH:MM) from which the maintenance window check lets experiments run                                      | no       | 20:00                   |
| `STEADYBIT_EXTENSION_MAINTENANCE_WINDOW_END`              |                                      | Time of day (HH:MM) at which the maintenance window ends. An end before the start runs over midnight                  | no       | 06:00                   |
| `STEADYBIT_EXTENSION_MAINTENANCE_WINDOW_TIMEZONE`         |                                      | Timezone of the maintenance window, for example `Europe/Berlin`                                                       | no       | UTC                     |
| `STEADYBIT_EXTENSION_CHANGE_TICKET_PROPERTY_KEY`          |                                      | Experiment property the change ticket check reads the ticket from                                                     | no       | changeTicket            |
| `STEADYBIT_EXTENSION_CHANGE_APPROVED_BY_PROPERTY_KEY`     |                                      | Property the change ticket check writes the approver to. Empty writes nothing                                         | no       |                         |
| `STEADYBIT_EXTENSION_SIMULATED_INCIDENT_AFTER`            |                                      | How long after an experiment's start the mock change system reports an incident. `0` never reports one                | no       | 45s                     |

Beyond the settings above, this extension supports the configuration common to all Steadybit
extensions:

- [extension-kit](https://github.com/steadybit/extension-kit#environment-variables) — HTTP and
  health ports, TLS and mutual TLS, unix domain socket, logging, and pprof.
- [Target Filtering](https://github.com/steadybit/discovery-kit/blob/main/docs/target-filtering.md) —
  stop the extension reporting targets you do not want.
- [Group Matching](https://github.com/steadybit/discovery-kit/blob/main/docs/target-enrichment.md#group-matching) —
  tag discovered targets with a group, so enrichment rules only match within it.

## Installation

### Kubernetes

Detailed information about agent and extension installation in kubernetes can also be found in
our [documentation](https://docs.steadybit.com/install-and-configure/install-agent/install-on-kubernetes).

#### Recommended (via agent Helm chart)

All extensions provide a helm chart that is also integrated in the
[helm-chart](https://github.com/steadybit/helm-charts/tree/main/charts/steadybit-agent) of the agent.

You must provide additional values to activate this extension.

```
--set extension-scaffold.enabled=true \
```

Additional configuration options can be found in
the [helm-chart](https://github.com/steadybit/extension-scaffold/blob/main/charts/steadybit-extension-scaffold/values.yaml) of the
extension.

#### Alternative (via own Helm chart)

If you need more control, you can install the extension via its
dedicated [helm-chart](https://github.com/steadybit/extension-scaffold/blob/main/charts/steadybit-extension-scaffold).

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
