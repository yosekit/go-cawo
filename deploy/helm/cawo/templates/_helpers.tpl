{{- define "cawo.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "cawo.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "cawo.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end }}

{{- define "cawo.labels" -}}
helm.sh/chart: {{ include "cawo.chart" . }}
app.kubernetes.io/name: {{ include "cawo.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "cawo.controllerName" -}}
{{- printf "%s-controller" (include "cawo.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "cawo.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "cawo.controllerName" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{- define "cawo.watchNamespace" -}}
{{- $wn := .Values.controller.watchNamespace }}
{{- if $wn }}
{{- $wn }}
{{- else }}
{{- .Release.Namespace }}
{{- end }}
{{- end }}

{{- define "cawo.postgresSecretName" -}}
{{- printf "%s-postgres" (include "cawo.fullname" .) }}
{{- end }}

{{- define "cawo.postgresServiceName" -}}
{{- printf "%s-postgres" (include "cawo.fullname" .) }}
{{- end }}

{{- define "cawo.postgresEnv" -}}
- name: POSTGRES_USER
  valueFrom:
    secretKeyRef:
      name: {{ include "cawo.postgresSecretName" . }}
      key: postgres-user
- name: POSTGRES_PASSWORD
  valueFrom:
    secretKeyRef:
      name: {{ include "cawo.postgresSecretName" . }}
      key: postgres-password
- name: POSTGRES_DB
  valueFrom:
    secretKeyRef:
      name: {{ include "cawo.postgresSecretName" . }}
      key: postgres-db
{{- end }}

{{/* Сервер включён если есть Postgres из chart или внешний DSN через Secret */}}
{{- define "cawo.deployServer" -}}
{{- if and .Values.server.enabled (or .Values.postgres.enabled .Values.server.externalDatabase.enabled) -}}true{{- else -}}false{{- end -}}
{{- end }}

{{- define "cawo.serverServiceAccountName" -}}
{{- if .Values.server.serviceAccount.create }}
{{- default (printf "%s-api" (include "cawo.fullname" .)) .Values.server.serviceAccount.name }}
{{- else }}
{{- "default" }}
{{- end }}
{{- end }}
