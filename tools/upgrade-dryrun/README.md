# upgrade-dryrun

`upgrade-dryrun` shows what changes when the operator is upgraded, with the same custom resources (CRs): the Coralogix API requests, the remote objects, the stored CRs, and what the new version can delete.

It runs the operator on your machine against two local stand-ins:

- **A private Kubernetes API server** (envtest: kube-apiserver and etcd). It has no nodes and no pods. It starts empty, and the tool deletes it at the end. No kind cluster is needed.
- **A fake Coralogix API** over HTTPS on 127.0.0.1. It stores what the operator writes, answers so that the operator continues, and records each request.

Nothing reaches a real cluster or the real Coralogix API. The operator gets a dummy API key.

## What it does

The old version is `--from`, the new version is `--to` (default: `--from` again). A run has two stages.

**Upgrade stage**, in one cluster:

| Step | What happens |
|---|---|
| `create` | The tool loads the snapshot with the CRDs of the old version and starts the old version. It creates each object. |
| `before` | The tool restarts the old version. It sends one Update for each object. |
| `repeat` | The tool restarts the old version again. A remote field that differs between `before` and `repeat`, such as a random UUID, is volatile. |
| `crds` | The tool applies the CRDs of the new version, as a Helm upgrade does, and waits until the API server serves the new schema. It checks every stored object against the new CRDs. The API server refuses a CRD that drops a stored version; the tool marks every version that the old CRD lists as stored, as on a cluster that ran older releases. |
| `bridge` | The tool restarts the old version with the new CRDs and the new ClusterRole: during a Helm upgrade the old pod can stay leader for some time. With `--skip-rejected`, the objects that only the new CRDs accept go in now, so the old version meets fields that it does not know; the tool then runs the bridge twice, to find the volatile fields of those objects. |
| `after` | The tool starts the new version. It sends one Update for each object. |
| `delete` | The new version deletes every CR. Each CR and each remote object must go away. |

**Fresh stage**, in a second cluster: the tool loads the snapshot with the CRDs of the new version, and the new version creates each object.

Each version runs with only its own ClusterRole, as a Helm install gives it: the ClusterRole of the Helm chart of its ref (`charts/coralogix-operator/templates/cluster_role.yaml`), or `config/rbac/role.yaml` when the ref has no chart. A rule of the chart that depends on a value, such as the Secret rule of `coralogixOperator.secrets.access`, takes the chart default; a condition that the tool does not know stops the run. A phase ends when every object is handled and the fake got no request for `--quiet`.

## What it reports

The main result compares the Update of each Alert in `before` with its Update in `after`, field by field:

```text
Operator v2.24.1 -> my-branch

Alert  5 checked   0 same   0 expected   0 fixed   5 unexpected: 5 changed   0 failed   0 not handled   0 no write   0 not stable
Connector  2 objects   not checked: their requests are not compared

Changes by field:
  5 Alerts  alertDefProperties.description   "logs-threshold alert example" -> "injected change"

CHANGED      Alert default/logs-threshold   PUT /mgmt/openapi/5/alerts/alerts/v3
  alertDefProperties.description   "logs-threshold alert example" -> "injected change"
```

- In a request, `null` and `[]` are the same as an absent field: the API reads them the same. `""`, `0`, `false`, and `{}` differ from an absent field (see "Expected changes" for the exception). A number is compared as it is sent: `1` and `1.0` differ.
- Lists are compared in order. A list with the same items in another order is one change: `order changed`.
- A kind other than Alert is loaded, because an Alert can refer to it, but its requests are not compared. The summary shows it as `not checked`, never as the same.
- A new method, route, or query is a change of `(request)`. A new form of the API key header is a change of `(header) Authorization`; a new content type is a change of `(header) Content-Type`. The report never holds the key.

Every finding:

