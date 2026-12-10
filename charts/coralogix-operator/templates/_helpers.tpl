{{/*
Resolve the image version, retaining support for explicitly suffixed tags.
*/}}
{{- define "coralogixOperator.image" -}}
{{- $tag := printf "v%s" (toString (.Values.coralogixOperator.image.tag | default .Chart.AppVersion)) -}}
{{- if and .Values.coralogixOperator.image.fips (not (hasSuffix "-fips" $tag)) -}}
{{- $tag = printf "%s-fips" $tag -}}
{{- end -}}
{{- printf "%s:%s" .Values.coralogixOperator.image.repository $tag -}}
{{- end -}}

{{/*
Expand the name of the chart.
*/}}
{{- define "coralogixOperator.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "coralogixOperator.fullname" -}}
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
{{- define "coralogixOperator.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "coralogixOperator.labels" -}}
helm.sh/chart: {{ include "coralogixOperator.chart" . }}
{{ include "coralogixOperator.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- if .Values.additionalLabels }}
{{ toYaml .Values.additionalLabels }}
{{- end }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "coralogixOperator.selectorLabels" -}}
app.kubernetes.io/name: {{ include "coralogixOperator.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "coralogixOperator.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "coralogixOperator.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}


{{/*
Create the name of the service account to use
*/}}
{{- define "coralogixOperator.secretName" -}}
{{- if .Values.secret.create }}
{{- (include "coralogixOperator.fullname" .) }}
{{- else }}
{{- .Values.secret.secretKeyReference.name }}
{{- end }}
{{- end }}

{{/*
Get the name of the secret key, defaults to CORALOGIX_API_KEY
*/}}
{{- define "coralogixOperator.secretKey" -}}
{{- if and (.Values.secret.create) (not .Values.secret.secretKeyReference) }}
{{- print "CORALOGIX_API_KEY" }}
{{- else }}
{{- .Values.secret.secretKeyReference.key }}
{{- end }}
{{- end }}

{{/*
Where the operator may use Secrets: all (a ClusterRole), namespaces (a Role in each namespace), or none.
*/}}
{{- define "coralogixOperator.secretAccess" -}}
{{- /* dig: a release upgraded with --reuse-values has the values of its old chart, with no secrets key. */}}
{{- $access := default "all" (dig "secrets" "access" "" .Values.coralogixOperator) }}
{{- if not (has $access (list "all" "namespaces" "none")) }}
{{- fail (printf "coralogixOperator.secrets.access must be one of all, namespaces, none; got %q" $access) }}
{{- end }}
{{- $access }}
{{- end }}

{{/*
The namespaces whose Secrets the operator may use with the access namespaces, comma separated. It is the
release namespace when the list is empty.
*/}}
{{- define "coralogixOperator.secretNamespaces" -}}
{{- $namespaces := default (list .Release.Namespace) (dig "secrets" "namespaces" (list) .Values.coralogixOperator) }}
{{- join "," $namespaces }}
{{- end }}

{{/*
The name of the Service and of the ValidatingWebhookConfiguration of the validation webhook. The Secret
of its certificate is this name with -cert.
*/}}
{{- define "coralogixOperator.validationWebhookName" -}}
{{- printf "%s-validation" (include "coralogixOperator.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
"true" when the chart renders the validation webhook. The webhook is not available in this release: the
chart ignores coralogixOperator.validationWebhook.enabled and renders none of its objects. Set $available to true together with
ValidationWebhookAvailable in internal/config/config.go.
*/}}
{{- define "coralogixOperator.validationWebhookEnabled" -}}
{{- $available := false }}
{{- if and $available (dig "validationWebhook" "enabled" false .Values.coralogixOperator) }}true{{ end }}
{{- end }}
