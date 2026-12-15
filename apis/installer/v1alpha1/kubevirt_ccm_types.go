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
	ResourceKindKubevirtCloudControllerManager = "KubevirtCloudControllerManager"
	ResourceKubevirtCloudControllerManager     = "kubevirtcloudcontrollermanager"
	ResourceKubevirtCloudControllerManagers    = "kubevirtcloudcontrollermanagers"
)

// KubevirtCloudControllerManager defines the schama for KubevirtCloudControllerManager Installer.

// +genclient
// +genclient:skipVerbs=updateStatus
// +k8s:openapi-gen=true
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=clusterauths,singular=clusterauth,categories={kubeops,appscode}
type KubevirtCloudControllerManager struct {
	metav1.TypeMeta   `json:",inline,omitempty"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              KubevirtCloudControllerManagerSpec `json:"spec,omitempty"`
}

// KubevirtCloudControllerManagerSpec is the schema for the KubeVirt Cloud Controller Manager values file
type KubevirtCloudControllerManagerSpec struct {
	//+optional
	NameOverride string `json:"nameOverride,omitempty"`
	//+optional
	FullnameOverride string        `json:"fullnameOverride,omitempty"`
	Image            ImagePullSpec `json:"image"`
	//+optional
	Resources   KubevirtCCMResources   `json:"resources"`
	CloudConfig KubevirtCCMCloudConfig `json:"cloudConfig"`
	// RpcServerAddr is the LoadBalancer API gRPC endpoint, "host:port" or
	// "https://host:port"; it is always dialed over TLS.
	//+optional
	RpcServerAddr string `json:"rpcServerAddr"`
	// RpcCASecretName is an existing Secret in the release namespace with the CA
	// certificate(s) the LoadBalancer API certificate is verified against, under
	// RpcCASecretKey. Set exactly one of it and RpcInsecureSkipVerify when
	// RpcServerAddr is set.
	//+optional
	RpcCASecretName string `json:"rpcCASecretName"`
	//+optional
	RpcCASecretKey string `json:"rpcCASecretKey"`
	// RpcInsecureSkipVerify uses TLS without verifying the LoadBalancer API
	// certificate.
	//+optional
	RpcInsecureSkipVerify bool  `json:"rpcInsecureSkipVerify"`
	RpcKeepAlive          int32 `json:"rpcKeepAlive"`
	RpcRetryMax           int32 `json:"rpcRetryMax"`
	//+optional
	NetworkID string `json:"networkID"`
	//+optional
	SubnetID string `json:"subnetID"`
	//+optional
	FipNetworkID string `json:"fipNetworkID"`
	// IpType is internal, external or both.
	// +kubebuilder:validation:Enum=internal;external;both
	IpType string `json:"ipType"`
	//+optional
	TenantID string `json:"tenantID"`
	// DatacenterUUID is the datacenter whose loadbalancer-controller manages the
	// load balancers created by this CCM. Required when rpcServerAddr is set.
	//+optional
	DatacenterUUID string                    `json:"datacenterUUID"`
	ServiceAccount KubevirtCCMServiceAccount `json:"serviceAccount"`
	Role           KubevirtCCMRole           `json:"role"`
	//+optional
	ClusterName string `json:"clusterName"`
	// OnlyServiceController disables the node and route controllers, keeping
	// only the service (load balancer) and EndpointSlice controllers.
	OnlyServiceController bool `json:"onlyServiceController"`
	// ConcurrentServiceSyncs is the number of services synced concurrently.
	ConcurrentServiceSyncs int32 `json:"concurrentServiceSyncs"`
	// ApiKey authenticates with the RPC server; empty means no authentication.
	//+optional
	ApiKey string `json:"apiKey"`
}

// KubevirtCCMResources is the controller container's compute resources. Unlike
// core.ResourceRequirements it keeps an empty limits map, which the chart's
// values file sets.
type KubevirtCCMResources struct {
	//+optional
	Requests core.ResourceList `json:"requests"`
	//+optional
	Limits core.ResourceList `json:"limits"`
}

type KubevirtCCMCloudConfig struct {
	LoadBalancer KubevirtCCMLoadBalancerConfig `json:"loadBalancer"`
	InstancesV2  KubevirtCCMInstancesV2Config  `json:"instancesV2"`
}

type KubevirtCCMLoadBalancerConfig struct {
	CreationPollInterval int32 `json:"creationPollInterval"`
	CreationPollTimeout  int32 `json:"creationPollTimeout"`
}

type KubevirtCCMInstancesV2Config struct {
	Enabled              bool `json:"enabled"`
	ZoneAndRegionEnabled bool `json:"zoneAndRegionEnabled"`
}

type KubevirtCCMServiceAccount struct {
	Create bool   `json:"create"`
	Name   string `json:"name"`
}

type KubevirtCCMRole struct {
	APIGroups       []string `json:"apiGroups"`
	Resources       []string `json:"resources"`
	Verbs           []string `json:"verbs"`
	NonResourceURLs []string `json:"nonResourceURLs"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// KubevirtCloudControllerManagerList is a list of KubevirtCloudControllerManagers
type KubevirtCloudControllerManagerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// Items is a list of KubevirtCloudControllerManager CRD objects
	Items []KubevirtCloudControllerManager `json:"items,omitempty"`
}
