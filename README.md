[![Twitter](https://img.shields.io/twitter/follow/appscodehq.svg?style=social&logo=twitter&label=Follow)](https://twitter.com/intent/follow?screen_name=AppsCodeHQ)

# KubeVirt installer

KubeVirt Helm charts

## API Gateway

For a deployment from `feat/api-gateway`, install the chart from that branch and set `loadbalancerController.image.tag` to the tag of a controller image built from the matching feature branch. Set `loadbalancerController.image.repository` as well if you pushed the image to a different registry. The default tag points to the released controller image.

### Usage plans

Usage plans are always available, so the chart deploys password-authenticated Redis with persistent append-only storage by default (`rateLimit.redis.enabled=true`). Without `rateLimit.redis.authSecretName` it creates the Secret `lb-rate-limit-redis-auth` with a generated `password` and keeps it across upgrades and uninstall. To use your own, create a Secret in the release namespace with a nonempty `password` key and set `rateLimit.redis.authSecretName`. The Redis volume needs a StorageClass: set `rateLimit.redis.storageClassName` when the cluster has no default. Set `rateLimit.redis.address` to use an existing Redis endpoint in `host:port` form instead, with its credential through `rateLimit.redis.authSecretName` when required.

The controller records a fingerprint of the Envoy Gateway version and settings in each VPC release and upgrades a release whose fingerprint differs. Enabling Redis, changing its address or rotating its password therefore reaches existing VPCs too; each VPC release is upgraded once, and its Envoy pods roll one at a time. The bundled Redis expects a ReadWriteOnce storage class and a network plugin that enforces NetworkPolicy. If the rate-limit service or Redis is unavailable, authenticated traffic continues and local limits still apply.

The controller periodically rechecks active VPC releases. It restores the configured release after a manual rollback or uninstall.

### Data key

Set `loadbalancerController.dataKeySecret` to a Secret in the release namespace with `LB_DATA_KEY` (base64 of 32 random bytes) and, while rotating, `LB_DATA_PREVIOUS_KEYS`. Use the same keys in the API and controller. An empty current key stores new values in plaintext. Keep previous keys configured while existing records still need them.

Or give the key as a value: `loadbalancerController.dataKey` (and `dataPreviousKeys` while rotating) makes the chart create the Secret `lb-data-key` and keep it on uninstall, because the key is needed to read what it encrypted. Set either `dataKeySecret` or `dataKey`, not both. A value ends up in the Helm release values, so prefer `dataKeySecret` when that matters.

### Upgrading an existing cluster

Helm installs the chart's `crds/` folder only on the first install and never upgrades it. Before upgrading the chart on an existing cluster, apply the CRDs yourself:

```bash
$ kubectl apply --server-side --force-conflicts -f charts/loadbalancer-controller/crds/
```

If this step is skipped, the older LoadBalancerClaim CRD would silently drop new fields such as backend TLS. The controller dry-runs every claim write and, when the API server would drop a field, marks the load balancer FAILED with the field's path instead of serving it without that setting.

API key quota usage is pull based: the API records refresh requests in MySQL and the controller answers them on its database poll, reading the counters from Redis. The API never connects to the controller, so no Service or certificate is needed for it; the bundled Redis NetworkPolicy admits the controller pods.

The upgraded controller then upgrades the Envoy Gateway release of every existing VPC to the pinned version. Controller-managed proxy images follow the Envoy Gateway release default. Custom image overrides remain under operator control. Apply the bundled `envoyextensionpolicies.gateway.envoyproxy.io` CRD before rolling out the controller that meters fixed responses and redirects. The managed per-VPC Envoy Gateway rolls its control plane to discover the CRD and enable the response filter.

## Support

To speak with us, please leave a message on [our website](https://appscode.com/contact/).

To receive product annoucements, follow us on [Twitter](https://twitter.com/AppsCodeHQ).
