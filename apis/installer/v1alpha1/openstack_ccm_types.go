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
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ResourceKindOpenstackCloudControllerManager = "OpenstackCloudControllerManager"
	ResourceOpenstackCloudControllerManager     = "openstackcloudcontrollermanager"
	ResourceOpenstackCloudControllerManagers    = "openstackcloudcontrollermanagers"
)

// OpenstackCloudControllerManager defines the schama for OpenstackCloudControllerManager Installer.

// +genclient
// +genclient:skipVerbs=updateStatus
// +k8s:openapi-gen=true
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=clusterauths,singular=clusterauth,categories={kubeops,appscode}
type OpenstackCloudControllerManager struct {
	metav1.TypeMeta   `json:",inline,omitempty"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              OpenstackCloudControllerManagerSpec `json:"spec,omitempty"`
}

// OpenstackCloudControllerManagerSpec is the schema for the OpenStack Cloud Controller Manager values file.
// The chart's values.schema.json checks the values' formats when the chart is installed.
type OpenstackCloudControllerManagerSpec struct {
	Cluster      OpenstackCCMCluster      `json:"cluster"`
	LoadBalancer OpenstackCCMLoadBalancer `json:"loadBalancer"`
	// ReplicaCount is the number of controller pods; leader election keeps one active.
	ReplicaCount int32                  `json:"replicaCount"`
	Kubeconfig   OpenstackCCMKubeconfig `json:"kubeconfig"`
	//+optional
	NameOverride string `json:"nameOverride"`
	//+optional
	FullnameOverride string `json:"fullnameOverride"`
	//+optional
	CommonAnnotations map[string]string `json:"commonAnnotations"`
	//+optional
	ImagePullSecrets []string `json:"imagePullSecrets"`
	Image            ImageRef `json:"image"`
	//+optional
	ExtraInitContainers []core.Container `json:"extraInitContainers"`
	//+optional
	ExtraEnv []core.EnvVar `json:"extraEnv"`
	//+optional
	Resources core.ResourceRequirements `json:"resources"`
	//+optional
	LivenessProbe *core.Probe `json:"livenessProbe"`
	//+optional
	ReadinessProbe *core.Probe `json:"readinessProbe"`
	HostNetwork    bool        `json:"hostNetwork"`
	DNSPolicy      string      `json:"dnsPolicy"`
	//+optional
	NodeSelector map[string]string `json:"nodeSelector"`
	//+optional
	Tolerations []core.Toleration `json:"tolerations"`
	//+optional
	PodAnnotations map[string]string `json:"podAnnotations"`
	//+optional
	PodLabels map[string]string `json:"podLabels"`
	//+optional
	PodSecurityContext *core.PodSecurityContext `json:"podSecurityContext"`
	//+optional
	SecurityContext *core.SecurityContext `json:"securityContext"`
	// EnabledControllers lists the controllers to run: '*' enables all, a
	// '-' prefix disables one.
	EnabledControllers []string `json:"enabledControllers"`
	// ControllerExtraArgs is a YAML list of extra arguments, as a string.
	//+optional
	ControllerExtraArgs string `json:"controllerExtraArgs"`
	//+optional
	ServiceMonitor OpenstackCCMServiceMonitor `json:"serviceMonitor"`
	Secret         OpenstackCCMSecret         `json:"secret"`
	// LogVerbosityLevel is the klog verbosity.
	LogVerbosityLevel int32                   `json:"logVerbosityLevel"`
	CloudConfig       OpenstackCCMCloudConfig `json:"cloudConfig"`
	// CloudConfigContents is a whole cloud.conf, used in place of cloudConfig.
	//+optional
	CloudConfigContents string `json:"cloudConfigContents,omitempty"`
	//+optional
	HostAliases []core.HostAlias `json:"hostAliases,omitempty"`
	//+optional
	PriorityClassName string `json:"priorityClassName"`
	//+optional
	ExtraVolumes []core.Volume `json:"extraVolumes"`
	//+optional
	ExtraVolumeMounts []core.VolumeMount `json:"extraVolumeMounts"`
	// ServiceAccountName defaults to the release name.
	//+optional
	ServiceAccountName string `json:"serviceAccountName"`
}

type OpenstackCCMCluster struct {
	// Name of the workload cluster; defaults to the release name.
	//+optional
	Name string `json:"name"`
}

// OpenstackCCMLoadBalancer configures the load balancers of the workload
// cluster, which the load balancer service manages.
type OpenstackCCMLoadBalancer struct {
	// +kubebuilder:validation:Enum=external;internal
	Mode string `json:"mode"`
	// RpcServerAddr is the load balancer service, host:port or https://host:port.
	// It is always dialed over TLS.
	//+optional
	RpcServerAddr string `json:"rpcServerAddr"`
	// TLS is how the load balancer service's certificate is checked.
	TLS OpenstackCCMLoadBalancerTLS `json:"tls"`
	//+optional
	ApiKey string `json:"apiKey"`
	//+optional
	TenantID string `json:"tenantID"`
	//+optional
	DatacenterUUID string `json:"datacenterUUID"`
	//+optional
	NetworkID string `json:"networkID"`
	//+optional
	SubnetID string `json:"subnetID"`
	// FloatingNetworkID is required when mode is external.
	//+optional
	FloatingNetworkID string `json:"floatingNetworkID"`
}

// OpenstackCCMLoadBalancerTLS sets how the load balancer service's certificate
// is checked: set exactly one of CASecretName and InsecureSkipVerify.
type OpenstackCCMLoadBalancerTLS struct {
	// CASecretName is an existing Secret in the release namespace with the CA
	// certificate(s) the service's certificate is verified against, under
	// CASecretKey.
	//+optional
	CASecretName string `json:"caSecretName"`
	//+optional
	CASecretKey string `json:"caSecretKey"`
	// InsecureSkipVerify uses TLS without verifying the service's certificate.
	//+optional
	InsecureSkipVerify bool `json:"insecureSkipVerify"`
}

type OpenstackCCMKubeconfig struct {
	// SecretName defaults to <cluster.name>-kubeconfig.
	//+optional
	SecretName string `json:"secretName"`
	SecretKey  string `json:"secretKey"`
	MountPath  string `json:"mountPath"`
}

type OpenstackCCMServiceMonitor struct {
	//+optional
	Enabled bool `json:"enabled,omitempty"`
	//+optional
	AdditionalLabels map[string]string `json:"additionalLabels,omitempty"`
}

type OpenstackCCMSecret struct {
	Enabled bool `json:"enabled"`
	Create  bool `json:"create"`
	// Name defaults to <cluster.name>-cloud-config.
	//+optional
	Name string `json:"name"`
}

// OpenstackCCMCloudConfig holds the sections of cloud.conf, keyed as the CCM's
// config keys. Keys with an empty value are left out.
type OpenstackCCMCloudConfig struct {
	//+optional
	Global map[string]apiextensionsv1.JSON `json:"global"`
	//+optional
	Networking map[string]apiextensionsv1.JSON `json:"networking"`
	// LoadBalancer holds the [LoadBalancer] keys the loadBalancer values do not set.
	//+optional
	LoadBalancer map[string]apiextensionsv1.JSON `json:"loadBalancer"`
	//+optional
	BlockStorage map[string]apiextensionsv1.JSON `json:"blockStorage"`
	//+optional
	Metadata map[string]apiextensionsv1.JSON `json:"metadata"`
	//+optional
	Route map[string]apiextensionsv1.JSON `json:"route"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// OpenstackCloudControllerManagerList is a list of OpenstackCloudControllerManagers
type OpenstackCloudControllerManagerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// Items is a list of OpenstackCloudControllerManager CRD objects
	Items []OpenstackCloudControllerManager `json:"items,omitempty"`
}
