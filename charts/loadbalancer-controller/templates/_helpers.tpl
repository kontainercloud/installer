{{/*
Expand the name of the chart.
*/}}
{{- define "loadbalancer-controller.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "loadbalancer-controller.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "loadbalancer-controller.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "loadbalancer-controller.labels" -}}
helm.sh/chart: {{ include "loadbalancer-controller.chart" . }}
{{ include "loadbalancer-controller.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "loadbalancer-controller.selectorLabels" -}}
app.kubernetes.io/name: {{ include "loadbalancer-controller.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Secret holding the rate-limit Redis password. Bundled Redis uses a generated
Secret when no existing one is named.
*/}}
{{- define "loadbalancer-controller.redisAuthSecret" -}}
{{- if .Values.rateLimit.redis.authSecretName -}}
{{- .Values.rateLimit.redis.authSecretName -}}
{{- else if not .Values.rateLimit.redis.address -}}
lb-rate-limit-redis-auth
{{- end -}}
{{- end }}

{{/*
Secret holding LB_DATA_KEY: the one named in dataKeySecret, else the one the
chart creates from dataKey, else none.
*/}}
{{- define "loadbalancer-controller.dataKeySecret" -}}
{{- if and .Values.loadbalancerController.dataKeySecret .Values.loadbalancerController.dataKey -}}
{{- fail "set either loadbalancerController.dataKeySecret or loadbalancerController.dataKey, not both" -}}
{{- end -}}
{{- if .Values.loadbalancerController.dataKeySecret -}}
{{- .Values.loadbalancerController.dataKeySecret -}}
{{- else if .Values.loadbalancerController.dataKey -}}
lb-data-key
{{- end -}}
{{- end }}
