# Check resources before Kubernetes stores them

The operator can run a validating admission webhook. With it, `kubectl apply` fails when the Coralogix API would reject the resource. Without it, the apply succeeds, and the error shows later in the `RemoteSynced` condition of the resource.

The webhook is off by default.

> **Not available in this release.** The operator ignores `-validation-webhook`, and the chart ignores `coralogixOperator.validationWebhook.enabled` and renders none of the objects below. An install that turned it on loses these objects at the next upgrade. The rest of this page describes the webhook as it will work.

## How it works

Before Kubernetes stores a resource, the API server sends it to the operator. The operator builds the request that its next reconcile would send, and sends it to the Coralogix API with `validate_only=true` ([AIP-163](https://google.aip.dev/163)). The flag is a query parameter, or a field of the JSON body when the API reads the whole request from the body. The API runs every check of the real call, and stores nothing.

| Resource | Request that the webhook sends |
| --- | --- |
| New (no `status.id`) | The Create call, with `validate_only=true` |
| Existing (has `status.id`) | The Update call with the same id and update mask, with `validate_only=true` |
| A singleton or a list that one write replaces | The Update call, with `validate_only=true` |

The request is the same as the reconcile request. It goes through the same conversion and the same hooks.

Example: a resource whose name the API rejects.

```console
$ kubectl apply -f thing.yaml
Error from server (Forbidden): error when creating "thing.yaml": admission webhook "validate-only.coralogix.com" denied the request: the Coralogix API rejected this Thing (HTTP 400): name must not be empty
```

The text after the status (`name must not be empty`) shows only with `-api-error-details`. Without it, the rejection ends at `(HTTP 400)`.

## Which resources it checks

Only kinds whose Coralogix API accepts `validate_only` on their Create or Update call. The chart lists them in the rules of the `ValidatingWebhookConfiguration`. Other kinds are not sent to the webhook, and work as before. The list grows as Coralogix APIs add the parameter. In this release no kind is in the list yet: turning the webhook on sets up its certificate and Service, and checks nothing until a later release adds a kind.

The webhook does not check:

- a resource outside the operator selectors (`coralogixOperator.labelSelector` and `coralogixOperator.namespaceSelector`);
- a delete;
- an update that does not change the `spec` (a label, an annotation, or a status change);
- a resource that is being deleted;
- a resource whose request cannot be built yet, such as a missing Secret. The reconcile reports these.
- a resource that refers to a resource that does not exist yet, or that has no id yet. The webhook allows it with a warning, and the reconcile reports any error.

A reference is not ready when both resources are applied together: Kubernetes admits the second resource before the operator creates the first one in Coralogix. Kubernetes admits a resource only once, so the second resource is never checked:

```console
$ kubectl apply -f router.yaml
Warning: the Coralogix API did not check this GlobalRouter: Connector "slack" has no id yet; the operator reports any error in the status of the resource
globalrouter.coralogix.com/main created
```

To check it, apply the referenced resource first, and wait until it has its id:

```bash
kubectl apply -f connector.yaml
kubectl wait --for=condition=RemoteSynced -f connector.yaml --timeout=60s
kubectl apply -f router.yaml
```

## What it answers

| Answer of the Coralogix API | Result |
| --- | --- |
| 2xx | The resource is stored. |
| 400, 409, or 422 | The resource is rejected. The message holds the HTTP status. With `-api-error-details` (chart `coralogixOperator.apiErrorDetails.enabled`) it also holds the `message` field of the API answer, on one line, cut to 512 characters. |
| Anything else (5xx, 429, 401, 403, no answer in 8 seconds) | The resource is stored, with a warning. The operator reports any error in the status of the resource. |

The webhook never blocks a write when it cannot get an answer. An error inside the operator's check, such as a panic, allows the write with a warning too. The `failurePolicy` of the configuration is `Ignore`, so a webhook that is down or slow allows the write too.

A Create check can answer 409 for a short time after the operator created the remote resource and before it saved `status.id`. An edit of the `spec` in that window can be rejected. Apply it again a moment later.

`kubectl apply --dry-run=server` runs the check too. `validate_only` stores nothing, so the webhook declares no side effects.

## Enable it

```yaml
coralogixOperator:
  validationWebhook:
    enabled: true
```

The chart then adds:

- a Service `<release>-coralogix-operator-validation` on port 443, to port 9443 of the operator;
- a Secret `<release>-coralogix-operator-validation-cert` for the certificate (empty at install);
- a `ValidatingWebhookConfiguration` with the same name;
- a Role and a ClusterRole that let the operator read and update only that Secret and that configuration.

The operator makes its own CA and serving certificate ([cert-controller](https://github.com/open-policy-agent/cert-controller)). It writes them into the Secret, and writes the CA into the `caBundle` of the configuration. It renews them before they expire. You need no cert-manager.

At the first start the webhook serves only after the kubelet mounts the filled Secret into the pod. That can take a minute. With the webhook on, the pod reports ready only when the webhook serves, so a rollout waits for it. Until then, writes are allowed and not checked. The operator reconciles resources during the wait.

When the operator cannot read or write the Secret or the `caBundle` (for example, the roles are missing), the kubelet never mounts the certificate, or the webhook server cannot start, the webhook stays off until the operator restarts, and the operator logs the error. The controllers keep running, and the pod reports ready, so the webhook never blocks a rollout. Writes are then allowed and not checked. Look for `The validation webhook stopped` in the operator log.

## Security notes

- The webhook sends the resource to the same Coralogix API, with the same API key, as the reconcile. It sends nothing else.
- The webhook never logs a request body, an API answer body, or a raw API error. A warning holds only fixed text and the HTTP status. A rejection holds the `message` field of the API answer only with `-api-error-details`, because that field can repeat a value of the request, also a value that the operator read from a Secret.
- The Secret holds the private key of the CA. Anyone who can read it can sign a certificate that the API server trusts for this webhook. Keep Secret read access in the operator namespace limited.
- The roles name the Secret and the configuration. The operator reads them with a list and a watch that select that one name, so RBAC with `resourceNames` allows it. It cannot read other Secrets with these roles.
- `-secret-access` does not limit the certificate Secret: it is the operator's own, not a Secret that a resource names.
- The webhook server does not check who calls it, like most admission webhooks. A pod that can reach port 9443 of the operator can send a made-up admission request. The operator then runs the check: it reads the Secrets that the resource names (within `-secret-access`) and calls the Coralogix API with its key. A caller can use up the rate limit of that key, and with `-api-error-details` a rejection can repeat a value of such a Secret. To limit this, allow traffic to port 9443 only from the API server, for example with a NetworkPolicy, and keep `-api-error-details` off.
- The check relies on the API to store nothing when `validate_only` is true. An API publishes the parameter only after its backend implements it; a backend that ignored it would do the real write on every apply and every server-side dry run.

## GitOps tools

The operator writes the `caBundle` of the configuration and the data of the Secret. A tool that compares the live objects with the chart shows a difference there. Tell it to ignore these fields. For Argo CD:

```yaml
ignoreDifferences:
  - group: admissionregistration.k8s.io
    kind: ValidatingWebhookConfiguration
    jsonPointers:
      - /webhooks/0/clientConfig/caBundle
  - kind: Secret
    name: <release>-coralogix-operator-validation-cert
    jsonPointers:
      - /data
```

A sync that replaces the Secret with the empty chart copy makes the operator issue a new CA and write it again. Writes are not checked until the new certificate is mounted.