| Finding | Meaning |
|---|---|
| `CHANGED` | The Update of the Alert differs between `before` and `after`. |
| `BRIDGE CHANGED`, `BRIDGE FAILED`, ... | The old version, with the new CRDs, sends another Update, or has a problem. |
| `CREATE CHANGED` | The Create of the Alert by the new version (fresh stage) differs from the Create by the old version. The idempotency key `requestId` counts only by its presence. A remote id of a referenced object, such as the target of a flow or a webhook, counts as the CR that it names: the fake makes ids from Create bodies, so a new version can give the same CR another id. |
| `FAILED` | `RemoteSynced` is False in the phase. The reason of the condition is shown. |
| `NOT HANDLED` | The operator set no condition before the phase timeout. When the operator log shows a panic for the Alert, the reason names the function, such as `panic in v1beta1.expandLogsUniqueCount`, and the phase does not wait for that Alert. |
| `NO WRITE` | The Alert is synced, but no Update reached the API. |
| `NOT STABLE` | The operator sent different Updates for one Alert in one phase. |
| `SPEC REWRITTEN` | The operator, or the new CRDs (phase `crds`), changed a stored spec of any kind. See below. |
| `CRD REMOVED` | The new version has no CRD for a kind of the old version. Helm deletes the CRD and every object of the kind, and the operator deletes their remote objects. The number of objects is shown. Later loads, such as the fresh stage, leave those objects out. |
| `ORPHAN` | A remote Alert of the fresh stage that no Alert names in its status: a duplicate Create. (In the upgrade stage, the delete phase finds one: nothing deletes it.) |
| `CRD UPGRADE REFUSED` | The API server refuses the CRDs of the new version, such as a CRD that drops a stored version. Helm fails; no later step runs. |
| `API HOST CHANGED` | In `bridge`, `after`, or `delete`, the operator calls a host that the old version did not call in `create`, `before`, or `repeat`, such as `api.<domain>` instead of `<domain>`. An egress allowlist or a proxy rule for the old host stops the operator. When the old version made no request at all, the host is not compared, and a note says so. |
| `METADATA` | The finalizers, labels, or annotations of a CR differ between `before` and `after`, such as a renamed finalizer. |
| `REMOTE CREATED`, `REMOTE DELETED`, `REMOTE CHANGED` | A remote object of any kind (webhook, connector, preset, SLO, Alert) differs between the end of `before` and the end of `after`. The field changes of Alerts are in `CHANGED`. |
| `NOT DELETED` | After the `delete` phase, a CR is still there (its finalizers are shown), or a remote object got no Delete. |
| `REJECTED` | The CRD of the old version rejected the object when the tool loaded it (an unknown field is an error), or the CRD of the new version rejects the stored object or its status (`(status)`). The field errors are shown. |
| `REF FAILED`, `REF NOT HANDLED` | A referenced object, such as a webhook, is not synced. The Alerts that refer to it fail too; this names the cause. |
| `RBAC DENIED` | The operator made a call that its ClusterRole does not allow, such as `list secrets`. |
| `OPERATOR STOPPED` | The operator stopped by itself in a phase. The run goes on. |
| `UNSUPPORTED` | The operator called an endpoint that the fake does not answer. Add it to `internal/fake`. |

An Alert can get the same Update twice in one phase. The status that the operator writes after an Update starts one more reconcile. Only different Updates are a finding.

### Spec rewrites

After each phase, the tool compares the spec of each object, of every kind, in the API server with the spec before the phase:

```text
SPEC REWRITTEN Alert default/logs-threshold (in phase bridge, by v2.0.5)
  spec.alertType.logsThreshold.evaluationDelayMs   30000 -> (absent)
```

This example is T8 (see "Test"): v2.0.5, still the leader after the CRD upgrade, writes back an Alert with a field that it does not know, and drops the field.

A rewrite by the old version before the upgrade (its phases `create`, `before`, and `repeat`) is listed apart, as no finding: the clusters that run the old version have it already, and the upgrade does not change it. A rewrite in a later phase, or by the new version, is a finding.

```text
Rewritten by v2.0.3 before the upgrade (clusters that run it have them already; the upgrade does not change them; no finding):
  1 spec    Alert in phase create   spec.enabled   false -> true
```

This example is a real bug of v2.0.3: the operator dropped `enabled: false` when it wrote the Alert back, and the API server applied the CRD default `true`. Both versions then send the same Update, because the stored spec is already wrong before the upgrade.

