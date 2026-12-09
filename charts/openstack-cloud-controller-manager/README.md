# OpenStack Cloud Controller Manager

[OpenStack Cloud Controller Manager by AppsCode](https://github.com/kontainercloud/cloud-provider-openstack) - A Helm chart for the OpenStack cloud controller manager

## TL;DR;

```bash
$ helm repo add appscode https://charts.appscode.com/stable/
$ helm repo update
$ helm search repo appscode/openstack-cloud-controller-manager --version=v0.2.0-ac
$ helm upgrade -i openstack-cloud-controller-manager appscode/openstack-cloud-controller-manager -n kube-system --create-namespace --version=v0.2.0-ac
```

## Introduction

This chart deploys a cloud controller manager on a [Kubernetes](http://kubernetes.io) cluster using the [Helm](https://helm.sh) package manager.

## Prerequisites

- Kubernetes 1.28+

## Installing the Chart

To install/upgrade the chart with the release name `openstack-cloud-controller-manager`:

```bash
$ helm upgrade -i openstack-cloud-controller-manager appscode/openstack-cloud-controller-manager -n kube-system --create-namespace --version=v0.2.0-ac
```

The command deploys a cloud controller manager on the Kubernetes cluster in the default configuration. The [configuration](#configuration) section lists the parameters that can be configured during installation.

> **Tip**: List all releases using `helm list`

## Uninstalling the Chart

To uninstall the `openstack-cloud-controller-manager`:

```bash
$ helm uninstall openstack-cloud-controller-manager -n kube-system
```

The command removes all the Kubernetes components associated with the chart and deletes the release.

## Configuration

The following table lists the configurable parameters of the `openstack-cloud-controller-manager` chart and their default values.

|                    Parameter                     |                                                                                                                  Description                                                                                                                   |                           Default                            |
|--------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------|
| cluster.name                                     |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| loadBalancer.mode                                |                                                                                                                                                                                                                                                | <code>external</code>                                        |
| loadBalancer.rpcServerAddr                       | Address of the load balancer service: host:port or http://host:port. Required. https:// is not supported, the service only serves plaintext HTTP/2.                                                                                            | <code>""</code>                                              |
| loadBalancer.apiKey                              | Bearer token for the load balancer service. No credential is sent when empty.                                                                                                                                                                  | <code>""</code>                                              |
| loadBalancer.tenantID                            | Project the load balancers are created in, a UUID. Defaults to the project of the cloudConfig.global credentials.                                                                                                                              | <code>""</code>                                              |
| loadBalancer.datacenterUUID                      | Datacenter whose load balancer controller builds and manages the load balancers, a UUID with dashes. Required; it is fixed when a load balancer is created.                                                                                    | <code>""</code>                                              |
| loadBalancer.networkID                           | Network and subnet of the workload cluster's nodes, where the load balancers are created. Required, UUIDs. Cluster API reports both in the status of the OpenStackCluster.                                                                     | <code>""</code>                                              |
| loadBalancer.subnetID                            |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| loadBalancer.floatingNetworkID                   | External network the floating IPs are allocated from, a UUID. Required when mode is external, ignored when it is internal.                                                                                                                     | <code>""</code>                                              |
| replicaCount                                     | Number of controller pods. Leader election makes sure only one is active, more than one only shortens the failover.                                                                                                                            | <code>1</code>                                               |
| kubeconfig.secretName                            | Defaults to <cluster.name>-kubeconfig, the Secret Cluster API keeps for the workload cluster.                                                                                                                                                  | <code>""</code>                                              |
| kubeconfig.secretKey                             |                                                                                                                                                                                                                                                | <code>value</code>                                           |
| kubeconfig.mountPath                             |                                                                                                                                                                                                                                                | <code>/etc/kubernetes/occm-kubeconfig</code>                 |
| nameOverride                                     | Override the names of the chart's objects. They default to the release name.                                                                                                                                                                   | <code>""</code>                                              |
| fullnameOverride                                 |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| commonAnnotations                                | # Annotations to apply to all resources                                                                                                                                                                                                        | <code>{}</code>                                              |
| imagePullSecrets                                 | List of secrets to use as image pull secret                                                                                                                                                                                                    | <code>[]</code>                                              |
| image.repository                                 |                                                                                                                                                                                                                                                | <code>ghcr.io/kontainercloud/cloud-provider-openstack</code> |
| image.tag                                        |                                                                                                                                                                                                                                                | <code>"v0.2.0-ac"</code>                                     |
| extraInitContainers                              | Additional containers which are run before the app containers are started.                                                                                                                                                                     | <code>[]</code>                                              |
| extraEnv                                         | Additional environment variables for the cloud-controller-manager.                                                                                                                                                                             | <code>[]</code>                                              |
| resources                                        | Set resources for the controller pod                                                                                                                                                                                                           | <code>{}</code>                                              |
| livenessProbe                                    | Set livenessProbe for the controller pod. Used the same port for servicemonitor metrics                                                                                                                                                        | <code>{}</code>                                              |
| readinessProbe                                   | Set readinessProbe in the same way like livenessProbe                                                                                                                                                                                          | <code>{}</code>                                              |
| hostNetwork                                      | Run the pod in the host network. Only needed when the pod network of the management cluster cannot reach the OpenStack endpoints.                                                                                                              | <code>false</code>                                           |
| dnsPolicy                                        | Set to ClusterFirstWithHostNet if hostNetwork is enabled                                                                                                                                                                                       | <code>ClusterFirst</code>                                    |
| nodeSelector                                     | Set nodeSelector where the controller should run                                                                                                                                                                                               | <code>{}</code>                                              |
| tolerations                                      | Set tolerations for nodes where the controller should run                                                                                                                                                                                      | <code>[]</code>                                              |
| podAnnotations                                   | Optional additional annotations to add to the controller Pods.                                                                                                                                                                                 | <code>{}</code>                                              |
| podLabels                                        | Optional additional labels to add to the controller Pods.                                                                                                                                                                                      | <code>{}</code>                                              |
| podSecurityContext.runAsUser                     |                                                                                                                                                                                                                                                | <code>1001</code>                                            |
| podSecurityContext.seccompProfile.type           |                                                                                                                                                                                                                                                | <code>RuntimeDefault</code>                                  |
| securityContext.readOnlyRootFilesystem           |                                                                                                                                                                                                                                                | <code>true</code>                                            |
| securityContext.seccompProfile.type              |                                                                                                                                                                                                                                                | <code>RuntimeDefault</code>                                  |
| securityContext.allowPrivilegeEscalation         |                                                                                                                                                                                                                                                | <code>false</code>                                           |
| securityContext.runAsNonRoot                     |                                                                                                                                                                                                                                                | <code>true</code>                                            |
| controllerExtraArgs                              | Any extra arguments for openstack-cloud-controller-manager                                                                                                                                                                                     | <code>""</code>                                              |
| serviceMonitor                                   | Create a service monitor for Prometheus Operator                                                                                                                                                                                               | <code>{}</code>                                              |
| secret.enabled                                   |                                                                                                                                                                                                                                                | <code>true</code>                                            |
| secret.create                                    |                                                                                                                                                                                                                                                | <code>true</code>                                            |
| secret.name                                      | Defaults to <cluster.name>-cloud-config.                                                                                                                                                                                                       | <code>""</code>                                              |
| logVerbosityLevel                                | Log verbosity level. See https://github.com/kubernetes/community/blob/master/contributors/devel/sig-instrumentation/logging.md for description of individual verbosity levels.                                                                 | <code>2</code>                                               |
| cloudConfig.global.auth-url                      |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.global.region                        |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.global.username                      |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.global.password                      |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.global.user-domain-name              |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.global.tenant-name                   |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.global.tenant-domain-name            |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.global.application-credential-id     |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.global.application-credential-secret |                                                                                                                                                                                                                                                | <code>""</code>                                              |
| cloudConfig.networking                           |                                                                                                                                                                                                                                                | <code>{}</code>                                              |
| cloudConfig.loadBalancer                         | [LoadBalancer] keys that the loadBalancer values above do not cover, for example lb-method, create-monitor or monitor-delay.                                                                                                                   | <code>{}</code>                                              |
| cloudConfig.blockStorage                         |                                                                                                                                                                                                                                                | <code>{}</code>                                              |
| cloudConfig.metadata                             |                                                                                                                                                                                                                                                | <code>{}</code>                                              |
| cloudConfig.route                                |                                                                                                                                                                                                                                                | <code>{}</code>                                              |
| priorityClassName                                | Allow for specifying internal IP addresses for multiple hostnames hostAliases: - ip: "10.0.0.1" hostnames: - "keystone.hostname.com" # Pod priority settings # ref: https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/ | <code>""</code>                                              |
| extraVolumes                                     | Additional volumes that should be available to the pods:                                                                                                                                                                                       | <code>[]</code>                                              |
| extraVolumeMounts                                | Where the additional volumes should be mounted into the pods:                                                                                                                                                                                  | <code>[]</code>                                              |
| serviceAccountName                               | Defaults to the name of the release.                                                                                                                                                                                                           | <code>""</code>                                              |


Specify each parameter using the `--set key=value[,key=value]` argument to `helm upgrade -i`. For example:

```bash
$ helm upgrade -i openstack-cloud-controller-manager appscode/openstack-cloud-controller-manager -n kube-system --create-namespace --version=v0.2.0-ac --set loadBalancer.mode=external
```

Alternatively, a YAML file that specifies the values for the parameters can be provided while
installing the chart. For example:

```bash
$ helm upgrade -i openstack-cloud-controller-manager appscode/openstack-cloud-controller-manager -n kube-system --create-namespace --version=v0.2.0-ac --values values.yaml
```
