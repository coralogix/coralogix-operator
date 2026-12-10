# Limit the Secret access of the operator

By default the Helm chart gives the operator access to the Secrets of every namespace, with a ClusterRole. The operator uses Secrets in three ways:

- A resource that names a Secret (`urlSecretKeyRef`, `headersFromSecret`, `templateSecretKeyRef`, `parametersFromSecret` and similar fields) is read from the Secret in its own namespace when the operator creates or updates it.
- An `ApiKey` makes a Secret named `<name>-secret` in its namespace, and writes the value of the key into it.
- A controller of a kind with such fields (`Connector`, `OutboundWebhook`, `Preset`) watches Secrets, so a change of a Secret reconciles the resources that name it. The watch reads names only, never the data.

If that is more access than you want, choose a mode with `coralogixOperator.secrets.access`:

| Mode | Access | Chart | What changes |
| --- | --- | --- | --- |
| `all` (default) | Secrets of every namespace | ClusterRole | Nothing. |
| `namespaces` | Secrets of `coralogixOperator.secrets.namespaces` | Role and RoleBinding in each namespace | The Secret watch lists only those namespaces. A resource, and an `ApiKey`, in another namespace fails when it needs a Secret. |
| `none` | No Secrets | No Secret rule | No controller watches Secrets. A resource that names a Secret fails, and so does every `ApiKey`. |

The other kinds work as before in every mode. A resource that sets its value inline, with no Secret, needs no Secret access. This includes an `OutboundWebhook`, a `Connector`, a `Preset` and an `Integration`.

## Existing ApiKeys

A mode that does not allow the namespace of an `ApiKey` does not remove the key. The key stays in Coralogix, and the Secret `<name>-secret` that holds its value stays in the cluster. But the operator no longer reconciles the resource: every reconcile fails with `ValidationFailed`, so a change to the `ApiKey` (its name, permissions or active flag) never reaches Coralogix, and the Secret is not refreshed. Deleting the `ApiKey` still deletes the key in Coralogix. To change a key again, allow its namespace first.

## Examples

Only the Secrets of the namespace of the operator:

```yaml
coralogixOperator:
  secrets:
    access: namespaces
```

Two namespaces:

```yaml
coralogixOperator:
  secrets:
    access: namespaces
    namespaces: [observability, platform]
```

No Secret access at all:

```yaml
coralogixOperator:
  secrets:
    access: none
```

## What a resource sees

The operator checks the mode before it reads or writes a Secret, so a resource outside the limit fails before any change in Coralogix. The `RemoteSynced` condition and the reconcile error show fixed diagnostics only, as for every error, and a denial adds the mode: for example `RemoteCreationFailed (operation=create, category=secret-access, secret-access=namespaces)`. The namespaces are not in the condition, so compare the namespace of the resource with `coralogixOperator.secrets.namespaces`. An `ApiKey` fails with the reason `ValidationFailed`, and no key is made.

## Without the chart

The chart passes the mode as flags. The operator reads them from the command line or the environment:

| Flag | Environment variable | Value |
| --- | --- | --- |
| `-secret-access` | `SECRET_ACCESS` | `all` (default), `namespaces`, or `none` |
| `-secret-namespaces` | `SECRET_NAMESPACES` | Comma separated namespaces. Needs `-secret-access=namespaces`. |

Grant the same access with RBAC. For `namespaces`, a Role in each namespace with `get`, `list`, `watch`, `create`, `update` and `patch` on `secrets`. For `all`, the same rule in a ClusterRole, as `config/rbac/role.yaml` has it. `delete` is not needed.