These changes are normalized, not rewritten: the operator reads the same value. The report lists them, as no finding.

- An equal quantity in another form, such as `"100.4" -> "100400m"`, in a Quantity field (int-or-string).
- A field that the API server adds with its CRD default.

A removed value is always a rewrite, even an empty one such as `""` or `false`. A version can read an absent field and an empty one differently: Alert `spec.accessPolicy: ""` deletes the policy, and an absent one leaves it alone. The CRD schema cannot tell such a field from one that reads both the same.

### Notes

Notes are no finding:

- The API base path changed, such as `/mgmt/openapi/3 -> /mgmt/openapi/5`. Each path reaches the same API. (A new host is a finding: `API HOST CHANGED`.)
- A field of a remote object that the old version changes on each write, such as the random UUID of a generic webhook without one. The remote comparison leaves it out.

### Expected changes

The tool marks a change as expected when the API contracts of the two versions explain it. No list is written by hand: each version pins a Management SDK, and the SDK module ships its contract (`openapi.yaml`). A field that a new SDK adds therefore passes with no edit of this tool or of the operator.

| Change | Expected when | Reason in the report |
|---|---|---|
| A field is added | The request schema of the new contract has the field, and the old one does not. The old version could not send it. | `new in the API of <to>` |
| A field is removed | The old contract has the field, and the new one does not. | `no longer in the API of <to>` |
| `""`, `0`, or `false` is added or removed | The new contract marks presence (`x-coralogix-presence`) on its fields, and this scalar has none: the API reads the empty value as unset. | `an empty value without presence: the API reads it as unset` |

Every other change is unexpected, such as a new value of a field that both contracts have (`enabled: true -> false`), or a new route. An Alert whose every change is expected has the status `expected`; its changes are listed in "Changes by field" with their reasons.

A version that is not a git ref (`--from-binary`, `--to-binary`) has no known contract. Then no change is expected, and a note says so.

**Approved.** A change that the contracts do not explain stays unexpected until a reviewer approves it. See "Approve an intended change".

**Fixed.** An Alert that the old version fails on (failed, not handled, or not stable), and that the new version syncs, is `fixed`, not a finding. Its new remote object, its new finalizer, and the same old problem in the bridge phase are no finding either. A missing write (`no write`) is never fixed.

### Approve an intended change

An upgrade can change behavior on purpose, such as a fix of a default. The contracts cannot explain it, so it is a finding. A reviewer approves it in an approvals file (`--approvals <file>`):

```yaml
approvals:
  - in: request                      # request, remote, spec, or metadata; leave out to match each
    path: alertDefProperties.enabled # the path that the report shows; [*] matches any list index
    kind: changed                    # changed, added, removed, or order; leave out to match each
    before: true                     # leave out to match any old value
    after: false                     # leave out to match any new value
    reason: the new version fixes the default of enabled
```

- Each change that an entry matches is expected, with the reason `approved: <reason>`. An Alert whose every change is expected is `expected`.
- `in` names the place of the change: `request` (an Update, a fresh Create, or a bridge Update of an Alert), `remote` (a stored remote object), `spec` (a spec that the operator rewrote; the path has no `spec.`), or `metadata`.
- `reason` is required. The release notes show it.
- An entry that matches no change gets a note: remove it, because a later upgrade may need another value.
- An approval never hides a problem: a failed, not handled, or not stable Alert, a missing RBAC rule, or a remote object that nothing explains stays a finding.
- The file is only for intended changes of behavior. A field that a new SDK adds, or removes, needs no entry: the contracts explain it. So a regenerated kind never needs an edit of the file.
- `--from-report` takes `--approvals` too: a reviewer approves a change of a saved report with no new run.

`testdata/approvals-example.yaml` is an example file with the same keys, and a comment on each key.

**What the reviewer sees.** For example, say that v2.25.0 changes `enabled` on purpose. The dry run of v2.24.1 -> v2.25.0 shows the change in the Updates and in the fresh Creates, as unexpected, and exits 1:

