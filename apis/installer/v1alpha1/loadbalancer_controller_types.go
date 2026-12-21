/*
Copyright AppsCode Inc. and Contributors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	core "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ResourceKindLoadbalancerController = "LoadbalancerController"
	ResourceLoadbalancerController     = "loadbalancercontroller"
	ResourceLoadbalancerControllers    = "loadbalancercontrollers"
)

// LoadbalancerController defines the schama for LoadbalancerController Installer.

// +genclient
// +genclient:skipVerbs=updateStatus
// +k8s:openapi-gen=true
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=clusterauths,singular=clusterauth,categories={kubeops,appscode}
type LoadbalancerController struct {
	metav1.TypeMeta   `json:",inline,omitempty"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              LoadbalancerControllerSpec `json:"spec,omitempty"`
}

// LoadbalancerControllerSpec is the schema for LoadbalancerController Operator values file
type LoadbalancerControllerSpec struct {
	//+optional
	NameOverride string `json:"nameOverride"`
	//+optional
	FullnameOverride string `json:"fullnameOverride"`

	// PriorityClass is shared by the controller, the keepalived agents, the
	// rate-limit Redis and each VPC's Envoy pods.
	PriorityClass PriorityClassSpec `json:"priorityClass"`

	// Mode is either "openstack" or "harvester". In harvester mode, a kubeconfig
	// secret is mounted. openstack-creds are needed in both modes: the controller
	// always manages Neutron ports and trunks.
	Mode string `json:"mode"`

	LoadbalancerController LoadbalancerControllerDeploymentSpec `json:"loadbalancerController"`
	OpenstackCreds         OpenstackCredsSpec                   `json:"openstackCreds"`
	DBCredentials          DBCredentialsSpec                    `json:"dbCredentials"`
	Harvester              HarvesterSpec                        `json:"harvester"`
	KeepalivedGrpc         KeepalivedGrpcSpec                   `json:"keepalivedGrpc"`
	// +optional
	RateLimit LoadbalancerRateLimitSpec `json:"rateLimit"`
	// ImagePrePull pulls the gateway images onto every node as soon as it joins.
	// +optional
	ImagePrePull ImagePrePullSpec `json:"imagePrePull"`
	// GatewayAPI configures the cluster-wide Gateway API objects that the
	// per-VPC Envoy Gateway releases must not install themselves.
	// +optional
	GatewayAPI GatewayAPISpec `json:"gatewayApi"`
	// WAF configures the web application firewall module of the gateways.
	// +optional
	WAF WAFSpec `json:"waf"`
}

// WAFSpec configures the WAF module that every new network's Envoy mounts.
type WAFSpec struct {
	// ModuleImage is mounted as an image volume and loaded for load balancers
	// with a Web ACL. Its Coraza and CRS versions must match the ones the load
	// balancer API validates Web ACLs with.
	ModuleImage string `json:"moduleImage"`
}

// ImagePrePullSpec configures the DaemonSet that pulls the images a new
// gateway needs, so a node that has just joined starts pulling them at once
// instead of when its first Envoy pod is scheduled.
type ImagePrePullSpec struct {
	Enabled bool `json:"enabled"`
	// Images are full image references; keep them equal to what the gateways run.
	Images []string `json:"images"`
	// HelperImage is a static busybox whose binary runs inside images that
	// have no shell. PauseImage keeps the pod running once the images are pulled.
	HelperImage string `json:"helperImage"`
	PauseImage  string `json:"pauseImage"`
}

// GatewayAPISpec is the cluster-wide Gateway API configuration.
type GatewayAPISpec struct {
	SafeUpgradePolicy SafeUpgradePolicySpec `json:"safeUpgradePolicy"`
}

// SafeUpgradePolicySpec controls the Gateway API safe-upgrades
// ValidatingAdmissionPolicy and its binding.
type SafeUpgradePolicySpec struct {
	// Enabled installs the policy and binding once for the cluster. Set it to
	// false when another release already manages them.
	Enabled bool `json:"enabled"`
}

// PriorityClassSpec names the PriorityClass of the load balancer pods.
type PriorityClassSpec struct {
	// Create makes the PriorityClass; false uses an existing one called Name.
	Create bool   `json:"create"`
	Name   string `json:"name"`
	Value  int32  `json:"value"`
}

// ImagePullSpec is a container image reference along with its pull policy.
type ImagePullSpec struct {
	ImageRef   `json:",inline"`
	PullPolicy string `json:"pullPolicy"`
}

// LoadbalancerControllerDeploymentSpec is the schema for the loadbalancer-controller Deployment.
type LoadbalancerControllerDeploymentSpec struct {
	ReplicaCount       int32                     `json:"replicaCount"`
	Image              ImagePullSpec             `json:"image"`
	ServiceAccountName string                    `json:"serviceAccountName"`
	Env                LoadbalancerControllerEnv `json:"env"`
	// DataKeySecret names a Secret with data encryption keys shared with the API.
	// It takes precedence over DataKey, which must then be empty.
	// +optional
	DataKeySecret string `json:"dataKeySecret"`
	// DataKey is LB_DATA_KEY as a value, base64 of 32 random bytes. When set and
	// DataKeySecret is empty, the chart creates the Secret lb-data-key from it and
	// keeps it on uninstall.
	// +optional
	DataKey string `json:"dataKey"`
	// DataPreviousKeys is LB_DATA_PREVIOUS_KEYS while rotating, only used with DataKey.
	// +optional
	DataPreviousKeys string `json:"dataPreviousKeys"`
	// PublicUpstreamDenyCIDRs lists additional CIDRs excluded from public upstreams.
	// +optional
	PublicUpstreamDenyCIDRs string `json:"publicUpstreamDenyCIDRs"`
	// VPCIdleTTL is how long a VPC may have no load balancer before it is torn
	// down, as a Go duration such as 12h. "0" keeps idle VPCs for ever.
	// +optional
	VPCIdleTTL string `json:"vpcIdleTTL"`
	// DBFailTimeout is how long a load balancer may wait for nodes, images and
	// addresses before it is marked FAILED, as a Go duration such as 15m.
	// +optional
	DBFailTimeout string `json:"dbFailTimeout"`
	// DBRejectionTimeout is how long a configuration that is refused for a
	// stated reason may wait before the load balancer is marked FAILED with
	// that reason, as a Go duration such as 5m. It never exceeds DBFailTimeout.
	// +optional
	DBRejectionTimeout string `json:"dbRejectionTimeout"`
	//+optional
	Resources core.ResourceRequirements `json:"resources"`
}

// LoadbalancerControllerEnv holds environment configuration for the loadbalancer-controller container.
type LoadbalancerControllerEnv struct {
	//+optional
	OsTenantId string `json:"osTenantId"`
	//+optional
	OsNetworkId string `json:"osNetworkId"`
	//+optional
	OsSubnetId       string `json:"osSubnetId"`
	ClusterNamespace string `json:"clusterNamespace"`
}

// LoadbalancerRateLimitSpec configures shared rate limits for gateway usage plans.
type LoadbalancerRateLimitSpec struct {
	Redis LoadbalancerRedisSpec `json:"redis"`
}

// LoadbalancerRedisSpec selects an external or chart-managed Redis instance.
type LoadbalancerRedisSpec struct {
	Enabled          bool   `json:"enabled"`
	Address          string `json:"address"`
	AuthSecretName   string `json:"authSecretName"`
	AuthSecretKey    string `json:"authSecretKey"`
	Image            string `json:"image"`
	StorageClassName string `json:"storageClassName"`
	StorageSize      string `json:"storageSize"`
	// +optional
	Resources core.ResourceRequirements `json:"resources"`
}

// OpenstackCredsSpec is the schema for the openstack-creds Secret (used in both modes).
// OsAuthUrl, OsPassword and OsProjectId are required; the chart fails to render without them.
type OpenstackCredsSpec struct {
	//+optional
	OsAuthUrl  string `json:"osAuthUrl"`
	OsUsername string `json:"osUsername"`
	//+optional
	OsPassword   string `json:"osPassword"`
	OsDomainName string `json:"osDomainName"`
	OsRegionName string `json:"osRegionName"`
	//+optional
	OsProjectId string `json:"osProjectId"`
}

// DBCredentialsSpec is the schema for the db-credentials Secret.
type DBCredentialsSpec struct {
	//+optional
	DBHost     string `json:"dbHost"`
	DBPort     string `json:"dbPort"`
	DBUser     string `json:"dbUser"`
	DBPassword string `json:"dbPassword"`
	DBName     string `json:"dbName"`
	DBSslmode  string `json:"dbSslmode"`
}

// HarvesterSpec is the schema for the harvester kubeconfig (used only when mode=harvester).
// The kubeconfig content is stored in a Secret and mounted into the controller pod
// at /etc/harvester/kubeconfig.
type HarvesterSpec struct {
	KubeconfigSecretName string `json:"kubeconfigSecretName"`
	// Paste the full kubeconfig as a multiline string value, or leave empty and
	// create the secret manually.
	//+optional
	Kubeconfig string `json:"kubeconfig"`
}

// KeepalivedGrpcSpec is the schema for the keepalived-grpc DaemonSet.
type KeepalivedGrpcSpec struct {
	Image       ImagePullSpec `json:"image"`
	HostNetwork bool          `json:"hostNetwork"`
	HostPID     bool          `json:"hostPID"`
	//+optional
	Resources core.ResourceRequirements `json:"resources"`
	// KeepalivedConfigPath is the hostPath for the keepalived config directory.
	KeepalivedConfigPath string `json:"keepalivedConfigPath"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// LoadbalancerControllerList is a list of LoadbalancerControllers
type LoadbalancerControllerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// Items is a list of LoadbalancerController CRD objects
	Items []LoadbalancerController `json:"items,omitempty"`
}
