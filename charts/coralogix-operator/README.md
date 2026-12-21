# coralogix-operator

![Version: 2.28.0](https://img.shields.io/badge/Version-2.28.0-informational?style=flat-square) ![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square) ![AppVersion: 2.28.0](https://img.shields.io/badge/AppVersion-2.28.0-informational?style=flat-square)

Coralogix Operator Helm Chart

**Homepage:** <https://github.com/coralogix/coralogix-operator>

## Maintainers

| Name | Email | Url |
| ---- | ------ | --- |
| Coralogix | <platform@coralogix.com> |  |

## Source Code

* <https://github.com/coralogix/coralogix-operator>

## Requirements

Kubernetes: `>=1.16.0-0`

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| additionalLabels | object | `{}` | Custom labels to add into metadata |
| affinity | object | `{}` | ref: https://kubernetes.io/docs/concepts/configuration/assign-pod-node/ |
| coralogixOperator | object | `{"apiErrorDetails":{"enabled":false},"domain":"","image":{"fips":false,"pullPolicy":"IfNotPresent","repository":"coralogixrepo/coralogix-operator","tag":""},"labelSelector":{},"leaderElection":{"enabled":true},"namespaceSelector":{},"prometheusRules":{"enabled":true},"reconcileIntervalSeconds":{"alert":"","alertScheduler":"","apiKey":"","customRole":"","dashboard":"","dashboardsFolder":"","group":"","integration":"","outboundWebhook":"","prometheusRule":"","quotaAllocationRuleSet":"","recordingRuleGroupSet":"","ruleGroup":"","scope":"","tcoLogsPolicies":"","tcoTracesPolicies":"","view":"","viewFolder":""},"region":"","resources":{},"secrets":{"access":"all","namespaces":[]},"securityContext":{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"readOnlyRootFilesystem":true},"validationWebhook":{"enabled":false}}` | Coralogix operator container config |
| coralogixOperator.domain | string | `""` | Coralogix Account Domain |
| coralogixOperator.image | object | `{"fips":false,"pullPolicy":"IfNotPresent","repository":"coralogixrepo/coralogix-operator","tag":""}` | Coralogix operator Image |
| coralogixOperator.image.fips | bool | `false` | Select the image built with Go Cryptographic Module v1.0.0 and FIPS mode enabled. Appends -fips to the chart appVersion unless image.tag is overridden. |
| coralogixOperator.labelSelector | object | `{}` | A selector to filter custom resources (by the custom resources' labels). {} matches all custom resources. Cannot be set to nil. |
| coralogixOperator.leaderElection | object | `{"enabled":true}` | Enable leader election for controller manager. Enabling this will ensure there is only one active controller manager. |
| coralogixOperator.namespaceSelector | object | `{}` | A selector to filter namespaces (by the namespace's labels). {} matches all namespaces. Cannot be set to nil. |
| coralogixOperator.reconcileIntervalSeconds | object | `{"alert":"","alertScheduler":"","apiKey":"","customRole":"","dashboard":"","dashboardsFolder":"","group":"","integration":"","outboundWebhook":"","prometheusRule":"","quotaAllocationRuleSet":"","recordingRuleGroupSet":"","ruleGroup":"","scope":"","tcoLogsPolicies":"","tcoTracesPolicies":"","view":"","viewFolder":""}` | The interval in seconds to reconcile each custom resource |
| coralogixOperator.region | string | `""` | Coralogix Account Region |
| coralogixOperator.resources | object | `{}` | resource config for Coralogix operator |
| coralogixOperator.secrets.access | string | `"all"` | `all` (the default) gives the operator the Secrets of every namespace, with a ClusterRole. `namespaces` limits it to the namespaces of `secrets.namespaces`, with a Role in each and a Secret watch that lists only them. `none` gives it no Secret access: no rule and no Secret watch. A resource that names a Secret in a namespace without access fails with an error that says so, and so does an ApiKey. Everything else works. See docs/secret-access.md. |
| coralogixOperator.secrets.namespaces | list | `[]` | The namespaces for `access: namespaces`: the release namespace when empty. A resource that names a Secret, and an ApiKey, must be in one of them. |
| coralogixOperator.securityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"readOnlyRootFilesystem":true}` | Security context for Coralogix operator container |
| coralogixOperator.validationWebhook.enabled | bool | `false` | Run the validation webhook. Not available in this release: the chart ignores this value. |
| crds.create | bool | `true` | Specifies whether the CRDs should be created. |
| deployment.podLabels | object | `{}` | Pod labels for Coralogix operator |
| deployment.replicas | int | `1` | How many coralogix-operator pods to run |
| fullnameOverride | string | `""` | Provide a name to substitute for the full names of resources |
| imagePullSecrets | list | `[]` |  |
| nameOverride | string | `""` | Provide a name in place of coralogix-operator for `app:` labels |
| nodeSelector | object | `{}` | ref: https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/ |
| podAnnotations | object | `{}` | Annotations to add to the operator pod |
| secret | object | `{"annotations":{},"create":true,"data":{"apiKey":""},"labels":{},"secretKeyReference":{}}` | Configuration for Coralogix operator secret |
| secret.annotations | object | `{}` | Annotations to add to the Coralogix operator secret |
| secret.create | bool | `true` | Indicates if the Coralogix operator secret should be created |
| secret.data | object | `{"apiKey":""}` | Coralogix operator secret data |
| secret.labels | object | `{}` | Labels to add to the Coralogix operator secret |
| secret.secretKeyReference | object | `{}` | secret.data and secret.secretKeyReference should be mutually exclusive. |
| securityContext | object | `{"fsGroup":2000,"runAsGroup":2000,"runAsNonRoot":true,"runAsUser":2000,"seccompProfile":{"type":"RuntimeDefault"}}` | ref: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/ |
| serviceAccount | object | `{"annotations":{},"create":true,"name":""}` | ref: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/ |
| serviceAccount.annotations | object | `{}` | Annotations to add to the service account |
| serviceAccount.create | bool | `true` | Specifies whether a service account should be created |
| serviceAccount.name | string | `""` | If not set and create is true, a name is generated using the fullname template |
| serviceMonitor | object | `{"create":true,"labels":{},"namespace":"","namespaceSelector":{"enabled":false}}` | Service monitor for Prometheus to use. |
| serviceMonitor.create | bool | `true` | Specifies whether a service monitor should be created. |
| serviceMonitor.labels | object | `{}` | Additional labels to add for ServiceMonitor |
| serviceMonitor.namespace | string | `""` | If not set, the service monitor will be created in the same namespace as the operator. |
| serviceMonitor.namespaceSelector.enabled | bool | `false` | Useful when the service monitor is deployed in a different namespace than the operator. |
| tolerations | list | `[]` | ref: https://kubernetes.io/docs/concepts/configuration/taint-and-toleration/ |
| volumeMounts | list | `[]` | Additional volumeMounts on the output Deployment definition. |
| volumes | list | `[]` | Additional volumes on the output Deployment definition. |