```text
Operator v2.24.1 -> v2.25.0

Alert  4 checked   1 same   0 expected   0 fixed   3 unexpected: 3 changed   0 failed   0 not handled   0 no write   0 not stable

Changes by field:
  3 Alerts  alertDefProperties.enabled   true -> false

CHANGED      Alert default/error-rate   PUT /mgmt/openapi/5/alerts/alerts/v3
  alertDefProperties.enabled   true -> false
CHANGED      Alert default/latency   PUT /mgmt/openapi/5/alerts/alerts/v3
  alertDefProperties.enabled   true -> false
CHANGED      Alert default/no-logs   PUT /mgmt/openapi/5/alerts/alerts/v3
  alertDefProperties.enabled   true -> false
CREATE CHANGED Alert default/error-rate   POST /mgmt/openapi/5/alerts/alerts/v3
  alertDefProperties.enabled   true -> false
CREATE CHANGED Alert default/latency   POST /mgmt/openapi/5/alerts/alerts/v3
  alertDefProperties.enabled   true -> false
CREATE CHANGED Alert default/no-logs   POST /mgmt/openapi/5/alerts/alerts/v3
  alertDefProperties.enabled   true -> false
```

The reviewer checks that this is the intended change, and adds the entry of the YAML example above (`reason: the new version fixes the default of enabled`) to the approvals file. The entry is `in: request`, so it approves the Updates and the fresh Creates. The same run with `--approvals` shows the change as expected, with its reason, and exits 0:

```text
Operator v2.24.1 -> v2.25.0

Alert  4 checked   1 same   3 expected   0 fixed   0 unexpected: 0 changed   0 failed   0 not handled   0 no write   0 not stable

Changes by field:
  3 Alerts  alertDefProperties.enabled   true -> false   (expected: approved: the new version fixes the default of enabled)
```

The release notes list the change under "Behavior changes" (see "Release notes").

### Release notes

`--output release-notes` writes the notes of the upgrade for users, in Markdown, from the report:

```markdown
## Operator v2.24.1 -> v2.25.0

### Behavior changes

- `alertDefProperties.enabled` changed in the API requests of Alert (3 objects): the new version fixes the default of enabled

### API changes

- `ignoreInfinity` added in the API requests of Alert (475 objects): new in the API of v2.25.0

### Fixed

- 1 Alert   in phase before, reason RemoteCreationFailed: the old version failed on them, and the new version syncs them

### Not checked

- Connector (2 objects): the dry run does not compare their requests
```

- "Behavior changes" are the approved changes. "API changes" are the changes that the contracts explain. An empty value without presence changes nothing that the API reads, so the notes leave it out.
- A report with an unexpected finding gets a warning at the top: the notes list only the expected changes.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | No unexpected finding: every Alert is the same, expected (by the contracts or an approval), or fixed. |
| 1 | An unexpected finding. |
| 2 | The tool failed. |

**The report shows the values of changed fields.** A value comes from the snapshot, so keep the report as private as the snapshot.

## Run

```bash
make upgrade-dryrun
KUBEBUILDER_ASSETS="$(make -s upgrade-dryrun-assets)" \
  bin/upgrade-dryrun --from v2.0.3 --to v2.0.4 --snapshot tools/upgrade-dryrun/testdata/t2-enabled.yaml
```

