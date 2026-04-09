{{/*
Expand the name of the chart.
*/}}
{{- define "scalewhale.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "scalewhale.labels" -}}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version }}
app.kubernetes.io/name: {{ include "scalewhale.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "scalewhale.selectorLabels" -}}
app.kubernetes.io/name: {{ include "scalewhale.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
