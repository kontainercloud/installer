# LoadBalancer Controller

[LoadBalancer Controller by AppsCode](https://github.com/kontainercloud/installer) - A Helm chart for the LoadBalancer Controller (loadbalancer-controller + keepalived-grpc)

## TL;DR;

```bash
$ helm repo add appscode https://charts.appscode.com/stable/
$ helm repo update
$ helm search repo appscode/loadbalancer-controller --version=v0.2.0-ac
$ helm upgrade -i loadbalancer-controller appscode/loadbalancer-controller -n loadbalancer-controller --create-namespace --version=v0.2.0-ac
```

## Introduction

This chart deploys a LoadBalancer controller on a [Kubernetes](http://kubernetes.io) cluster using the [Helm](https://helm.sh) package manager.

## Prerequisites

- Kubernetes 1.34–1.37 for Envoy Gateway v1.10.0

## Installing the Chart

To install/upgrade the chart with the release name `loadbalancer-controller`:

```bash
$ helm upgrade -i loadbalancer-controller appscode/loadbalancer-controller -n loadbalancer-controller --create-namespace --version=v0.2.0-ac
```

The command deploys a LoadBalancer controller on the Kubernetes cluster in the default configuration. The [configuration](#configuration) section lists the parameters that can be configured during installation.

> **Tip**: List all releases using `helm list`

## Uninstalling the Chart

To uninstall the `loadbalancer-controller`:

```bash
$ helm uninstall loadbalancer-controller -n loadbalancer-controller
```

The command removes all the Kubernetes components associated with the chart and deletes the release.

## Configuration

The following table lists the configurable parameters of the `loadbalancer-controller` chart and their default values.

|                  Parameter                  |                                                                                                                                                                                                          Description                                                                                                                                                                                                           |                           Default                           |
|---------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------|
| nameOverride                                |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>""</code>                                             |
| fullnameOverride                            |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>""</code>                                             |
| mode                                        | ------------------------------------------------------------------- Mode: "openstack" or "harvester" In harvester mode, a kubeconfig secret is mounted. The openstack-creds secret is needed in BOTH modes: the controller always manages Neutron ports and trunks. -------------------------------------------------------------------                                                                                        | <code>harvester # openstack &#124; harvester</code>         |
| loadbalancerController.replicaCount         |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>2</code>                                              |
| loadbalancerController.image.repository     |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>ghcr.io/kontainercloud/loadbalancer-controller</code> |
| loadbalancerController.image.tag            |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>v0.2.0-ac</code>                                      |
| loadbalancerController.image.pullPolicy     |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>IfNotPresent</code>                                   |
| loadbalancerController.serviceAccountName   |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>loadbalancer-controller</code>                        |
| loadbalancerController.env.osTenantId       | mode=openstack only. Each node gets an extra "trunk parent" port, created here and hot-attached to the node's Nova server; the node's own port is not used. Use a dedicated network/subnet for it, separate from the load balancer networks. osNetworkId and osSubnetId are REQUIRED in openstack mode (osSubnetId must belong to osNetworkId); osTenantId is the project the ports are created in. Ignored in harvester mode. | <code>""</code>                                             |
| loadbalancerController.env.osNetworkId      |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>""</code>                                             |
| loadbalancerController.env.osSubnetId       |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>""</code>                                             |
| loadbalancerController.env.clusterNamespace |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"new"</code>                                          |
| loadbalancerController.resources            |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>{}</code>                                             |
| openstackCreds.osAuthUrl                    |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>""</code>                                             |
| openstackCreds.osUsername                   |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"admin"</code>                                        |
| openstackCreds.osPassword                   |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>""</code>                                             |
| openstackCreds.osDomainName                 |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"Default"</code>                                      |
| openstackCreds.osRegionName                 |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"RegionOne"</code>                                    |
| openstackCreds.osProjectId                  |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>""</code>                                             |
| dbCredentials.dbHost                        |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>""</code>                                             |
| dbCredentials.dbPort                        |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"3306"</code>                                         |
| dbCredentials.dbUser                        |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"lbapi"</code>                                        |
| dbCredentials.dbPassword                    |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"LbApiStrongPass123!"</code>                          |
| dbCredentials.dbName                        |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"lbapi"</code>                                        |
| dbCredentials.dbSslmode                     |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>"disable"</code>                                      |
| harvester.kubeconfigSecretName              |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>harvester-kubeconfig</code>                           |
| harvester.kubeconfig                        | Paste the full kubeconfig as a multiline string value, or leave empty and create the secret manually.                                                                                                                                                                                                                                                                                                                          | <code>""</code>                                             |
| keepalivedGrpc.image.repository             |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>ghcr.io/kontainercloud/keepalived</code>              |
| keepalivedGrpc.image.tag                    |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>v0.2.0-ac</code>                                      |
| keepalivedGrpc.image.pullPolicy             |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>IfNotPresent</code>                                   |
| keepalivedGrpc.hostNetwork                  |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>true</code>                                           |
| keepalivedGrpc.hostPID                      |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>true</code>                                           |
| keepalivedGrpc.resources.requests.cpu       |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>50m</code>                                            |
| keepalivedGrpc.resources.requests.memory    |                                                                                                                                                                                                                                                                                                                                                                                                                                | <code>64Mi</code>                                           |
| keepalivedGrpc.keepalivedConfigPath         | hostPath for keepalived config directory                                                                                                                                                                                                                                                                                                                                                                                       | <code>/etc/keepalived</code>                                |


Specify each parameter using the `--set key=value[,key=value]` argument to `helm upgrade -i`. For example:

```bash
$ helm upgrade -i loadbalancer-controller appscode/loadbalancer-controller -n loadbalancer-controller --create-namespace --version=v0.2.0-ac --set mode=harvester # openstack | harvester
```

Alternatively, a YAML file that specifies the values for the parameters can be provided while
installing the chart. For example:

```bash
$ helm upgrade -i loadbalancer-controller appscode/loadbalancer-controller -n loadbalancer-controller --create-namespace --version=v0.2.0-ac --values values.yaml
```


## API Gateway

For a deployment from `feat/api-gateway`, install the chart from that branch and set `loadbalancerController.image.tag` to the tag of a controller image built from the matching feature branch. Set `loadbalancerController.image.repository` as well if you pushed the image to a different registry. The default tag points to the released controller image.

### Usage plans

Set `rateLimit.redis.enabled=true` and `rateLimit.redis.authSecretName` to deploy password-authenticated Redis with persistent append-only storage. The Secret must be in the release namespace and contain a nonempty `password` key. Set `rateLimit.redis.address` to use an existing Redis endpoint in `host:port` form. Supply its credential through the same Secret setting when required.

Set `backend.usagePlansEnabled=true` in the loadbalancer-api chart once Redis rate limiting is available to the controllers serving that API.

The controller records a fingerprint of the Envoy Gateway version and settings in each VPC release and upgrades a release whose fingerprint differs. Enabling Redis, changing its address or rotating its password therefore reaches existing VPCs too; each VPC release is upgraded once, and its Envoy pods roll one at a time. The bundled Redis expects a ReadWriteOnce storage class and a network plugin that enforces NetworkPolicy. If the rate-limit service or Redis is unavailable, authenticated traffic continues and local limits still apply.

The controller periodically rechecks active VPC releases. It restores the configured release after a manual rollback or uninstall.

### Data key

Set `loadbalancerController.dataKeySecret` to a Secret in the release namespace with `LB_DATA_KEY` (base64 of 32 random bytes) and, while rotating, `LB_DATA_PREVIOUS_KEYS`. Use the same values as the loadbalancer-api release: the API encrypts listener private keys and API keys with it and the controller decrypts them.

### Upgrading an existing cluster

Helm installs the chart's `crds/` folder only on the first install and never upgrades it. Before upgrading the chart on an existing cluster, apply the CRDs yourself:

```bash
$ kubectl apply --server-side --force-conflicts -f charts/loadbalancer-controller/crds/
```

The upgraded controller then upgrades the Envoy Gateway release of every existing VPC to the pinned version. Controller-managed proxy images follow the Envoy Gateway release default. Custom image overrides remain under operator control.