- `--from` and `--to` are any git refs of this repository. `HEAD` is the last commit: the tool warns when the working tree has changes that are not committed. The tool builds the operator at that ref in a temporary git worktree, so your working tree does not change. It caches the binary, the CRDs, and the ClusterRole by commit and Go version.
- `--from-binary` and `--from-crds` (or `--to-binary` and `--to-crds`) run an operator that you built instead. When the CRD directory is `config/crd/bases` of a checkout, the role is the chart ClusterRole of it, or its `config/rbac/role.yaml`. Otherwise pass the role file of the same version with `--from-role` (or `--to-role`): the operator never runs as a cluster admin, so the tool stops when it has no role.
- `--output json` writes the report as JSON, for CI. `--output markdown` writes a table of each kind (same, expected, fixed, unexpected), the expected changes with their reasons, the fixed Alerts, and the text report, for a pull request. `--output release-notes` writes the release notes (see "Release notes").
- `--approvals <file>` reads the changes that a reviewer approved (see "Approve an intended change"). A bad file stops the tool before the run.
- `--from-report <file>` reads a JSON report of an earlier run, applies `--approvals`, and writes it in the format of `--output`, with its exit code. It runs no dry run.
- `--snapshot` is the YAML of `kubectl get <kinds> -A -o yaml`, or YAML documents separated by `---`. The tool removes `status` and the metadata that the API server owns.
- `--skip-rejected` loads the objects that the CRD of `--from` rejects, and the objects that refer to them, only after the CRD upgrade, in the `bridge` phase (with `--no-bridge`, it leaves them out). An object of a kind that the CRDs of `--from` do not have counts as rejected. Without the flag it is a `REJECTED` finding. A phase waits only for the kinds that its version has, so the old version in `bridge` is never blamed for a kind that only the new version has. Their Updates in `after` are compared with their Updates in `bridge`. The fresh stage leaves them out.
- `--write-alert-scenarios <file>` writes every Alert scenario of `--from` (default `HEAD`) as a snapshot, and runs no dry run. See "Every Alert scenario".
- `--quiet` (10s), `--settle` (60s), and `--phase-timeout` (30m) set how long a phase waits. The timeout covers the whole phase, every load wave included. `--no-bridge`, `--no-delete`, and `--no-fresh` skip a step.
- `--keep` keeps the run files: the kubeconfigs, the operator logs, and `record.json`. **`record.json` holds the request bodies. A body can hold a credential of the snapshot. Keep the file private.**

Secrets:

- A snapshot holds no Secret, and the tool never loads one: it drops every object that is not a `coralogix.com` CR.
- For each Secret key that a CR names (any `{name, key}` below a field whose name holds `secret`, such as `urlSecretKeyRef`), it creates a placeholder Secret. Each key gets its own value, a URL with a hash of the namespace, the Secret, and the key. So a version that reads another key sends another value, and the report shows it. No real credential reaches the run.

Run the tool inside this repository, because it builds the operator from git refs.

Run one dry run at a time on a host. Every operator version opens its profiler on `0.0.0.0:8888`, and no flag changes it. The tool waits up to 30 seconds for the port, then stops with a clear error. A container has its own network, so dry runs in separate containers do not collide.

### macOS

The operator trusts the fake through `SSL_CERT_FILE`. On macOS, Go reads `SSL_CERT_FILE` only from Go 1.27. The tool stops with a clear error when an operator binary was built with an older Go. Build with Go 1.27 or newer (`GOTOOLCHAIN=go1.27.0+auto`), or run the tool on Linux.

## Run in CI on a snapshot

`.github/workflows/upgrade-dryrun-snapshot.yaml` is a reusable workflow. Another repository calls it on a pull request that changes the operator version, with its own snapshot. The caller uploads the snapshot as an artifact of its run, and passes the two versions:

```yaml
jobs:
  snapshot:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/upload-artifact@v4
        with:
          name: operator-snapshot
          path: |
            snapshots/alerts.yaml
            snapshots/approvals.yaml
  dry-run:
    needs: snapshot
    uses: coralogix/coralogix-operator/.github/workflows/upgrade-dryrun-snapshot.yaml@main
    with:
      from: v2.24.1
      to: v2.25.0
      snapshot-artifact: operator-snapshot
      snapshot-file: alerts.yaml
      approvals-file: approvals.yaml # optional
      name: production
      phase-timeout: 10m             # optional, default 5m: raise it for a large snapshot
      timeout-minutes: 180           # optional, default 120: raise it with phase-timeout
```

- The job fails only on an unexpected finding (exit 1) or a tool failure (exit 2). Make it a required check of the caller to gate the upgrade.
- The job summary holds the release notes and the Markdown report. A reviewer reads the expected changes there.
- To approve an intended change, the pull request adds it to the approvals file of the caller. The reviewer approves the pull request, and so the change. `snapshot-file` and `approvals-file` are paths in the artifact. An upload of two files of one directory keeps both at the root of the artifact, as in the example.
- The artifact `upgrade-dryrun-<name>` holds `report.json`, `report.md`, and `release-notes.md`.
- `phase-timeout` bounds each phase, so a stuck object cannot reach the job timeout. A phase of a large snapshot takes longer: raise both inputs together.
- Call the workflow once for each snapshot, with another `name`, such as a large export of a real environment and the small set of manifests of the repository.
- The workflow builds the tool from its own commit: the ref of the `uses` line. Pin a tag or a commit there to pin the tool.
- The report shows values of the snapshot. The summary and the artifact belong to the run of the caller: a private repository keeps them private.

