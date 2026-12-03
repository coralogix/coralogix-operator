# AGENTS.md

Project guidance for AI coding agents working in this repository.

## Public Repo

This is the public `coralogix/coralogix-operator` repo. Keep internal ticket IDs, customer names, private URLs, kubeconfigs, API keys, and other secrets out of committed code, comments, docs, samples, and tests.

Use generic, public-safe names in examples and fixtures.

Do not log full API requests or responses. Any resource body can contain a credential. API errors can also contain credentials in response bodies or URLs. Keep raw errors out of logs and resource conditions.
For error diagnostics, use fixed operation and category labels and numeric status codes. Do not copy raw error text or response bodies into logs or conditions. The one exception is opt-in: with `-api-error-details` (chart value `coralogixOperator.apiErrorDetails.enabled`, off by default), `SafeReconcileError` adds the `message` field of the JSON body of an API error, on one line and bounded, and nothing else of the error.

When a custom resource reads a Secret, watch that Secret so a value change triggers reconciliation. Resolve the value on every create and update, and reject two sources for the same field.

The operator never caches a type that every cluster has in large numbers, such as Secret. A cache holds every object of the type in the cluster, with its data, so memory grows with the cluster and not with the custom resources. Watch such a type with metadata only (`WatchesMetadata`): an event needs only the name. Read the value from the API server: the type is in `config.UncachedObjects()`, which the manager client and the test harness both use.

## Architecture

This is a Kubebuilder v4 operator for `coralogix.com` custom resources.

API types live under `api/coralogix/v1alpha1` and `api/coralogix/v1beta1`. Generated DeepCopy code lives in `zz_generated.deepcopy.go`.

`cmd/main.go` wires scheme registration, config, Coralogix SDK clients, controller registration, optional PrometheusRule integration, health checks, and metrics.

Most resource controllers live in `internal/controller/coralogix/v1alpha1`. `Alert` lives in `internal/controller/coralogix/v1beta1`.

Most resource controllers delegate lifecycle flow to `internal/controller/coralogix/coralogix-reconciler/`. The shared reconciler handles create/update/delete routing, finalizers, `RemoteSynced` conditions, metrics, selector mismatch cleanup, and missing remote resources.

`internal/config/` owns flags, environment variables, region/domain URL derivation, selectors, reconcile intervals, and controller-runtime client/scheme globals.

`internal/utils/` holds kind constants, labels/annotations, condition reasons, and small shared helpers. `internal/monitoring/` owns operator/resource metrics.

`Group` has no User CRD. Member emails are resolved with the Users Search OpenAPI, which takes the team from the API key, then written on Team Groups OpenAPI. `spec.customRoles` is a read fallback for Groups created against Helm chart 1.0; prefer `spec.customRole`.

## API and Codegen

Treat Go API types and Kubebuilder markers as the public CRD contract. Preserve backward compatibility unless a breaking change is explicitly requested.

For Coralogix API semantics, use the pinned `coralogix-management-sdk` and, when SDK behavior is ambiguous, the protobuf definitions from the canonical `coralogix/cx-management-apis` repository. This repo does not commit protobuf definitions.

Pay attention to presence semantics: pointers, protobuf `optional`, wrappers, empty slices, and zero values are not interchangeable.

For released enums, keep the CRD value set and conversion aligned. An omitted optional enum can be valid even when an explicit API zero value is not.

Do not hand-edit generated files: `zz_generated.deepcopy.go`, `config/crd/bases/*.yaml`, `docs/api.md`, or `manifests/*.json`. Change source types/markers and run the relevant generation target.

When a handwritten kind becomes generated, remove its old CRD entry from `config/crd/kustomization.yaml`. Keep one entry in the generated block. Build `config/default` with Kustomize to check for duplicate resources.

In opgen, an empty API object is a present value when its pointer is set. Preserve `{}` in Create and Update requests. A released CRD can use a pointer map with `MaxProperties=0`; state that shape with `emptyObject: map`.

An API set can appear as a plain CR list. Use `collection: list` for that released shape. If Kubernetes identifies items by a field, add `listMapKey` for a required string item field. Preserve item order and values in the API request.

When changing a CRD field, update the full path:

- API type, JSON tag, validation/defaulting markers, and status fields.
- Controller model conversion and create/update/delete behavior.
- Samples under `config/samples/`.
- Relevant KUTTL/e2e fixtures.
- Generated DeepCopy, CRDs/RBAC, API docs, and Helm chart CRDs.

