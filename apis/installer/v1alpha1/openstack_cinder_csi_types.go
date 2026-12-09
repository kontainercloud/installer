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
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ResourceKindOpenstackCinderCsi = "OpenstackCinderCsi"
	ResourceOpenstackCinderCsi     = "openstackcindercsi"
	ResourceOpenstackCinderCsis    = "openstackcindercsis"
)

// OpenstackCinderCsi defines the schama for OpenstackCinderCsi Installer.

// +genclient
// +genclient:skipVerbs=updateStatus
// +k8s:openapi-gen=true
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=clusterauths,singular=clusterauth,categories={kubeops,appscode}
type OpenstackCinderCsi struct {
	metav1.TypeMeta   `json:",inline,omitempty"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              OpenstackCinderCsiSpec `json:"spec,omitempty"`
}

// OpenstackCinderCsiSpec is the schema for the OpenStack Cinder CSI values file
type OpenstackCinderCsiSpec struct {
	//+optional
	ExtraLabels map[string]string `json:"extraLabels"`
	//+optional
	NameOverride string `json:"nameOverride"`
	//+optional
	FullnameOverride string `json:"fullnameOverride"`
	// Timeout is the sidecars' --timeout, a duration.
	Timeout string    `json:"timeout"`
	CSI     CinderCSI `json:"csi"`
	// LogVerbosityLevel is the klog verbosity.
	LogVerbosityLevel int32              `json:"logVerbosityLevel"`
	Secret            CinderSecret       `json:"secret"`
	StorageClass      CinderStorageClass `json:"storageClass"`
	// ClusterID is added to the metadata of the volumes the driver provisions.
	ClusterID string `json:"clusterID"`
	// PvcAnnotations turns on the PVC annotations that set extra volume parameters.
	PvcAnnotations bool `json:"pvcAnnotations"`
	//+optional
	ImagePullSecrets []core.LocalObjectReference `json:"imagePullSecrets"`
	//+optional
	CommonAnnotations map[string]string `json:"commonAnnotations"`
	//+optional
	ServiceAccount *CinderServiceAccount `json:"serviceAccount,omitempty"`
	SplitMode      CinderSplitMode       `json:"splitMode"`
}

type CinderCSI struct {
	Attacher            CinderSidecar       `json:"attacher"`
	Provisioner         CinderProvisioner   `json:"provisioner"`
	Snapshotter         CinderSnapshotter   `json:"snapshotter"`
	Resizer             CinderResizer       `json:"resizer"`
	Livenessprobe       CinderLivenessprobe `json:"livenessprobe"`
	NodeDriverRegistrar CinderSidecar       `json:"nodeDriverRegistrar"`
	Plugin              CinderPlugin        `json:"plugin"`
}

// CinderImage is an image whose tag may be left out, to default to the chart's appVersion.
type CinderImage struct {
	Repository string `json:"repository"`
	//+optional
	Tag        *string `json:"tag"`
	PullPolicy string  `json:"pullPolicy"`
}

// CinderSidecar is a CSI sidecar container.
type CinderSidecar struct {
	Image CinderImage `json:"image"`
	//+optional
	Resources core.ResourceRequirements `json:"resources"`
	// ExtraArgs is a YAML list of extra arguments as a string, rendered through tpl.
	//+optional
	ExtraArgs apiextensionsv1.JSON `json:"extraArgs"`
	//+optional
	ExtraEnv []core.EnvVar `json:"extraEnv"`
}

type CinderProvisioner struct {
	// Topology is the provisioner's --feature-gates Topology value, "true" or "false".
	Topology      string `json:"topology"`
	CinderSidecar `json:",inline"`
}

type CinderSnapshotter struct {
	Enabled       bool `json:"enabled"`
	CinderSidecar `json:",inline"`
	// ExtraRbac is a list of extra rules for the snapshotter's ClusterRole.
	//+optional
	ExtraRbac apiextensionsv1.JSON `json:"extraRbac"`
}

type CinderResizer struct {
	CinderSidecar `json:",inline"`
	// ExtraRbac is a list of extra rules for the resizer's ClusterRole.
	//+optional
	ExtraRbac apiextensionsv1.JSON `json:"extraRbac"`
}

type CinderLivenessprobe struct {
	CinderSidecar       `json:",inline"`
	FailureThreshold    int32 `json:"failureThreshold"`
	InitialDelaySeconds int32 `json:"initialDelaySeconds"`
	TimeoutSeconds      int32 `json:"timeoutSeconds"`
	PeriodSeconds       int32 `json:"periodSeconds"`
}

type CinderPlugin struct {
	Image CinderImage `json:"image"`
	//+optional
	Volumes []core.Volume `json:"volumes"`
	//+optional
	VolumeMounts     []core.VolumeMount     `json:"volumeMounts"`
	NodePlugin       CinderNodePlugin       `json:"nodePlugin"`
	ControllerPlugin CinderControllerPlugin `json:"controllerPlugin"`
	//+optional
	Resources    core.ResourceRequirements `json:"resources"`
	HttpEndpoint CinderHttpEndpoint        `json:"httpEndpoint"`
	PodMonitor   CinderPodMonitor          `json:"podMonitor"`
	//+optional
	ExtraArgs apiextensionsv1.JSON `json:"extraArgs"`
	//+optional
	ExtraEnv []core.EnvVar `json:"extraEnv"`
}

// CinderPodSpec is what the node and controller plugins' pods share.
type CinderPodSpec struct {
	//+optional
	PriorityClassName string `json:"priorityClassName"`
	//+optional
	PodAnnotations map[string]string `json:"podAnnotations"`
	//+optional
	PodLabels map[string]string `json:"podLabels"`
	//+optional
	PodSecurityContext *core.PodSecurityContext `json:"podSecurityContext"`
	//+optional
	SecurityContext *core.SecurityContext `json:"securityContext"`
	//+optional
	Affinity *core.Affinity `json:"affinity"`
	//+optional
	NodeSelector map[string]string `json:"nodeSelector"`
	//+optional
	Tolerations []core.Toleration `json:"tolerations"`
	//+optional
	ExtraArgs apiextensionsv1.JSON `json:"extraArgs"`
	//+optional
	HostAliases []core.HostAlias `json:"hostAliases,omitempty"`
}

type CinderNodePlugin struct {
	DNSPolicy     string `json:"dnsPolicy"`
	CinderPodSpec `json:",inline"`
	KubeletDir    string `json:"kubeletDir"`
}

type CinderControllerPlugin struct {
	Replicas      int32                   `json:"replicas"`
	Strategy      apps.DeploymentStrategy `json:"strategy"`
	CinderPodSpec `json:",inline"`
}

type CinderHttpEndpoint struct {
	Enabled bool  `json:"enabled"`
	Port    int32 `json:"port"`
}

type CinderPodMonitor struct {
	Enabled bool `json:"enabled"`
	//+optional
	AdditionalLabels map[string]string `json:"additionalLabels"`
}

// CinderSecret says where the driver's cloud.conf comes from: a Secret the
// chart creates from data, an existing Secret, or the host's /etc/cloud.
type CinderSecret struct {
	Enabled   bool   `json:"enabled"`
	HostMount bool   `json:"hostMount"`
	Create    bool   `json:"create"`
	Filename  string `json:"filename"`
	Path      string `json:"path"`
	//+optional
	Name string `json:"name,omitempty"`
	//+optional
	Data map[string]string `json:"data,omitempty"`
}

type CinderStorageClass struct {
	Enabled bool                     `json:"enabled"`
	Delete  CinderStorageClassPolicy `json:"delete"`
	Retain  CinderStorageClassPolicy `json:"retain"`
	// Custom is extra StorageClass and VolumeSnapshotClass manifests, as a string.
	//+optional
	Custom string `json:"custom,omitempty"`
}

type CinderStorageClassPolicy struct {
	IsDefault            bool `json:"isDefault"`
	AllowVolumeExpansion bool `json:"allowVolumeExpansion"`
	//+optional
	Parameters map[string]string `json:"parameters"`
}

type CinderServiceAccount struct {
	//+optional
	Create bool `json:"create,omitempty"`
	//+optional
	Name string `json:"name,omitempty"`
}

// CinderSplitMode runs the controller in a management cluster ("management")
// and the node plugin in the workload cluster ("workload").
type CinderSplitMode struct {
	Enabled bool `json:"enabled"`
	// +kubebuilder:validation:Enum=management;workload
	Type       string                `json:"type"`
	Kubeconfig CinderSplitKubeconfig `json:"kubeconfig"`
	Replicas   int32                 `json:"replicas"`
	//+optional
	NodeSelector map[string]string  `json:"nodeSelector"`
	Subject      CinderSplitSubject `json:"subject"`
	//+optional
	Volumes []core.Volume `json:"volumes"`
	//+optional
	VolumeMounts []core.VolumeMount `json:"volumeMounts"`
}

type CinderSplitKubeconfig struct {
	//+optional
	SecretName string `json:"secretName"`
	SecretKey  string `json:"secretKey"`
}

type CinderSplitSubject struct {
	// Name is the User the external controller authenticates as.
	Name string `json:"name"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// OpenstackCinderCsiList is a list of OpenstackCinderCsis
type OpenstackCinderCsiList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// Items is a list of OpenstackCinderCsi CRD objects
	Items []OpenstackCinderCsi `json:"items,omitempty"`
}