## How it works

- **Name lookups.** A CR can name a backend object that no CR creates, such as `backendRef: {name: pager}` for a webhook. The tool collects every `backendRef.name` of the snapshot. The fake returns one object for each name in the webhook, alert, and SLO lists. The id of the object comes from its name, so every version gets the same id.
- **Load order.** The tool loads the snapshot in waves: an object that names another object of the snapshot in a `resourceRef` is loaded when the operator handled that object. A real apply creates everything at once, and what an operator sends for a reference that has no id yet depends on timing (v2.11.0 sends an empty flow item). In waves, each run sends the same requests. A reference cycle goes into the last wave.
- **Ids.** The fake makes the id of a new object from the body of its Create, without the `requestId` and without random (version 4) UUIDs. So the id does not depend on the order of the requests, and both stages give one object the same id. Two objects with the same body can swap ids between the stages.
- **Versions.** The tool reads CRs as plain YAML and never uses the Go types of the operator. A new CR field needs no change here. The fake knows only the endpoints and the required response fields of the checked kinds. A new endpoint shows as `UNSUPPORTED`. A new required response field fails the operator. So a gap is always visible.
- **References.** An Alert refers to webhooks, connectors, presets, SLOs, and other Alerts, by custom resource (in its namespace or another one), by backend id, or by backend name. The fake answers each of these APIs, and the lookups of backend names. A body can hold the resource flat or in a wrapper (`{"slo": {...}}`); the fake accepts both.
- **Both SDK generations.** SDKs before v1.9.4 call `https://<domain>/mgmt/openapi/3/alerts/alerts-general/v3`. Later SDKs call `https://api.<domain>/mgmt/openapi/5/alerts/alerts/v3`. The fake answers both on one store.
- **The API key.** The fake answers 401 to a request without the dummy key, as the real API does.
- **CRD checks.** The API server runs with `CRDValidationRatcheting=false`, as clusters before Kubernetes 1.30 do, so an object that a new CRD rejects is a finding even when nothing in it changed. A later Kubernetes locks this gate on, so the tool has its own version pin, `UPGRADE_DRYRUN_K8S_VERSION` in the Makefile, apart from the unit tests.

## Test

```bash
make upgrade-dryrun-test       # unit tests; runs no operator
make upgrade-dryrun-run-tests  # T1-T9 and the API server tests: builds operator versions and runs them (minutes)
UPGRADE_DRYRUN_RUN='^TestSameVersion$' make upgrade-dryrun-run-tests  # one test (go test -run)
```

| Test | Run | Pass when |
|---|---|---|
| T1 | The latest release that HEAD contains, against itself | No change, no finding |
| T2 | v2.0.3 -> v2.0.4 | `spec.enabled false -> true` rewritten in phase create by v2.0.3 |
| T3 | v2.24.1 -> v2.24.1 with one injected line | Only `alertDefProperties.description` changes, for every Alert |
| T4 | HEAD against itself, on every Alert scenario | No change, no finding, every Alert syncs |
| T6 | HEAD -> HEAD with a renamed finalizer | Every Alert keeps the old finalizer after the delete, and gets the new one |
| T7 | HEAD -> HEAD without the Secret rule in the ClusterRole | `RBAC DENIED` for a Secret call |
| T8 | v2.0.5 -> v2.24.1, `--skip-rejected` | v2.0.5 drops `evaluationDelayMs` of the Alerts that only v2.24.1 accepts, in the bridge phase |
| T9 | HEAD -> HEAD with a new CRD field, `--skip-rejected` | HEAD keeps a field that it does not know in the bridge phase: it writes only its finalizer and status |

