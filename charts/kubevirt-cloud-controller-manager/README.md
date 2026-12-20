# KubeVirt Cloud Controller Manager

[KubeVirt Cloud Controller Manager by AppsCode](https://github.com/kontainercloud/cloud-provider-kubevirt) - A Helm chart for the KubeVirt cloud controller manager

## TL;DR;

```bash
$ helm repo add appscode https://charts.appscode.com/stable/
$ helm repo update
$ helm search repo appscode/kubevirt-cloud-controller-manager --version=v0.3.0-ac
$ helm upgrade -i kubevirt-cloud-controller-manager appscode/kubevirt-cloud-controller-manager -n kubevirt-ccm-system --create-namespace --version=v0.3.0-ac
```

## Introduction

This chart deploys a cloud controller manager on a [Kubernetes](http://kubernetes.io) cluster using the [Helm](https://helm.sh) package manager.

## Prerequisites

- Kubernetes 1.28+

## Installing the Chart

To install/upgrade the chart with the release name `kubevirt-cloud-controller-manager`:

```bash
$ helm upgrade -i kubevirt-cloud-controller-manager appscode/kubevirt-cloud-controller-manager -n kubevirt-ccm-system --create-namespace --version=v0.3.0-ac
```

The command deploys a cloud controller manager on the Kubernetes cluster in the default configuration. The [configuration](#configuration) section lists the parameters that can be configured during installation.

> **Tip**: List all releases using `helm list`

## Uninstalling the Chart

To uninstall the `kubevirt-cloud-controller-manager`:

```bash
$ helm uninstall kubevirt-cloud-controller-manager -n kubevirt-ccm-system
```

The command removes all the Kubernetes components associated with the chart and deletes the release.

## Configuration

The following table lists the configurable parameters of the `kubevirt-cloud-controller-manager` chart and their default values.

|                   Parameter                   |                                                                                                                                                 Description                                                                                                                                                 |                           Default                           |
|-----------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------|
| image.repository                              |                                                                                                                                                                                                                                                                                                             | <code>ghcr.io/kontainercloud/cloud-provider-kubevirt</code> |
| image.tag                                     |                                                                                                                                                                                                                                                                                                             | <code>v0.3.0-ac</code>                                      |
| image.pullPolicy                              |                                                                                                                                                                                                                                                                                                             | <code>IfNotPresent</code>                                   |
| resources.requests.cpu                        |                                                                                                                                                                                                                                                                                                             | <code>100m</code>                                           |
| resources.requests.memory                     |                                                                                                                                                                                                                                                                                                             | <code>128Mi</code>                                          |
| resources.limits                              |                                                                                                                                                                                                                                                                                                             | <code>{}</code>                                             |
| cloudConfig.loadBalancer.creationPollInterval |                                                                                                                                                                                                                                                                                                             | <code>5</code>                                              |
| cloudConfig.loadBalancer.creationPollTimeout  |                                                                                                                                                                                                                                                                                                             | <code>120</code>                                            |
| cloudConfig.instancesV2.enabled               |                                                                                                                                                                                                                                                                                                             | <code>true</code>                                           |
| cloudConfig.instancesV2.zoneAndRegionEnabled  |                                                                                                                                                                                                                                                                                                             | <code>false</code>                                          |
| rpcServerAddr                                 | LoadBalancer API gRPC endpoint. Either "host:port" or "https://host:port"; it is always dialed over TLS, so http:// is rejected.                                                                                                                                                                            | <code>""</code>                                             |
| rpcCA                                         | How the LoadBalancer API certificate is checked when rpcServerAddr is set; set exactly one of rpcCA and rpcInsecureSkipVerify. PEM CA certificate(s) the LoadBalancer API certificate is verified against. The chart stores it in the Secret <clusterName>-lbapi-ca in the release namespace and mounts it. | <code>""</code>                                             |
| rpcInsecureSkipVerify                         | Use TLS without verifying the LoadBalancer API certificate.                                                                                                                                                                                                                                                 | <code>false</code>                                          |
| rpcKeepAlive                                  |                                                                                                                                                                                                                                                                                                             | <code>30</code>                                             |
| rpcRetryMax                                   |                                                                                                                                                                                                                                                                                                             | <code>3</code>                                              |
| networkID                                     |                                                                                                                                                                                                                                                                                                             | <code>""</code>                                             |
| subnetID                                      |                                                                                                                                                                                                                                                                                                             | <code>""</code>                                             |
| fipNetworkID                                  |                                                                                                                                                                                                                                                                                                             | <code>""</code>                                             |
| ipType                                        |                                                                                                                                                                                                                                                                                                             | <code>"external" # internal, external, both</code>          |
| tenantID                                      |                                                                                                                                                                                                                                                                                                             | <code>""</code>                                             |
| datacenterUUID                                | UUID of the datacenter whose loadbalancer-controller manages the LBs created by this CCM. Required when rpcServerAddr is set.                                                                                                                                                                               | <code>""</code>                                             |
| serviceAccount.create                         |                                                                                                                                                                                                                                                                                                             | <code>true</code>                                           |
| serviceAccount.name                           |                                                                                                                                                                                                                                                                                                             | <code>cloud-controller-manager</code>                       |
| role.nonResourceURLs                          |                                                                                                                                                                                                                                                                                                             | <code>[]</code>                                             |
| clusterName                                   | Name of the managed cluster, passed as --cluster-name. It names the kubeconfig Secret (<clusterName>-kubeconfig) and the load balancers, so it must be unique among the clusters sharing a project. Defaults to the release name.                                                                           | <code>""</code>                                             |
| onlyServiceController                         | when true, disables node and route controllers, keeping only loadbalancer (service) + EPS controllers                                                                                                                                                                                                       | <code>false</code>                                          |
| concurrentServiceSyncs                        | number of services to sync concurrently (default 1, set >1 for parallel LB creation)                                                                                                                                                                                                                        | <code>1</code>                                              |
| apiKey                                        | API key for authenticating with the RPC server, empty = no auth                                                                                                                                                                                                                                             | <code>""</code>                                             |


Specify each parameter using the `--set key=value[,key=value]` argument to `helm upgrade -i`. For example:

```bash
$ helm upgrade -i kubevirt-cloud-controller-manager appscode/kubevirt-cloud-controller-manager -n kubevirt-ccm-system --create-namespace --version=v0.3.0-ac --set image.repository=ghcr.io/kontainercloud/cloud-provider-kubevirt
```

Alternatively, a YAML file that specifies the values for the parameters can be provided while
installing the chart. For example:

```bash
$ helm upgrade -i kubevirt-cloud-controller-manager appscode/kubevirt-cloud-controller-manager -n kubevirt-ccm-system --create-namespace --version=v0.3.0-ac --values values.yaml
```