When adding a new top-level status field to a kind, decide whether `clearRemoteStatus` in the shared reconciler should remove it during selector-mismatch cleanup, or whether it must survive the reset (like Dashboard's `status.imported`).

## Operator Generator (opgen)

`tools/opgen` generates a kind from the API contract: the `openapi.yaml` of the pinned management SDK. It is its own Go module and uses the shared `iac` module of the SDK repository.

`tools/opgen/kinds.yaml` lists every generated kind. `make codegen` runs `opgen generate` for every listed kind, then `make generate manifests generate-api-docs helm-update-crds`. CI fails when a generated file is stale.

```bash
make codegen                                     # generate every listed kind
make opgen-test                                  # build, vet, and test the generator
cd tools/opgen && go run ./cmd/opgen check \
  --resource Thing --openapi /path/to/candidate/openapi.yaml   # check a candidate contract
```

- `version` in `kinds.yaml` names the API version of a kind (`version: v1beta1`; the default is `v1alpha1`). The types and conversions go to `api/coralogix/<version>`, the controller, its coverage test, and a `generated_registry.go` to `internal/controller/coralogix/<version>`, and the sample to `config/samples/<version>/generated`. Each version has its own `SetupGeneratedControllers`, and `cmd/main.go` must call the one of every version that has a generated kind. The generated e2e test imports the API package of the version of its kind. A handwritten file of the version package, such as the hooks of a kind, goes to that package. The v1beta1 controller package has its own `generated_coverage_helpers_test.go`. The reference helpers (`ResourceIDRef`, `ResolveResourceID`, the named and numeric forms, `NCRef`, and the lookups) are handwritten in each API package, so a version package needs its own copies before a generated kind of that version refers to a custom resource. A `ref` with `version: v1beta1` names a custom resource of that version.
- One issue stops the run, and nothing is written. `check` reports every issue with its code.
- The generator writes only files whose first line is its header (`Code generated by coralogix-operator-codegen. DO NOT EDIT.`, or the older form with a version in it). It never replaces a handwritten file. It removes a generated file of a kind that is no longer listed.
- When the generator adds an output directory, include it in stale-file cleanup. Test that removing the kind or its output configuration removes the generated file and keeps handwritten files.
- Per kind it writes `<kind>_types.go`, `<kind>_convert.go`, `<kind>_controller.go`, the sample `config/samples/v1alpha1/generated/<kind>.yaml`, and the e2e test `tests/e2e/<kind>_generated_test.go`. It also writes `generated_registry.go`, `internal/utils/generated_kinds.go`, and the `# BEGIN generated kinds` blocks of `PROJECT`, `config/crd/kustomization.yaml`, and the Helm `cluster_role.yaml`.
- Do not hand-edit generated files. Change the contract or the generator, and run `make codegen`.
- A contract `number` with format `float` or `double` renders as `resource.Quantity` and converts with `AsApproximateFloat64`. A Quantity is int-or-string in the CRD, so the generator never writes `Minimum` or `Maximum` on it. Check numeric bounds in the API, or with a CEL `quantity()` rule. A number default is written as a quoted decimal string, because Kubernetes rejects a number literal as the default of an int-or-string field. A map of numbers is not supported yet.
- A new kind has no `tools/opgen/kinds/<kind>` files. It follows the contract alone, so a shape that needs an override key stops the run until the generator learns it. These shapes work with no key:
  - A singleton with only Get and Update (`AlwaysExists` in the shared model, such as `ProductAnalyticsSettings`). The CR has no `status.id`, every reconcile calls Update, and Delete makes no API call: the API keeps the last value.
  - A PATCH update mask whose pattern has no dots, with a oneOf field behind it. The mask names the top-level field, and the API replaces the whole value, the arms included. A released kind keeps the issue and states its behavior with `updateMask: omit`.
  - An API set of objects. Kubernetes accepts `listType=set` only for scalar items, so the CR holds a plain list.
  - A string whose pattern the plain sample does not match. The generator builds a matching string from the pattern, within the length limits. A pattern that it cannot build still stops the run with `E2E_VALUE_REQUIRED`.
  - A kind that ends in `Settings` keeps its name as the resource plural.
  - A list that the API owns, whose items only a write by id can rename, such as a list of tags: a GET lists the items, one POST updates them by id, and the API has no Create and no Delete. Use the overwrite shape with a `serverOwned` line for the id (see `serverOwned` below). A new kind may state `api.overwrite`, `api.operations`, and `requestAs` on the list for it, and no other `api` key.
- An idempotency key of Create (AIP-155) needs no key in the kind's files. The shared model finds it: an optional plain string `requestId` (or `request_id`) at the top level of the Create body, that Update and the resource do not have. It is no CR field. The generated `CreateRequest` sets it to a UUIDv5 of the CR UID (`internal/requestid`), so every Create attempt of one CR sends the same key, and a Create whose id the operator lost finds the remote object again. A collection kind gets one key per item: a `RequestId` `*string` of the create item that the replace item does not have, set from the CR UID and the item key. Never change the UUID namespace of `internal/requestid`: every CR would get a new key. The generated live test of such a kind clears `status.id` (of one item, for a collection) and checks that the operator writes back the same id. A `requestValues` line on the key stops the run (`OVERRIDE_INVALID`).
- An API field that Create does not have but Update does (`OPERATOR_UPDATE_ONLY_FIELD`) stops the run. The renderer cannot send a field in only one request, and it must not drop one without a word. Add `skip: true` for the field to keep it out of the CR and the requests, or extend the renderer.
- A handwritten entry of a generated kind in `PROJECT`, `config/crd/kustomization.yaml`, or the Helm `cluster_role.yaml` stops the run (`OPERATOR_DUPLICATE_ENTRY`). Remove the handwritten entry when a kind moves to generated code.
- `tools/opgen/kinds/<kind>/e2e.yaml` holds only the e2e values that the contract cannot state.
- Every accepted enum value, enum list item, and oneOf arm of a generated kind must reach the real API in some test.
  - The generator counts them from the CR type tree. A sweep builds extra specs until each one is sent. Step 0 is the full spec. Each later step has one or more copies of the spec. A field with no open value gets the first business value; it gets an accepted zero value only when it has no other.
  - A fixed value of `values:` counts only for what it sends. It never hides the other values of its field. An `omit` path hides nothing either.
  - A value or arm that no test sends stops the run with `E2E_COVERAGE_MISSING`. The message names each one. The fix is a `when` entry or a skip.
  - `skipValues` and `skipChoices` in `e2e.yaml` mean "not tested". Both need a `reason` that a live probe proved. A skip that names nothing fails with `E2E_SKIP_UNUSED`. A skip is not `rejected`: a skipped value stays in the CRD.

    ```yaml
    skipValues:
      notification_center.EntityType:   # the enum component
        values: [CASES]                 # API values
        reason: a cases preset needs a cases connector
    skipChoices:
      E2MQuery:                         # the component that holds the oneOf
        choices: [spansQuery]           # API properties of the arms
        reason: the team has no span dataset
    ```
  - Values below a skipped arm need no skip.
- A fixture in `e2e.yaml` names a CR that the test creates first, such as the target of a reference. `version` selects the API version of its kind, such as `v1beta1` for `Alert`; the default is `v1alpha1`.
- `env` in `e2e.yaml` lists environment variables that the live tests read, for an account value that the public repository cannot hold, such as a resource that only the test account has. A `substitutions` value, a fixture spec, the upgrade spec, or the upgrade value names one as `@{env.NAME}`; a `values` entry cannot, because it reaches the sample. The live tests expand each one before they decode a spec. They skip when a variable is unset, and fail in CI (`CI` set). The upgrade check requires each variable; it writes the value into a string, and turns a value that is exactly one variable into a number where an integer field holds it, as the CRD requires. Set the variables in every workflow that runs `make e2e-tests`. A listed variable that nothing names fails with `E2E_VALUE_UNUSED`.
- `@{uuid}` in a `substitutions` value is a new UUID for each CR that a live or coverage test builds. Use it for an id that the API keeps unique in the account, such as a custom id: keep a fixed, readable UUID in `values` for the sample, and map it to `@{uuid}`. A run that stops halfway then leaves no object that fails the next run with 409. A value, a fixture spec, or the upgrade spec cannot name it (`E2E_INVALID`).
- `when` in `e2e.yaml` gives the extra data that a value or an arm needs. Paths are CR paths with no index. Values are CR spellings.
  - `match` holds one or more paths. All of them must hold. A list value matches any value in the list. For a oneOf, write the field that holds it and the CR name of the arm.
  - `set` holds the values that the entry sets. A `set` path outside a list item of the `match` is not allowed. A `set` path that repeats a `match` path fails with `E2E_WHEN_CONFLICT`.
  - A path in a `match` is coupled. Each accepted value or arm of a coupled field needs a `when` entry or a skip, or the run stops with `E2E_WHEN_MISSING`. An entry that names nothing fails with `E2E_WHEN_UNUSED`.
  - The sweep never picks a coupled value alone. It picks whole entries. Entries that set one path to different values go into different copies. An entry in a list gets its own item.
  - Take `when` data from live probes, not from the proto.

    ```yaml
    when:
      - match: {connectorType: genericHttps, entityType: alerts}
        set:
          parentId: preset_system_generic_https_alerts_empty
          configOverrides.payloadType: generic_https_default
      - match: {aggs.aggType: [min, max]}     # a list item: set only paths below aggs
        set: {aggs.aggMetadata: {}}
    ```
- `gone: {status, message}` in `e2e.yaml` states that the API answers a Get of a deleted resource with a client error other than 404, such as a 400 whose message holds `not found`. The live tests then read that answer as a missing resource, besides a 404. The status must be 400 to 499 without 404, and the message text is needed, so that a rejected request is never read as a missing resource.
- `distinct` in `e2e.yaml` lists enum fields below the items of a list. The generated specs give each item of that list another value of the field, in contract order. Use it when the API rejects two items with the same value, such as the priority of the rules of an alert. Paths are CR paths with no index.
  - A sweep takes an open value first, and an item that finds no unused value is dropped, so the list never holds more items than the field has usable values. More items go into more copies. A skipped value is not used. The zero value is used only when the field has no other value.
  - A list that is below its contract minimum is padded with items that take the next unused value.
  - A path that names no field, a field that is not below a list, or the list itself fails with `E2E_DISTINCT_UNUSED`. A field that is not a scalar enum, a field with a collection between it and its list, and a path that `values`, `omit`, or a `when` entry also names, or that a `values` or `when` set fixes through an object or list above it, fail with `E2E_DISTINCT_INVALID`, as does a path listed twice. A list with a contract minimum above the number of usable values fails with `E2E_DISTINCT_TOO_FEW_VALUES`.

    ```yaml
    distinct:
      - alertType.logsThreshold.rules.override.priority   # each rule takes another priority
    ```
- `sameGroup` in `e2e.yaml` maps an enum field below the items of a list to groups of its accepted CR values. The items of one list in a generated spec take values of one group only, and the values of another group go into another copy. Use it when the API rejects a list that mixes groups, such as time windows from different intervals, or conditions of both directions. Paths are CR paths with no index, and values are CR spellings.
  - A sweep gives a list the group with the most values that no test sends yet, and the first group on a tie, so every accepted value is still sent, in more copies. A field that no sweep sets in an item still takes its value inside the group of the copy. A single item without a sweep keeps the default of the field.
  - Groups of different fields of one list are independent, and the key works with `distinct` on the same list: a copy keeps its distinct values and never holds more items than the `distinct` field has usable values.
  - A group member `arm:<name>` names another oneOf arm next to the field, by its CR name. Only a copy of that group sends the arm, and an arm is in at most one group. Use it for an arm that holds a value of the same kind, such as a dynamic duration next to a specific one.
  - Every accepted value of the field must be in a group, except the zero value and a value in `skipValues`. A value in no group fails with `E2E_SAMEGROUP_MISSING`; it does not form a group of its own, because a forgotten value would hide a mixed group.
  - A path that names no field, is not below a list, or is the list itself fails with `E2E_SAMEGROUP_UNUSED`. A field that is not a scalar enum, a value that is not accepted or is in two groups, an empty group, an `arm:` that is the field itself, is not a oneOf arm of the same object, or is in two groups, and a path that `values`, `omit`, or a `when` entry also names or fixes through an object above it, fail with `E2E_SAMEGROUP_INVALID`.

    ```yaml
    sameGroup:
      alertType.metricThreshold.rules.condition.ofTheLast.specificValue:
        - [1m, 5m, 10m, arm:dynamicDuration]   # the intervals that the API keeps apart
        - [1h, 2h, 4h]
    ```
- Each generated kind gets two kinds of coverage test.
  - An offline test, `internal/controller/coralogix/v1alpha1/<kind>_coverage_test.go`. It runs in `make unit-tests` with no key. It sends each spec through CRD admission in envtest, then builds the Create request and checks that each counted value and arm is in it.
    - `make unit-tests` uses envtest 1.30.3, but the live CI cluster is older (Kind with Kubernetes 1.25). An empty-object oneOf arm passes on 1.30.3 and fails on 1.25. To check an older version, run the test with `KUBEBUILDER_ASSETS` set to the 1.28.3 assets of `bin/k8s`, which fail the same way.
  - A live test, the `<Kind> (coverage)` Describe of `tests/e2e/<kind>_generated_test.go`. It has the label `coverage` and one label `coverage-<kind>-<step>` for each step. `make e2e-tests` skips it (`!coverage`).
- `tests/e2e/coverage-shards.yaml` is generated. It packs the steps into shards of about 4 minutes. All steps of a `serial` kind stay in one shard. The last shard, `coverage-rest`, runs every coverage spec that no label names.
  - `.github/workflows/coverage-tests.yaml` reads this file. It builds the image once and runs each shard in its own Kind cluster. A new step needs no workflow edit.
  - `scripts/check-coverage-shards.sh` checks that each coverage spec runs in exactly one shard. CI runs it in the `opgen` job.
  - The estimate of 1 minute per step is a guess. Calibrate it with the Ginkgo JSON report of a live run.
- The generated e2e cleanup is a backstop. After the test, it waits until the operator deletes each object it created. If an object is still there, it deletes it through the API. A missing object is success.
- Choose generated sample values that pass admission on the oldest Kubernetes version in CI. A selected oneOf arm with an empty object can fail CEL validation on older versions.
- Use values from a working API fixture for strings that name server-side resources, such as output schemas. The API contract can validate their syntax but cannot prove they exist.
- The live API can require a field that the contract marks optional, or a nonempty list that the contract permits empty. Add these values under `minimal` in the kind's `e2e.yaml`. For an optional field inside a required group, `minimal` names the group with an object of its optional fields, such as `window: {timeFrame: 7d}`. Verify the minimal resource against the live API.
- For a released kind, `e2e.yaml` may also fix the spec accepted by an old chart. Opgen generates its upgrade check. Keep that old spec fixed when the current API gains fields. The current generated e2e test gets the new fields.
- The upgrade check of a kind that the team holds once (a singleton, or an `api.overwrite` list) writes the same remote object as the e2e tests of the kind. In `.github/workflows/upgrade-test.yaml`, run its `after` check and its `cleanup` before `make e2e-tests`, so its CR never exists while those tests run.
- The generated e2e update changes a mutable scalar outside a oneOf. It tries top-level fields first, then fields inside root `groups`. An `e2e.yaml` `update.field` inside a root group uses a dotted CR JSON path, such as `routing.timeout`. `update: {skip: <reason>}` leaves out the update step when the API accepts no other value of any field that the step can change; the reason goes into the generated test. An `upgrade.field` with a dot patches a path below a field of `upgrade.spec`, such as `parameters.IntegrationName`. An `upgrade.field` with slashes is a path into a list, such as `groups/0/rules/0/expr`; the check patches it with a JSON patch, and the path starts with a field of `upgrade.spec`. The value is a string, so the path must end at a string field.
- A field with a line in `behavior-overrides.yaml` keeps its released behavior. A field without a line follows the contract. `TestReleasedKindTakesANewFieldWithoutOverrides` adds a field to the pinned contract of a released kind and checks that it reaches the type, the conversions, the sample, and the e2e test with no new line. A key lands with the first kind that needs it, together with a golden fixture.
- When one API component appears at several CR paths, keep validation for each path separate. A field override at one path must not change admission at another path. Paths with the same `validators` lines inside the component share one Go struct; other paths get a struct of their own.
- `tools/opgen/kinds/<kind>/behavior-overrides.yaml` has `resource`, `mode` (`existing` for a kind that users already have, `new` otherwise), and these keys:
  - `validators.inferred`: `true` keeps contract limits and defaults. Use it for released kinds so new API fields get their rules without new override lines. `validators.fields.<spec path>.inferred: false` keeps an old field without those rules. Paths use CR property names after `name` and `groups` overrides, including nested fields. `remove` and `add` replace exact Kubebuilder validation or default markers. Use `#type` after an object path to change markers on its Go type, such as `spec.target#type`; the path without the suffix changes markers on the field. A required field stays required. Mode `existing` requires `validators.inferred`; mode `new` follows the contract by default.
  - `api.updateIDInBody`: Update has no id in its path, so the generated Update copies the status id into the body. With `requestWrapper`, opgen reads the contract to find whether the id is inside or beside the wrapper, and tells the shared model when the wrapper has no id.
  - The shared `iac` API keys `operations`, `methods`, `customMethods`, `serverSetID`, `idProperty`, `clientSetID`, `delete.operation`, `updateMaskInBody`, `requestWrapper`, and `createResponseOnlyIDProperty` are supported. `api.methods` accepts a PUT Create or a POST Update of an existing kind when the contract declares it. A POST Update has no mask; set `updateMask: omit`. A wrapped Create response must contain the resource. With `createResponseOnlyIDProperty`, Create reads a string or integer id from the response property and writes it as a string to status. The id can sit inside a one-property object, such as `{"teamId": {"id": 7}}`: list the object in `unwrap`, and Create reads the integer from inside it. Update, Get, and Delete take the plain integer in their path. This wrapped id works only with `createResponseOnlyIDProperty`, because the operator never reads the resource from Get, and the kind gets no manifest.
  - `api.getByIDs` (shared `iac` key) names the Get query parameter that takes a list of string ids, for an API whose Get has no id in its path and answers a list of the resource, such as the team scopes API (`GET ?ids=<id>`). The operator never calls Get; the generated e2e test does. It sends the status id as the one item of the list, and reads a 404 as gone. The update step checks that the list holds exactly one resource with that id. The API must answer 404 when no id matches: a 200 with an empty list would read as present. Mode `existing` only.
  - `api.getAtOwnPath` (opgen key) states that Get has a path of its own, such as `GET /things/id/{id}`, while Update and Delete are on the Create path plus the id, such as `/things/{id}`. opgen gives the shared module a contract where the Get operation sits on the path of Update, because the generated code calls each operation by its SDK name and never by its path. It needs `api.operations`, and it cannot go with `updateIDInBody`, `getByIDs`, `getFromList`, `overwrite`, or `delete: none`. Mode `existing` only.
  - `api.idInQuery: <name>` (opgen key) states that Get and Delete take the id in the optional query parameter `<name>` of the Create path, such as `GET /things?id=<id>`, while Update takes it in the body. The API then derives the id from the API key when the query has none, as the IP access API does for the team. opgen gives the shared module a contract where Get and Delete sit on the path `/things/{id}` with the parameter as a required path parameter, and the SDK check expects the method to take only the context and the builder to have the setter of the parameter. The generated code sets the id with that setter: `Delete(ctx).Id(id)`. It needs `api.operations`, `updateIDInBody`, and `customMethods`, and it cannot go with `getAtOwnPath`, `getByIDs`, `getFromList`, `overwrite`, or `delete: none`. Mode `existing` only.
  - `responseMap: true` on a field of the resource states that the Create and Update bodies send the field as a list while the response holds the same items as a map from an id that the server makes. opgen gives the shared module a response with a list of the same items, and the SDK check expects the map type. The operator never reads the field from a response, and the generated e2e test finds an item by a key (`update.key`). The line can also set `required`, `optional`, `name`, `description`, `collection`, `listMapKey`, `sendNullAsEmpty`, `omitEmptyInRequest`, `requestAs`, `updateAs`, and `immutable`. Mode `existing` only; the field must be a top-level field of the resource.
  - `api.getFromList` (shared `iac` key) states that no operation reads one resource by its id: Get is the List of every resource of the team, such as the AI custom evaluations API. It needs `api.idProperty`; `serverSetID: true` states a server id that the contract does not mark required. The operator never calls Get; the generated e2e test reads the List and selects the item whose id is the status id, and reads a missing item as a 404. Mode `existing` only.
  - `api.getFromList` may also carry `filters` and `query` (shared `iac` keys). The generated e2e test follows the pages of a paged List (a page size parameter, a page token parameter, and a next page token in the response), sends each fixed `query` value, and narrows the read by one `filters` entry of a string field, with the value of the CR that the test made. The filter is a hint: the id match stays authoritative. When the item is not in the filtered List (an update changed the filtered field), the read repeats without the filter before the item counts as missing. The paging stops at a missing, empty, or repeated token. A List that the e2e test cannot page stops the run (`RENDERER_SHAPE_UNSUPPORTED`).
  - `api.batchWrite`, `api.createValues`, `api.updateIDOutsideWrapper`, `api.delete.ids`, and `api.delete.values` (shared `iac` keys) describe an API that reads and writes in batches, such as the users API. The Create and Update bodies are arrays of one request item, and the generated controller sends an array of one. `batchWrite.createResult` makes Create read one result per item: it takes the result whose `matchUsername` property echoes the same field of the request item (compared without letter case; with one result and no match, that result), accepts only the `created` statuses, and takes the id from the result resource. A refusing status never copies the result `message` into an error. `api.adoptStatuses` (opgen key) lists result statuses that mean the resource exists already, such as `ALREADY_EXISTS`: Create takes the id of the result resource instead of failing, so a retry after a lost `status.id` write and a re-applied CR whose remote resource was only deactivated both sync, and the next Update writes the spec over the existing resource. Use it only for a kind that may take over such a resource. `api.updateResultItems` (opgen key) names the property of the batch Update response that lists the updated resources: Update fails when the list lacks the id of the CR, so a CR never reads as synced when the API did not update it. The items have the type of the resource, and the id is a string. `createValues` sets enum or string properties beside `requestWrapper` that Create always sends. `delete.ids` removes the resource through a body that holds the id in a string array and sends `delete.values` beside it, and a 404 is success. Each key needs mode `existing`. A kind that is new still uses it, because the shared model reads these keys only for an existing resource.
  - `api.updateMask.nested` lists required object fields of a PATCH resource whose API rejects the bare object path in the update mask, such as `family`. The mask names each field of the object that Update sends (`family.active`), and of each oneOf in the object only the arm that the CR sets (`family.raw`); a mask with an arm that the body lacks is rejected too. A mask with arms is the method `UpdateMask()` of the CR, not a const. Each oneOf of the object must require one arm (use `requireOne`), and the object must be required: a CR that left either out would add no path, and the API would keep the stored value. A field of the object with `requestValueBy`, or an object of it with `inline: true`, stops the run: Update sends it, and the mask would not name it. Mode `existing` only, like the other `api` keys.
  - `api.requestValues` sets string fields beside `requestWrapper`. Each Create or Update field takes `source: spec.<field>`, `source: uuid` with a prefix in `value`, or `source: literal` with its value. `source: field` makes an optional string sibling a spec field of its own name, with the description of the contract and no contract limits; it must be in both create and update, and it is sent when set. `source: omit` never sends an optional sibling. The renderer rejects an unmapped sibling field, so a new sibling in the contract stops the run.
  - `content: {decode: <import path>.<Func>}` makes the CR hold the resource as JSON text, as the released Dashboard does. Opgen models only `api.idProperty` and the resource properties with a field line, which must be read-only; the CRD has no schema for the rest, so a new resource field needs no generator change. The spec gets `json`, `gzipJson`, and `configMapRef` (in that order of precedence) and the released rule that rejects `json` with `configMapRef`. Create and Update call the generated `Spec.DecodeContent(ctx, namespace)`, which reads the text and decodes it into the SDK type with `Func(data []byte, target any) error`; a hook can call it too. The controller gets ConfigMap read RBAC. It needs a `requestWrapper` that holds the resource. Mode `existing` only. The e2e update step of a content kind needs `update: {field: json, value: <JSON text>, check: <resource property>}`: it sets new content and compares that property of the content and of the Get response.
  - `spec: {<name>: {type: <Go type>}}` adds an optional pointer spec field of a handwritten type of the API package, for a hook to read. Write the type, with its own markers, in a handwritten file of `api/coralogix/v1alpha1`. Generated conversions do not use it. Mode `existing` only, and the kind needs a hook. `value: true` makes the field the type itself with `omitempty`, for a released field of a map type or of a type that marshals its own empty value, such as `runtime.RawExtension`; controller-gen cannot deep-copy a pointer to a named map. The type can also be a list, `[]string` or `[]<Name>`, for a released field that is a plain slice; a list needs `value: true`. `description` is the doc of the field, and so its description in the CRD: a handwritten field has no contract to take it from.
  - `setByHook: true` on a field of the resource, or of a nested component, leaves the field out of the CR and the generated requests: the `beforeCreate` and `beforeUpdate` hooks, which the kind must declare, set it in the body, usually from a `spec` field. Create and Update always build the objects of its `requestAs` path, so the hook sets the field in a present object; such an object is sent, empty if the hook sets nothing. A field of a nested component is a field of each item of a list, such as the order of a rule: the hook walks the spec and the body together, because the generated conversion keeps the order and the length of every list. Use it when the released CR holds the field in a shape that no key can convert, such as a free-form object for a keyed list. The line can set only `requestAs`. Mode `existing` only. The generator renders nothing for such a field, so it reads none of its contract limits: a required string that the API accepts empty (`REQUIRED_VALUE_CAN_BE_EMPTY`) is not reported below it, and an enum below it may use any value prefix, with no `enums` line. An enum component that another field of the CR also uses has the same relief for both fields.
  - An `api` key may state its default (`false`) in either mode. Mode `new` follows the contract, so it sets no key to another value, except `api.overwrite` with `api.operations` for an overwrite resource, because the contract cannot say that one write replaces the list. A new overwrite resource may also give its list a `requestAs` name of one segment. An `api` section without a key stops the run.
  - `ref` on a field line turns a string or integer API id into a CR reference. It also handles lists. `kind` names the target CR; `version` selects its API version. `form: resourceRefOnly` keeps a CR-only reference. `form: split` adds the CR field named by `resourceField` beside the backend id field. `backendIdType` keeps a released numeric backend id type. `form: named` accepts a backend name and calls the exported function in `lookup` through a second SDK client. `form: namedBackendOnly` has no CR arm; a released kind can keep its handwritten type with `type` and `idField`. Name lookups use a request-local cache. For a released kind, `name` keeps the CR property name. `ref.type: NCRef` keeps the released one-rule validation for a plain string reference.
  - `ref.statusField` (with `form: named` and an integer id) sends another status field of the referenced custom resource instead of `status.id`, such as `externalId` for the numeric id of an outbound webhook. The generated code calls `ResolveNamedNumericResourceIDField`.
  - The API server enforces `format: int32` on an integer field, and loosening admission is a breaking change. When a released `int32` field becomes a wider generated type, keep the released format with `add: ['+kubebuilder:validation:Format=int32']`.
  - Numeric API resource IDs remain strings in `status.id`. Generated Update, Delete, and e2e code parses them with the API bit width. Generated Create code formats the returned number. A contract `date-time` field uses `metav1.Time` and sends its `time.Time` value to the SDK.
- When a list is unwrapped from an API object, the generated conversion must use the SDK field's pointer shape for that object.
  - `opgen check-schema --base <commit>` compares rules on released CRD fields with the base commit. New optional fields need no approval. A changed old rule needs its exact before and after hashes and a reason in `tools/opgen/approved-schema-changes.yaml`.
  - `readOnly: true` on a field line states that the server owns it when the contract does not. This lets `serverSetID` and `updateIDInBody` use the status id together. A new kind cannot set it.
  - `skip: true` omits an API field from the CR and requests. The field can belong to the resource or to a nested component. It cannot share a line with another field key. The shared model rejects a skipped top-level field that a request requires. For a nested field, opgen rejects a field that a request requires (`OVERRIDE_INVALID`) and a field that no request sends (`OVERRIDE_UNUSED`). A nested line names the component of the resource model, and it applies to every CR path of that component. Skipping a oneOf arm removes the arm. The shared model accepts it only for an empty object arm of a group that allows no arm, such as a `none` marker. A top-level field that Create or Update has and Get does not (a request-only field, such as `teamId`) takes a `skip` line too, without any other key. A request that requires it still stops the run (`SKIP_REQUIRED_FIELD`), because the CR has no value to send.
  - `unwrap` names one-property API components that the released CR shows as their inner value. A field line can set `unwrap: true` for one place or `unwrap: false` to keep a listed wrapper there. Create and Update restore the API wrapper.
  - `groups` at the root or under `types.<Component>` places API fields under a required CR object. A oneOf group moves with all its arms; ordinary fields may share that object. It needs a full-replace Update; PATCH grouping needs nested mask support.
  - `requestValueBy` on a field line hides a string or enum API field from the CR. Create and Update set its value from the selected optional object arm. The map names each arm and its API value. An enum zero value cannot represent a selected arm.
  - `requireOne: true` keeps an exactly-one CEL rule when the API oneOf permits zero arms. Set it on one arm, on a field that holds a oneOf, or on a `groups` entry that holds every arm.
  - `groups.<name>.optional: true` lets a CR leave a group out. The Go field is a pointer with `omitempty`, so a Go client does not write an empty object, and a request skips the fields of a missing group. The group can hold only optional API fields. It loosens the released CRD, which requires the group: use it when a new API field replaces the fields of the group, together with `exactlyOneOf`. `requireOne` on the group then means that a set group has exactly one arm. The generated Go field changes from a value to a pointer, so Go code that builds the type needs `&`.
  - `exactlyOneOf: [[a, b]]` (at the root, or under `types.<Component>`) states that a CR sets exactly one of the listed fields, when the contract says so only in text, such as "a request must set either `sliDefinition` or one of the deprecated fields". A name is an API property or a group name, and each field must be optional. It writes the CEL rule and gives the sample, the e2e sweep, and the coverage count a oneOf group, so each side is tested and no spec sets both. A group of the CR has no key in a request, so the coverage check looks for the fields below it.
  - An exclusive numeric bound (`exclusiveMinimum`, `exclusiveMaximum`) is rewritten to the inclusive bound that holds the same values, before the shared module reads the contract. It needs a step: `multipleOf`, or an integer. The bound is converted to the type of the validator first, and the contract stays as it is when the inclusive form would admit the edge value. A number with no step keeps its bound and stops with `NUMERIC_EXCLUSIVE_BOUND_UNSUPPORTED`.
  - `required: true` keeps a released CR field required and states its released presence behavior, even when the API also requires it. `optional: true` keeps a field optional when a request requires it, also a field of a nested component. On a scalar that the SDK holds as a value, the CR field is a pointer, and Create and Update set the value only when the CR has one. The SDK keeps the value in the response too. `name` keeps the released CR property name. Conversions still use the API property. These keys apply only to an existing kind.
  - `releasedLimits: true` on a field line states that the Create, Update, and response schemas of the field carry different limits, and that the CR holds none of them (the API enforces its own). Without it the shared model stops the run (`FIELD_TYPE_INCONSISTENT`). State the limits that the CR needs with `validators.fields` lines. Mode `existing` only.
  - `createAs` names Create-body fields that hold the parts of an object that Update and Get nest, such as `permutations: {createAs: {limit: permutationsLimit}}`. It applies to a field of the resource in an existing kind with a full-replace Update. The CR keeps the flat Create field. Create sends it as it is. Update builds the object when a flat field is set, and leaves the object out otherwise, so the API keeps its stored value or default. A folded property can be required inside the object and optional on Create: opgen then marks it computed and keepState for the shared module, so the SDK type stays the one of the contract. A property of the object that no `createAs` line names is computed: Create cannot send it, so the CR has no field for it and no request sends it. A fold supports scalars, enums, and lists of them, and one property per object: with two flat fields, a CR could set one and Update would send the other at its zero value. The generated e2e update step can change a folded field: it reads the nested value from the API response.
  - `requestAs` names the path of the property that holds a field in the Create and Update bodies, when the requests use another name than Get, such as `definitionKey: {requestAs: integrationKey}`. A dot goes into an object: `parameters: {requestAs: integrationParameters.parameters}`. The CR keeps the Get name. Fields that share an outer object share one request object, and the object is left out when the CR sets none of its optional fields. A path that only one request has is sent only in that request. With `requestWrapper`, the path starts inside the wrapper, and the wrapper can hold a request component that is not the resource. The model records the objects of a path with dots with or without a `requestWrapper`. It applies to a field of the resource in an existing kind with a full-replace Update, and the line cannot set `skip`, `readOnly`, `ref`, `unwrap`, `requestValueBy`, or `createAs`. A PATCH resource stops the run, because the update mask path of a renamed field is not defined.
  - `updateAs` names a field in the Update body when Create and Get use another name. It applies to a field of an existing resource. Update must be a full replace or omit its mask. The CR keeps the Get name. A dot names a field inside an Update object; the shared model checks that the path exists.
  - `api.requestWrapper` may name a property that only the Update body has, as the actions API does: Create takes the fields of the resource flat, and Update takes them in the wrapper with the id inside (`updateIDInBody`). opgen reads this from the contract: when the Create body has no such property, Create is the conversion of the spec, and the check of the fields beside the wrapper covers Update only.
  - A field that only Update and Get have needs no `updateDefault` line when the Update body declares the default itself. The CR field takes that default, Create leaves it out, and Update sends it. The line is then `OVERRIDE_UNUSED`.
  - `updateDefault` on a field of the resource that only Update and Get have (Create cannot send it) gives the value that Create stores, as the shared module reads it, such as `active: {updateAs: isActive, updateDefault: 'true'}`. The CR field takes its markers from Update and has the value as its default. Create leaves the field out, and Update sends it; there is no extra Update after Create, so the next reconcile applies another value. Without the line, such a field stops the run (`OPERATOR_UPDATE_ONLY_FIELD`). Existing kinds only.
  - `itemName` on a list of objects that the response holds, while the requests send one string property of each item, shows the list as those strings (`presets: {itemName: name}` for a preset `{name, permissions}`). The operator never reads the list from a response, so only the CR type changes. Mode `existing` only.
  - An `unwrap` entry for a wrapper that only Update holds (Create and Get hold the list, Update holds it in a one-property object) wraps the list in Update only. With `sendNullAsEmpty`, Update sends the wrapper with an empty list when the CR has none, which clears the stored list.
  - `description` on a field line replaces the contract description of the CR field, when the contract text does not fit the released CR, such as a deprecation that points at a field the CR does not have. The line can set other keys, but not `skip`. Existing kinds only.
  - `types.<Component>.ignored.<name>` keeps a released CR field that the API does not have, such as a deprecated field that was never sent. It takes `type` (`string`, `[]string`, or `bool`), `doc`, which says why the field has no effect, and, for a bool, `default` (`'true'` or `'false'`), the Kubernetes default of the released field. A hook can read the field, such as the flag that picks the block or the allow type of a rule. The CR keeps the field, so stored objects and manifests that set it stay valid. Create and Update never send it, and the generated sample leaves it out. `<Component>` can be the resource. Existing kinds only.
  - `types.<Component>.unsupportedArms` lists oneOf arms that the released CR never had, each as `{arm, reason}`. Opgen removes each arm from the contract of the kind, so the CR, the requests, the sample, and the e2e coverage never see it; the SDK field stays unset. Use it for an arm that another kind manages, or that the released CR did not offer. Each arm must be a oneOf arm of the component, at least one arm must stay, and no field line or group may name it. Existing kinds only. For the resource component, opgen also removes the arm from a Create or Update body that the contract writes inline, so the three oneOf groups agree.
  - `immutable: true` on a top-level field line keeps a released CR field that cannot change after Create, when the PATCH Update of the API still accepts it. The CRD gets the `self == oldSelf` rule (`spec.<field> is immutable`), and Update leaves the field out, as for a field that only Create has. It needs a PATCH Update: a full replace would clear the field. A field that Update does not have is immutable already, so the line is unused. Existing kinds only.
  - `updateMask: omit` sends no update mask in a PATCH body (`api.updateMaskInBody`), as a released kind that never sent one. It states that the server then updates each field in the body and replaces its whole value, a nested oneOf included, so a config of another arm replaces the stored one. It settles `UPDATE_MASK_NESTED_ONEOF_UNSUPPORTED` for a mask that names only top-level paths. Removing an optional field from the CR then keeps the stored value. Verify both facts with a live probe. It cannot be set with `api.updateMask`, which changes the paths of a mask that is sent. Existing kinds only.
  - `requiredMayBeEmpty: [{path, reason}]` (root key) names required strings that the released CR accepts empty, although the contract sets no minimum length: the shared check stops the run with `REQUIRED_VALUE_CAN_BE_EMPTY`. `path` ends the contract location of the field with the property of its object and its own property, such as `parseParameters.destinationField`. The CR keeps the field required and sends the value as it is; state the released limits with the `validators` lines of the path. An entry that names no such field fails with `OVERRIDE_UNUSED`. Mode `existing` only.
  - `sendNullAsEmpty` sends `""` or `[]` in Create and Update when the CR omits an optional string or list. Use it when the API keeps the stored value of an omitted field on a full replace, or needs `[]` instead of `null`. It is not valid on a required field, a number, a bool, an object, a map, or a reference. Existing kinds only. On a top-level field it also states what the server stores for an omitted value, so the contract need not declare a default for a field that Get requires and Create leaves optional (`FIELD_SERVER_DEFAULT_UNDECLARED`).
  - `api.overwrite` (shared `iac` key) describes a resource that is the whole list of the API, such as the TCO policies: one write replaces every item, and `api.operations` names it as `create`, `update`, and `delete`. The status has no id, and `HasIDInStatus` is always true, so every reconcile takes the Update path: it writes the spec and adds the finalizer. Delete writes every list empty. The operator never reads Get, so `getQuery` only feeds the shared model. The generated e2e test runs `Serial` and finds its item by name in the list that Get returns; the upgrade check has no id and patches the list with a JSON patch (`upgrade.field: policies/0/description`). `e2e.yaml` `minimal` may give the whole list, because a bare item usually fails the API. `e2e.yaml` `omit` can name a field of a list item without an index, such as `policies.dpxlExpression`, to leave out fields that the API rejects together. Hooks and extra status fields are not supported on an overwrite resource yet.
  - `serverOwned: true` on a field of an item of the list that an overwrite resource writes marks a field that the server owns and the write requires, such as the id of a retention tag (`types.archive.v1.Retention.fields.id: {serverOwned: true}`). It works in both modes, and the line sets no other key. The CR has no field for it. The write of such a resource can only update items, never add, remove, or reorder one, so the generated code differs from a plain overwrite resource:
    - Update reads the list with Get and sends each item with the owned field of the item at the same position. The CR list is a prefix of the API list, matched by position: an item that the spec leaves out keeps its last value, and a spec with more items than the API has fails with a count (never the body). Get is an extra call on every reconcile, because the ids are not known in advance.
    - Delete makes no call, and the items keep their last values. The CRD description says so.
    - The generated e2e test (`e2e_fixedlist_test.go.tmpl`) reads the items before it starts and writes them back when it ends, because it cannot remove them. It renames every item after the first, checks each write against Get by position, and checks that a deleted CR leaves the items. It has no fixtures and no coverage steps yet; the generator stops with `RENDERER_SHAPE_UNSUPPORTED` when a spec needs them. The API rejects a name that another item already has, so `e2e.yaml` `values` and `minimal` give the whole list.
    - The field has one name in an item of the write and in an item of Get, and a write of one list holds it. The model of the shared module reads such a resource in mode `new` because opgen drops the two issues that the single write of every overwrite resource has (`REQUEST_SCHEMA_REUSED` on Update, `RESPONSE_WRAPPER_UNSUPPORTED` on the write), and only when `api.overwrite.writeReturnsResource` states that the response has the fields of the resource.
  - `api.operations` with `delete: none` describes a singleton that one POST sets and the API cannot remove, such as the archive target: a GET with no path parameters reads it, and `create` and `update` name the POST on the same path. Opgen adds a PUT and a DELETE to the contract it gives the shared module, so the module sees every lifecycle step. Create and Update call the POST. The status id is `singletonID: {fixed: <id>}`, which Create writes; a released kind keeps the id that its objects hold. The generated Delete makes no call; a `delete` hook replaces it. The e2e test runs `Serial`, one CR at a time, and checks that the CR goes away. Mode `existing` only, and it cannot go with the other `api` keys or with `content`. A PUT, PATCH, or DELETE on the path stops the run (`UPSERT_SHAPE_UNSUPPORTED`).
  - `singletonID: {none: true}` keeps the released status of a singleton without `status.id`. It needs an existing kind with separate Create, Get, Update, and Delete operations. `HasIDInStatus` is always true, so each reconcile uses Update. Delete calls the API unless a `delete` hook replaces it. The generated e2e test runs alone, one CR at a time.
  - `singletonID: {fixed: <id>}` describes a singleton that has a Create, an Update, and a Delete call of its own, such as a metrics archive: Get, Create, and Update are on one path with no id, and the status id is the fixed text. The Delete is a DELETE on that path, or, with `api.deleteAtGetPath: true`, a body-less POST on a path of its own. `api.operations` names the four calls. Create writes the fixed id, a reconcile with the id takes the Update path, and the generated Delete calls the Delete operation (404 is success, and a CR without a status id still calls it). The e2e cleanup of a failed test calls the same operation when the operator does not remove the CR (404 is success). It needs an existing kind, and it cannot go with `getAtOwnPath`, `updateIDInBody`, `getByIDs`, `getFromList`, `overwrite`, the `api.delete` section, or `delete: none`.
  - `api.deleteAtGetPath` (opgen key) states that Delete is a call with no id and no body on a path of its own, such as `POST /things/disable`, while Get, Create, and Update share one path with no id. The shared module needs a DELETE, so opgen gives it a contract where the path of Get has a DELETE that is a copy of that call (`operationId` ending in `_DeleteAtGetPath`). The generated code calls the real operation by its SDK name, never by its path. The call must be a POST with no path parameter and no request body, on a path other than the path of Get, which must have no DELETE of its own.
  - `e2e.yaml` `update.field` may name a scalar inside a list-map item, such as `rules.enabled`. The list needs one `listMapKey`. The update cannot change that key. The generated test updates the first item and finds the response item by its key; it does not rely on API list order. Match the key on the CR item sent to the API, because a substitution can change the sample key at runtime.
  - `e2e.yaml` `update.key` names the item field that finds the updated item in the response, for a list that has no `listMapKey`, such as a list that the response holds as a map from a server id (`responseMap`). The field must differ from `update.field`. An optional key is dereferenced.
  - `e2e.yaml` `deleteClears: [<field>]` states that a Delete clears these fields of the resource while the API keeps the resource, such as the IP access settings of a team: Get still answers 200 with the fields empty. The generated test then reads a Get answer with all of them empty as a missing resource, and clears the settings of the team before it starts, with a Delete that has no id. It needs `api.idInQuery`, and each field must be a list or a map in the response.
  - `e2e.yaml` `removedWhen: {field, value}` states that a remove keeps the resource in the List with a field set to a value, such as a user that was deactivated. The generated read of the List then answers 404 for such an item, but only in the checks that wait for a delete; every other read returns it, so a spec that is accepted with the removed value still counts as created. A plain List needs no query, filter, or paging for it. It needs `api.getFromList`; the field is a field of the List item by API name, and the value is an API enum value. Use it when the server side `getFromList.query` cannot select the live items.
  - `inline: true` on a field of the resource folds a required object that the response nests into the resource, such as `{archiveSpec: {isActive}}` for a request `{isActive}`. When the contract marks the object optional and the API always returns it, add `required: true` to the line, after a live probe. The object can be a `$ref` with a description of its own (a one-item `allOf`). The CR and the requests have its fields flat. Generated code that reads a response goes through the object. A Create or Update body that holds the object too needs a `requestAs` line `<object>.<field>` on the resource for each field of its request object, such as `presets: {requestAs: keyPermissions.presets}`: the request rebuilds the object. A field of the object without such a line stops the run (`INLINE_UNSUPPORTED`). When the object has a oneOf (the alert properties), `inline: true` moves the oneOf to the resource, and flattens the same object in the Create and Update bodies, so the shared model reads the same root oneOf group in all three. The renderer nests the fields again at the object, so no `requestAs` line is needed: a new field of the object reaches the CR and the requests with no new line. A line `requestAs: <object>.<field>` still wins. The resource and the requests must have no oneOf of their own. An object without a oneOf keeps the requests and needs a `requestAs` line for each field; a skipped field of it counts as named.
  - `skip: true` on an arm of a oneOf group of the resource that no Create or Update body has removes the arm from the response, and the group when one arm is left. It needs `api.operations`. An arm that a request sends keeps the rule of the shared module.
  - `skip: true` on another field of the resource that only Get has is used only when the shared contract checks fail under the field without it, such as a status enum whose first value is not `*_UNSPECIFIED`. Otherwise it is `OVERRIDE_UNUSED`: the requests already omit the field.
  - `types.<Component>.requestWrapper` names the property of the request object of a nested component that holds its fields, such as `policy` in `{"policy": {...}, "logRules": {...}}`. The CR shows them beside the other fields, as Get does. Mode `existing` only. A field of a nested component can then take `requestAs` with one name (no dots), such as `enabled: {name: disabled, requestAs: disabled}`.
  - `inline: true` on an object field of a nested component shows the fields of the object beside the other fields of the component, as a released CR does (`logRules: {inline: true}` puts `severities` on the policy). Create and Update rebuild the object; an optional object is left out when the CR sets none of its fields. The fields keep the lines of the object's component. When the object is an arm of a oneOf, the group gets no rule: a request sends only that arm. An object that is only a oneOf (the request wraps the arms in one required object, such as `parameters` of a rule) shows its arms beside the other fields of the component, and the component gets the exactly-one rule of the arms: exactly one when the object is required, at most one otherwise. An arm that no request sends is never a CR field, so a group with fewer than two settable arms gets no rule either. Mode `existing` only; the line sets no other key.
  - `joinedBy` shows a string that holds several values as a list of strings, and Create and Update join the items with the separator (`name: {name: names, joinedBy: ","}`). The contract limits are those of the joined string, so the list has none; state the released ones with `validators.fields` lines. Mode `existing` only.
  - `integerNames` shows an integer field, or the items of a list of integers, as names, such as the days of a week (`daysOfWeek: {integerNames: [{name: Sunday, value: 1}, ...]}`). The CRD accepts only the names, in the order of the line, and Create and Update send the integer of each name. A name is a plain word. Each value must be inside the API limits of the integer, which the CRD does not state. The names are not API enum values, so the coverage count does not list them. Mode `existing` only.
  - `secretRef: true` lets the CR read a string field, or the values of a map of strings, from a Secret in its namespace. A string keeps its literal field, which becomes optional, and gets `<name>SecretKeyRef`. When the API needs the value, the CRD requires exactly one of the two; otherwise it rejects a CR that sets both. A map gets `<name>FromSecret`, and the CRD rejects a key in both maps. Create and Update read the Secret on every write, through `ResolveSecretValue` and `ResolveSecretValues` of the API package. Errors name the field, the Secret, and the key, never the value. The controller indexes each CR by the Secrets that it names (`SecretNames`), watches Secrets, and gets `get;list;watch` on them. The selector predicate applies to the CR events, not to the Secret events. The map values must have no limits of their own. The literal gets no Kubernetes default: Kubernetes would fill it before the rule runs, so a CR that names only the Secret would fail. An empty API default is dropped, and any other default, from the contract or a `validators` line, stops the run. A field that the CR reads only from its Secret counts as set: it selects its arm in an `exactlyOneOf` rule or a oneOf of the API, where the Secret reference is the same arm, it sends the request object that holds it (`requestAs` with a dot), and a PATCH update mask names its path (`api.updateMask.nested`, or an optional field of a singleton). It works in both modes.
  - `inArms: [arm, ...]` on a top-level string field of the resource, or of a nested component whose arms it shows inline, shows the field in each listed oneOf arm instead of at the top of the object, as a released CR that holds a URL in each type does. Create and Update send the value of the arm that the CR sets; an arm that is not listed sends none. The field keeps `required` and `secretRef` in each arm. Each copy takes the contract limits and the `validators` lines of its own path in the arm, such as `spec.<group>.<arm>.<field>`; a line at the top-level path stops the run. An arm whose component another CR field also uses gets a struct of its own, so the copy never reaches that field. An empty-object arm still sends `{}`. It needs the field in Create and Update. Mode `existing` only.
  - `numericString: true` shows a string that holds a decimal number as an `int64`, as a released CR does when the API sends a limit as text. The contract states the shape with the pattern `^[0-9]+$` (or `^-?[0-9]+$`) and no format; the shared model reads it as a digit string. The CR holds an integer, and Create and Update send its decimal text. The text limits of the contract (`minLength`, `maxLength`) do not apply to the integer, and the CR has no bound: the API rejects a number it cannot take. An API default such as `"0"` becomes the integer default `0`. The line can set only `required`, `optional`, `name`, `description`, `requestAs`, `updateAs`, and `immutable`. Mode `existing` only.
  - `valueFrom: {secret: <name>}` on a plain string field lets a CR source the string from a Secret, as the released Connector does. The API takes only a literal, so the key is opgen-only (the shared `iac` module carries API facts). The CR keeps the string, optional, and gains an optional sibling `<name>` of type `corev1.SecretKeySelector`. Create and Update send the literal, or the value that `ResolveSecretKeyRef` (`api/coralogix/v1alpha1/secretkeyref.go`) reads from the Secret in the namespace of the resource. The API request never holds the reference. The controller gets a Secret read marker, and it watches Secrets: `watchSecrets` (`internal/controller/coralogix/v1alpha1/secret_watch.go`) indexes each CR by the Secrets that its spec references, and a Secret change enqueues the CRs that the selector matches. A CR that sets both sources fails Create and Update, as a backstop for objects that skip admission. A missing Secret or key is an error, also with `optional: true`. A CEL rule on the component keeps one of the two: `Exactly one of <field> or <name> must be set` when the contract requires the string or the line sets `requireOne: true`, else `!(has(self.<field>) && has(self.<name>))` with `Only one of <field> or <name> can be set`, the released Connector rule for `templateSecretKeyRef`. Mode `existing` only. The line cannot set `skip`, `ref`, `readOnly`, `required`, `sendNullAsEmpty`, `omitEmptyInRequest`, `createAs`, `requestAs`, `updateAs`, `updateDefault`, `itemName`, `requestValueBy`, `unwrap`, `joinedBy`, `immutable`, `integerNames`, `setByHook`, `secretRef`, `inArms`, `inline`, `collection`, `listMapKey`, or `emptyObject`, and the field cannot be an arm of a oneOf or move into a group. The e2e sweep sends the literal only: no test sends the Secret arm to the live API yet. The contract limits of the string follow `validators`: state a released string without limits with its `validators.fields` line.
  - Two CR paths of one component share one Go type when their `validators.fields` lines are the same; different lines still give each path its own type.
  - A kind that is already plural keeps its name as the resource plural: it ends in `s`, but not in `ss`, `us`, `is`, or `as` (`TCOLogsPolicies`, `ProductAnalyticsSettings`).
  - `ref: {form: namedBackendOnly}` needs no CR kind of its own: `kind` only names the API resource in messages.
  - `finalizer` keeps the released finalizer name of an existing kind. The generated name is `kebab(Kind).coralogix.com/finalizer`. A released kind with another name must set it, or deleting its existing objects hangs. It is an operator key, so the shared `iac` module does not know it.
  - Generated controllers keep Create and Update bodies and responses out of operator logs. The old `hideBodiesInLogs` key is accepted but has no effect. Do not add payload logging to a controller.
  - `hooks` lists the handwritten steps of the generated lifecycle (see "Hooks" below). `status` declares extra status fields for a hook to set: `status: {externalId: {type: string}}`, with type `string`, `int32`, `int64`, or `bool`. Each field is a pointer with `omitempty`. `keepOnCleanup: true` keeps the field when a selector mismatch clears the remote status (like Dashboard `status.imported`). A generated kind with a `status` field owns its cleanup list: the cleanup removes `id`, `conditions`, `printableStatus`, and the fields without `keepOnCleanup`. The older fixed fields of handwritten kinds (`externalId`, `revision`, `accessPolicyManaged`) are removed only for a kind without `status` fields. A name cannot be `id`, `conditions`, or `printableStatus`. `status` is valid without `hooks`. Both keys need mode `existing`.
  - `recorder: true` (mode existing, needs a hook) gives the reconciler `Recorder record.EventRecorder`, which the registry sets from the manager, and the events RBAC marker. Use it when a hook records an event.
  - `enums.<component>` sets the CR spellings of an API enum and lists the rejected values. The accepted values are the contract values, without the zero value and without the rejected values, in contract order. A new contract value is accepted with no edit, and it gets the spelling that the line's `names`, `verbatim`, and `trimPrefix` rules give, or the default spelling. The old `values` key is an error.
  - `rejected` is a list of `{value, reason}`. The reason is required. It says why the operator cannot accept the value.
  - `zero`, `names`, `verbatim`, and `trimPrefix` set CR spellings. `names` and `trimPrefix` must match accepted values. `order` lists API values in the order of the released CRD: they come first, in that order, and the other accepted values follow in contract order, so a new contract value is still accepted with no edit. `order` can list the zero API value too, to place it where the released enum has it (the lowest priority last); the value must be accepted, so `rejectZero` forbids it. `aliases` maps one accepted CR spelling to another business value for requests. Each accepted spelling maps to a checked SDK constant. A new kind uses the contract without an enum line.
  - An enum with only the zero value (`*_OR_UNSPECIFIED` with no other value, such as a condition type with one operator) is accepted when `zero` names its spelling. `rejectZero: true` leaves it with no value and stops the run.
  - `opgen check-schema` accepts an enum list that keeps every old value and adds new ones. A removed value or any other rule change still needs an approval.

    ```yaml
    enums:
      notification_center.EntityType:
        zero: unspecified
        rejectZero: true
        rejected:
          - {value: TEST_NOTIFICATIONS, reason: the released CRD never accepted this value}
    ```
  - Check values before writing them into Kubebuilder markers. Reject syntax characters that controller-gen can read as marker separators, or encode the values so the generated CRD keeps them exactly. An `Enum` marker with a value that is not a plain name, such as `5m`, quotes every value: controller-gen reads an unquoted `5m` as a number.
- Hooks: a hook is handwritten Go code that runs at a fixed point of the generated lifecycle. It covers behavior that no override key can express. A hook changes the generated body. It never replaces it, so a new API field still reaches the CR, the conversions, and the request with no hook change.
  - Declare hooks in `behavior-overrides.yaml`: `hooks: [validate, beforeCreate, adopt, beforeUpdate, afterCreate, afterUpdate, beforeDelete]`. Mode `existing` only. `delete` replaces the generated DELETE, and a kind cannot declare it with `beforeDelete`. `afterCreate` needs `afterUpdate`: a failed `afterCreate` keeps `status.id`, so only `afterUpdate` runs on the next run and repairs it. `adopt` returns the id of a remote resource that already exists, such as one named by an import annotation: Create then saves it as `status.id` and makes no API Create. It cannot be declared with `afterCreate`, which would have no response.
  - Write each hook as an unexported method of the reconciler, in a handwritten file of the same package: `internal/controller/coralogix/v1alpha1/<kind>_hooks.go`. The file has no generated header, so the generator never writes or removes it. Add the `+kubebuilder:rbac` markers that the hooks need to this file.
  - A declared hook without a method fails `go build`. A method without a declared hook fails the `unused` linter.
  - A kind with a hook gets `ClientSet *cxsdk.ClientSet` on its reconciler. Get the Kubernetes client and the settings from `config.GetClient()` and `config.GetConfig()`.
  - Signatures (`body` is what `CreateRequest` or `UpdateRequest` returns, `resp` is what the SDK `Execute()` returns):

    ```go
    func (r *ThingReconciler) validate(ctx context.Context, log logr.Logger, cr *v1alpha1.Thing) error
    func (r *ThingReconciler) beforeCreate(ctx context.Context, log logr.Logger, cr *v1alpha1.Thing, body *sdk.CreateThingRequest) error
    func (r *ThingReconciler) adopt(ctx context.Context, log logr.Logger, cr *v1alpha1.Thing, body *sdk.CreateThingRequest) (string, error) // "" creates the resource
    func (r *ThingReconciler) beforeUpdate(ctx context.Context, log logr.Logger, cr *v1alpha1.Thing, body *sdk.ReplaceThingRequest) error
    func (r *ThingReconciler) afterCreate(ctx context.Context, log logr.Logger, cr *v1alpha1.Thing, resp *sdk.CreateThingResponse) error // resp is map[string]interface{} when the API returns an empty object
    func (r *ThingReconciler) afterUpdate(ctx context.Context, log logr.Logger, cr *v1alpha1.Thing, resp *sdk.ReplaceThingResponse) error // resp is map[string]interface{} when the API returns an empty object
    func (r *ThingReconciler) beforeDelete(ctx context.Context, log logr.Logger, cr *v1alpha1.Thing) error
    func (r *ThingReconciler) delete(ctx context.Context, log logr.Logger, cr *v1alpha1.Thing) error
    ```

  - Create runs: `validate`, build the body, `beforeCreate`, `adopt` (an id ends Create here), the API Create, save `status.id` and the finalizer, `afterCreate`, save the status again if a hook changed it. Create keeps the `keepOnCleanup` status fields when it sets `status.id`. Update runs: `validate`, build the body, `beforeUpdate`, the API Update, `afterUpdate`, save the status if a hook changed it. Delete runs `beforeDelete` and the generated DELETE (404 is success), or `delete` alone. Delete also runs on a selector mismatch and on every retry.
  - A failure before the API Create creates nothing remote. A failure of `afterCreate` keeps `status.id`. The next run takes the Update path, and `afterUpdate` repairs what `afterCreate` missed.
  - Status that a hook changes is saved only for a generated kind with hooks (`SavesHookStatus`). A handwritten kind keeps its behavior: SLO changes `status.revision` in `HandleUpdate` and relies on it not being saved.
  - Errors: a `validate` error sets reason `ValidationFailed`. Any other hook error sets reason `HookFailed`. Return the error. Do not log and return. A hook error is never a remote NotFound: it never removes `status.id`, even when it wraps a 404 from another API.
  - **Safe-hook rule.** Every hook can run many times. `afterUpdate` runs on every reconcile interval, also when nothing changed. Delete hooks run again after a failure and on selector mismatch. A hook is safe when running it 1 time or 100 times leaves the same result.
    - Read the current state. Create it if it is missing. Update it if it differs.
    - Do not create a remote object or a Kubernetes object blindly.
    - Do not append to a body field that the generated code filled, unless the hook builds the whole field.
    - Delete hooks accept a resource that is already gone.
    - Keep API calls few.

    ```go
    // Safe: make sure the Secret is right.
    err := c.Get(ctx, key, existing)
    if apierrors.IsNotFound(err) { return c.Create(ctx, desired) }
    if err != nil { return err }
    existing.Data = desired.Data
    return c.Update(ctx, existing)

    // Unsafe: the second run fails with AlreadyExists, every time.
    return c.Create(ctx, desired)

    // Unsafe: each run adds one more item.
    body.Retentions = append(body.Retentions, extra)
    ```

  - Test each hook: call it twice on the same input. Check the same result and no second remote object. The skill `.claude/skills/write-opgen-hook/SKILL.md` has the test pattern.
  - There is no hook for `SetupWithManager`.
- Manifests: `opgen generate` also writes `manifests/<Kind>.json`, the manifest of a kind (the format is `iac/manifest` of the shared module). It says, for each API field, where the CR holds it and in what shape: the CR path, the spelling of an enum value, a number written as a quoted decimal, a default, a zero that a required CR field needs, a Secret reference, or why the field is not shown. A tool that renders configuration from API data reads it, so that tool never derives a CR name. The generator writes it from the structures that write the CRD types (`crField`, `enumMap`), and checks it with `manifest.Validate` against the model of the kind. The root package `manifests` embeds the files: `manifests.Get(kind)`. It imports nothing.
  - The generator owns every `.json` file of `manifests/`, because JSON has no room for a header. It removes the file of a kind that is no longer listed, or that no longer has a manifest. The handwritten `manifests.go` stays.
  - A kind whose shape the format cannot hold gets no manifest. `opgen generate` prints one line for it (`no manifest for <Kind>: <path>: <reason>`), and the run does not fail. Today these shapes have no manifest: `ref`, `joinedBy`, `integerNames`, `numericString`, `itemName`, `inline`, `groups`, `createAs`, `setByHook`, `content`, `spec` fields, `api.requestValues` with `source: field`, `responseMap`, an id inside a wrapper object, and `date-time` values. To support one, add it to the format first (the shared module), then to opgen.
  - Enum facts are the inverse of the conversion. An alias shows as the value that it sends (`unspecified` shows as `percentage`). A zero value that the CR does not accept shows as absent (`null`). A rejected value is refused with the reason of its `rejected` line.
  - `dropItemWhen: <bool, string, or number>` on a field line states that a renderer drops the list item or map value that holds the field when the field has this value. Use it for a contract read-only field that the CR leaves out and whose value marks an item that the service owns and the operator refuses, such as `cxManaged` of a quota rule. The line sets no other key, and it changes only the manifest. The field must not be a CR field.
  - A hook may add data to a request, but it must not change a value that the CR holds between the spec and the API. A manifest cannot say such a change, and a renderer would write a CR that does not round-trip. If a hook does this, the kind needs a format key first, or no manifest.
  - `TestManifestsMatchTheCRDs` checks that every target path and every enum spelling of a manifest is in the CRD of its kind.
- Collections: a kind that holds a set of remote objects under stable keys and manages them with the bulk operations of the API (one Create, one Replace, one Delete for the whole set) is a collection, not a resource of the contract. `kinds.yaml` lists it with `collection: true` and no `resource`, and its input is `tools/opgen/kinds/<kind>/collection.yaml` (strict keys). It has no `behavior-overrides.yaml` and no `e2e.yaml`.
  - The reconcile loop is not generated. It is `internal/controller/coralogix/bulkcollection`, a generic engine: finalizer, selector mismatch, deletion, per-key `status.<items>[]` (`key`, `id`, `state`, `message`), conditions, and what each answer of a bulk call means. The generated controller configures it, so a fix of the lifecycle is one change for every collection. The CR has no `status.id`; `HasIDInStatus` is true when one key has an id.
  - The generator writes `<kind>_types.go`, `<kind>_controller.go`, the sample, and `tests/e2e/<kind>_generated_test.go`. It writes no conversion file and no coverage test: the value of an item is the spec of another kind, which has its own coverage. The e2e test creates every item of `e2e.items`, changes one, reorders them, renames a key (a delete and a create), removes an item, and deletes the CR; the fixture must fit `items.min`/`items.max` before and after that removal. It reads each remote object with `e2e.get` and compares the JSON path `e2e.remote` with the spec field `e2e.field`.
  - Keys of `collection.yaml`: `noun` (one lower-case word that names an item in messages and docs), `finalizer` (the released name, when it is not the generated one), `items` (`field`, `min`, `max`, and `spec: {kind, version}`, the kind whose spec is the value of an item, as in a `ref`; the Go type is its `<Kind>Spec` in the API package of that version), `ignored` (released fields of an item status that no longer have an effect, with the shape of `types.<Component>.ignored`: a map of the name to `type`, `bool` or `string`, and a `doc` that says why), `sdk` (`package`, `client`, `accessor`), `create`, `replace`, `delete`, and `e2e`.
  - `create` names the operation, the request type and its list of items, the item type, the list of created objects with the property of the id (`created: {list, id}`), and the list of refused items (`failed: {list, index, reason}`). The API answers with the created objects in request order, without the refused ones, and names a refused item by its index in the request. `replace` names the same for Replace, and the answer names each object by its id: `replaced: {list, id}`, `skipped`, `failed: {list, id, reason}`, `notFound`. `delete` names the request and its `ids`, and the `deleted` and `notFound` lists of the answer. `delete.single` is the operation that deletes one object by id.
  - A bulk Delete does not list an id that the API does not know, neither as deleted nor as not found. The engine then deletes that one object with `delete.single`: a 404 is a deletion, and any other failure keeps the key. Without `delete.single` the key stays and the status says so. The engine also falls back to `delete.single` for every id when the bulk Delete is refused with a 400.
  - Every name is checked against the pinned SDK before anything is written (`COLLECTION_SDK_MISMATCH`): the client and its accessor in the client set, each operation and its request builder, each list and field with its shape, an id or a reason as a string or a pointer to one, an index as an integer. A pointer or a value makes no difference: the generated code reads a field with `bulkcollection.Str` and `bulkcollection.Int`. A file error is `COLLECTION_INVALID`.
  - The kind declares two hooks in a handwritten file of the controller package, `<kind>_hooks.go`. The generator never writes it, and a missing or wrong hook fails `go build`. Each hook converts one item of the spec to an item of a bulk request. It runs on every reconcile, so it sets the same value each time and creates nothing:

    ```go
    func (r *ThingSetReconciler) createItem(ctx context.Context, log logr.Logger, cr *v1alpha1.ThingSet, item *v1alpha1.ThingSetItem) (sdk.ThingToCreate, error)
    func (r *ThingSetReconciler) replaceItem(ctx context.Context, log logr.Logger, cr *v1alpha1.ThingSet, item *v1alpha1.ThingSetItem, id string) (sdk.ThingToReplace, error)
    ```

    A conversion error fails that key only: its status is `Failed` and the other keys are still sent. Keep request bodies and raw errors out of logs, as everywhere else.
  - A status entry keeps a field that the engine does not know (`ignored`) while the engine updates the entry. An entry for a new key, and an entry that the API reports as not found, start empty.
  - A collection has no manifest: it has no API resource of its own, and the manifest of its item kind describes the item.
  - The synthetic `BulkThing` of `tools/opgen/internal/generator/testdata` is the test kind. `TestGeneratedKindsBuildInTheOperator` builds it with the real engine.
- Automated regeneration: `.github/workflows/regenerate-generated-kinds.yaml` opens the PR `auto/sdk-regenerate` that pins a new Management SDK and runs `make codegen` for every kind of `kinds.yaml`. There is no list of kinds to keep. The SDK repository sends `sdk-spec-updated` to this repository and to the Terraform provider with one job (`notify-iac-consumers.yml`), and a weekday cron catches a lost dispatch. `scripts/regenerate-from-sdk.sh <ref>` is the same step for a local run; it prints the kinds whose files changed. When the generator stops on a new contract shape (for example a new enum value that `e2e.yaml` has no entry for), no PR opens and Slack gets the failure: fix the kind input and run the workflow by hand with `sdk_ref`. The workflow needs `ECO_SYSTEM_AUTOMATION_APP_ID` and `ECO_SYSTEM_AUTOMATION_APP_PRIVATE_KEY` (the `eco-system-automation` GitHub App must be installed on this repository) and `SLACK_CI_WEBHOOK_URL`.
- Goldens: `cd tools/opgen && go test ./internal/generator -update` rewrites them. Review the golden diff like code.
- When a synthetic CR field changes, update envtest objects that use its golden CRD and run `make unit-tests`.
- Version: the generated files have no version in their header. `tools/opgen/versions.yaml` is generated and holds `version.Current` of `tools/opgen/internal/version/version.go` for each kind, so a new version changes one file. Give the generator a new version (during beta, the next `-beta.N`) when a change changes what it produces: a generated file, a golden file, or a `check` report. A refactor with the same output keeps the version. CI enforces this with `tools/opgen/scripts/check-version-change.sh`: it builds opgen at the base commit and at the PR, runs both on the same input, and compares the output.

## Reconciliation

Create, update, delete, and selector-mismatch cleanup must be idempotent.

Deletion must tolerate remote resources that are already gone.

Failed create/update paths must not leave misleading status IDs or `RemoteSynced=True`.

Use the shared reconciler for condition/status transitions unless a controller has a concrete reason to own them.

Return contextual errors from controllers; do not log and return the same error.

Before changing finalizer or status order, consider partial failures, retries, conflicts, and remote resources created before Kubernetes status/finalizer updates succeed.

Preserve `observedGeneration` behavior and `RemoteSynced` reasons from `internal/utils/conditions.go`.

Generated kinds with hooks use two more `RemoteSynced` reasons: `ValidationFailed` (a `validate` hook rejected the resource) and `HookFailed` (any other hook returned an error). The shared reconciler reads the reason from `HookError` and checks it before it checks for a remote NotFound.

When a remote resource is missing during update, the shared reconciler removes `status.id` so the next reconciliation can recreate it.

A CR that is being deleted and has no `status.id` names no remote resource. The shared reconciler removes its finalizer with no API call and never creates on the way out. A reconciler whose remote resource does not depend on the id, such as a singleton, implements `DeletesWithoutStatusID() bool`: its `HandleDeletion` still runs. Opgen writes the method for a singleton with a status id. A handwritten singleton that leaves the method out leaks its remote object when it is deleted without a status id.

An optional reference that is not set must leave its field out of the request. Do not send the zero id: the API reads it as a real id and rejects it.

During a Helm upgrade, the old operator pod can stay leader for about 20–30 seconds after the new CRDs are applied. It writes objects back with its own Go types, so it drops spec fields it does not know. The new operator must handle the result: a resource with a status id and without those fields.

Deep-copy status values that contain slices or maps before change detection. A shallow copy can hide in-place condition changes.

## Review Checklist

- Check CRD compatibility: field names, JSON tags, enum strings, defaulting, validation markers, required/optional behavior, and status shape.
- Check `+kubebuilder:default` against presence semantics: a zero-value default on a non-pointer `omitempty` field is a no-op, and a non-zero default needs a pointer field.
- Check that the Go type can decode every value that admission accepts. One stored object that fails to decode, such as a negative number in a `uint32` field, fails the typed List of the whole kind, so the controller stops reconciling every object of that kind.
- Keep CRD validation no stricter than the remote API. A validation marker or CEL rule may move a remote error earlier, from a failed reconcile to admission. It must not reject a value the API accepts. Loosening a rule later is safe; tightening one is a breaking change, so an unverified rule has to be settled before it ships.
- Bound lists used by CEL rules with the API limit. An unbounded list can make a nested CRD exceed the Kubernetes CEL cost budget.
- Trace touched fields end to end: CR spec -> controller conversion -> Coralogix API request -> remote response -> status/conditions -> samples/docs.
- Check null, empty, pointer, wrapper, and zero-value drift between Kubernetes objects, Go structs, SDK models, protobufs, and remote API defaults.
- Check finalizer/status ordering for partial failures, retries, conflicts, remote not-found responses, and selector mismatch cleanup.
- Confirm generated artifacts are in sync after API changes: DeepCopy, CRDs, docs, Helm chart CRDs, and samples.
- Prefer regression tests for create, second reconcile, update, remove optional fields, delete when remote is already gone, and status-missing recovery.

## Runtime Configuration

- `CORALOGIX_API_KEY` is required.
- Exactly one of `CORALOGIX_REGION` (`AP1`, `AP2`, `AP3`, `EU1`, `EU2`, `US1`, `US2`, `US3`) or `CORALOGIX_DOMAIN` is required.
- Optional selectors: `LABEL_SELECTOR` and `NAMESPACE_SELECTOR`.
- Per-kind reconcile intervals use `<KIND>_RECONCILE_INTERVAL_SECONDS`; nonzero values must be at least 30 seconds.
- The chart renders the arg of a new operator flag only when its value is not the default. An operator image older than the flag stops on an unknown flag, and a chart can run an older image (CI deploys the chart with the released image).

## Commands

```bash
make build              # Generate code and build bin/manager
make run                # Run the controller against the current kubeconfig
make lint               # Run golangci-lint
make unit-tests         # Generate manifests/code, install envtest, run controller tests
make manifests          # Regenerate CRDs and RBAC
make generate           # Regenerate DeepCopy methods
make generate-api-docs  # Regenerate docs/api.md
make helm-sync-check    # Verify chart CRDs match generated CRDs
make helm-update-crds   # Sync generated CRDs into the Helm chart
make helm-sync-docs     # Regenerate chart README with helm-docs
make bump               # Open a release PR from origin/main with the version bumped (BUMP=patch|minor|major); merging it releases
make bump-version       # Bump the version in the working tree only
```

Cluster/API tests:

```bash
make integration-tests  # kubectl kuttl test
make e2e-tests          # ginkgo --procs=4 -v ./tests/e2e/ (override with E2E_PROCS)
```

`make unit-tests` uses envtest assets for Kubernetes `1.30.3` and writes `cover.out`; it no longer needs a running cluster. Integration and e2e tests require a Kubernetes cluster and real Coralogix access.

## Validation

Use focused unit/envtest coverage for controller behavior, validation, status transitions, selector behavior, and idempotent delete/update flows.

Use KUTTL or e2e coverage when Kubernetes wiring, CRDs, Helm packaging, or real API behavior is part of the risk.

The live jobs in `.github/workflows/live-tests.yaml` run at the same time. Each job uses its own Coralogix account. The coverage shards share one account. A second workflow run uses those same accounts, so the whole run waits in the group `coralogix-operator-live-cx`. `cancel-in-progress` stays false. The required check is `Live tests result`. Keep that name. Do not add `needs` between these jobs to keep them off one account. A new job needs the next numbered account. Add that job to the `needs` list of `Live tests result` and `Notify Slack on failure`. A job that is missing from `Live tests result` does not block merges.

When a test reads a remote resource, do not depend on the order of items inside a returned list. The API can return
list elements in any order. Assert on a set or find the element by an identifying field, instead of indexing a fixed
position.

Before finishing code changes, prefer:

```bash
make generate
make manifests
make lint
make unit-tests
```

For CRD or chart changes, also run:

```bash
make generate-api-docs
make helm-sync-check
```

If tests cannot be run, state the skipped command and why it was skipped.

## Repo Map

Use this map to choose the smallest useful reading set before opening broad directories.

- `cmd/main.go` wires manager setup, SDK clients, schemes, controllers, health checks, and metrics.
- `api/coralogix/v1alpha1/*_types.go` and `api/coralogix/v1beta1/*_types.go` define CRD specs/statuses and Kubebuilder markers.
- `internal/controller/coralogix/coralogix-reconciler/coralogix_reconciler.go` is the shared lifecycle engine.
- `internal/controller/coralogix/v1alpha1/*_controller.go` and `internal/controller/coralogix/v1beta1/*_controller.go` contain per-kind logic and model conversion.
- `internal/controller/prometheusrule_controller.go` handles Prometheus Operator integration.
- `internal/config/` owns runtime config, selectors, reconcile intervals, and controller-runtime globals.
- `internal/utils/` holds kind names, labels/annotations, condition reasons, and shared helpers.
- `config/crd/bases/`, `config/rbac/`, `config/manager/`, `config/default/`, and `config/prometheus/` are generated or assembled deployment manifests.
- `config/samples/` contains public sample CRs.
- `charts/coralogix-operator/` contains the Helm chart.
- `docs/api.md` is generated from CRDs. `docs/prometheus-integration.md` and `docs/metrics.md` are hand-written.
- `tests/e2e/` contains Go/Ginkgo tests that hit real Coralogix APIs. `tests/integration/` contains KUTTL scenarios.
- `manifests/` holds the generated manifest of each opgen kind (`<Kind>.json`) and the Go package that embeds them. Do not edit the JSON files.
- `tools/cxo-observer/` is a supporting observer tool.
- `.claude/skills/<skill-name>/SKILL.md` stores short agent lessons. `.cursor/skills` is a symlink to that directory.

Primary resource kinds:

- `v1beta1`: `Alert`.
- `v1alpha1`: `AIEvaluation`, `AlertScheduler`, `ApiKey`, `ArchiveLogsTarget`, `ArchiveMetricsTarget`, `Connector`, `CustomEnrichment`, `CustomRole`, `Dashboard`, `DashboardsFolder`, `Enrichment`, `Events2Metric`, `GlobalRouter`, `Group`, `Integration`, `IPAccess`, `OutboundWebhook`, `Preset`, `QuotaAllocationRuleSet`, `RecordingRuleGroupSet`, `RuleGroup`, `Scope`, `SLO`, `TCOLogsPolicies`, `TCORumPolicies`, `TCOTracesPolicies`, `View`, `ViewFolder`.

Quick navigation:

```bash
rg "<Kind>" api internal/controller config/samples tests
rg "HandleCreation|HandleUpdate|HandleDeletion" internal/controller/coralogix
rg "<json_or_status_field>" api internal/controller config/samples
```