CI: `.github/workflows/upgrade-dryrun.yaml` runs on pull requests. Its first job lists the changed files, and each other job runs only for its own files:

| Job | Runs when the pull request changes | Can fail the workflow |
|---|---|---|
| `Latest release and this commit` | A file that can change what an Alert sends (`OPERATOR_PATHS` of the workflow; not a test or a Markdown file), the Alert scenarios that it adds (`testdata/t4-alert-extras.yaml`, `testdata/t5-secrets.yaml`), or a Makefile line that names the dry run or envtest. A manual run (`workflow_dispatch`) runs it too. | No |
| `Upgrade dry-run tests` | `tools/upgrade-dryrun/` (not a Markdown file), `.github/workflows/upgrade-dryrun.yaml`, or a Makefile line that names the dry run or envtest | Yes |
| `Reusable workflow` | `.github/workflows/upgrade-dryrun-snapshot.yaml`, `.github/workflows/upgrade-dryrun.yaml`, the code of `tools/upgrade-dryrun/` (not a test or a Markdown file), its files (`testdata/t1-references.yaml`, `testdata/approvals-example.yaml`), or a Makefile line that names the dry run or envtest | Yes |

- `Latest release and this commit` runs the upgrade from the latest release that the commit contains to the commit, with the Alert scenarios of the release (what its users can have). The job summary holds the release notes and the report. The job does not block: an intended change that the API contracts do not explain is a finding until a reviewer reads it.
- `Upgrade dry-run tests` runs only the Alert tests: T4 (every Alert scenario, HEAD against HEAD, through every phase) and the API server test (`TestCluster`), in about 5 minutes. The other tests of the table above take up to 9 minutes each, so they run only locally: run `make upgrade-dryrun-run-tests` before you merge a change of the tool that they cover. A new test that CI must run goes in `UPGRADE_DRYRUN_RUN` of the job.
- `Reusable workflow` calls the reusable workflow (see "Run in CI on a snapshot") with one version against itself, to check its plumbing. It is the one test of the command line that callers use: the tests call the tool in Go and never read its flags.
- A Markdown file changes no job. A `_test.go` file or test data outside the tool changes no job either. A Makefile line that names the dry run or envtest runs every job, because each job calls a dry-run target. When the pull request has more files than the API lists (3000), every job runs.
- The unit tests run in the sanity workflow.
- When the Alert path gains a file, such as a new kind that an Alert refers to or a new helper that the Alert controller imports, add it to `OPERATOR_PATHS`.

### Every Alert scenario

T4 proves that the fake answers every request that an Alert can need, and that each step of the tool runs clean on every shape of Alert. Its snapshot (`--write-alert-scenarios`) holds:

- **The scenarios of the generated e2e test** (`tests/e2e/alert_generated_test.go`): the full spec, the minimal spec, and the coverage steps that send every enum value and oneOf arm. opgen writes this file from the API contract, so a new Alert field reaches T4 with no change here. The offline copies of the generated offline coverage test (`internal/controller/coralogix/v1beta1/alert_coverage_test.go`) join them: they send the values and arms that `e2e.yaml` skips in the live tests, such as a deprecated alert type that released CRs still set.
- **`testdata/t4-alert-extras.yaml`**: fields that the e2e test leaves out because the live test account rejects them, and every reference form: backend id, backend name, and a custom resource in another namespace.
- **`testdata/t5-secrets.yaml`**: webhooks and connectors that read Secrets.
- **Variants.** For each field and enum value that no spec sets, and for each presence item that no spec covers, the tool copies a spec that can carry it and changes the copy. A presence item is an optional field left out, a scalar set to its zero value (`false`, `0`, `""`), or a list with two items, where the CRD allows it. An upgrade can change what the operator does with an absent field or a zero value while every set value stays the same: v2.0.3 lost `enabled: false`.

The tool loads the snapshot into a private API server with the CRD of the version first. It drops each variant that the CRD rejects, and then checks that the specs that are left still cover every field, enum value, and presence item of the CRD. It fails and names each item that no spec covers. The unit test `internal/coverage` runs the same check without the CRD. To fix a gap, add a spec to a testdata file.
