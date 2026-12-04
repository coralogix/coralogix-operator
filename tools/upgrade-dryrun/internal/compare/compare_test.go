package compare

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
)

func change(path, kind, before, after string) Change {
	c := Change{Path: path, Kind: kind}
	if before != "" {
		c.Before = json.RawMessage(before)
	}
	if after != "" {
		c.After = json.RawMessage(after)
	}
	return c
}

func TestDiff(t *testing.T) {
	cases := []struct {
		name          string
		before, after string
		want          []Change
	}{
		{"same", `{"a":1,"b":[1,2]}`, `{"b":[1,2],"a":1}`, nil},
		{"value", `{"p":{"enabled":true}}`, `{"p":{"enabled":false}}`,
			[]Change{change("p.enabled", KindChanged, "true", "false")}},
		{"added", `{"a":1}`, `{"a":1,"b":""}`, []Change{change("b", KindAdded, "", `""`)}},
		{"removed", `{"a":1,"b":{}}`, `{"a":1}`, []Change{change("b", KindRemoved, "{}", "")}},
		{"null is not absent", `{"a":null}`, `{}`, []Change{change("a", KindRemoved, "null", "")}},
		{"empty string is not null", `{"a":""}`, `{"a":null}`, []Change{change("a", KindChanged, `""`, "null")}},
		{"order", `{"l":[{"x":1},{"x":2}]}`, `{"l":[{"x":2},{"x":1}]}`,
			[]Change{change("l", KindOrder, `[{"x":1},{"x":2}]`, `[{"x":2},{"x":1}]`)}},
		{"list item", `{"l":[{"x":1},{"x":2}]}`, `{"l":[{"x":1},{"x":3}]}`,
			[]Change{change("l[1].x", KindChanged, "2", "3")}},
		{"longer list", `{"l":[1]}`, `{"l":[1,2]}`, []Change{change("l[1]", KindAdded, "", "2")}},
		{"type", `{"a":"1"}`, `{"a":1}`, []Change{change("a", KindChanged, `"1"`, "1")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Diff([]byte(c.before), []byte(c.after))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("Diff:\n got %s\nwant %s", show(got), show(c.want))
			}
		})
	}
}

func show(changes []Change) string {
	data, err := json.Marshal(changes)
	if err != nil {
		return err.Error()
	}
	return string(data)
}

func put(phase, path, id, body string) fake.Record {
	return fake.Record{Phase: phase, Method: "PUT", Path: path,
		Body: json.RawMessage(`{"id":"` + id + `",` + body + `}`), Status: 200}
}

const alertsPath = "/mgmt/openapi/5/alerts/alerts/v3"

// TestAlertsFixed: a problem of the old version that the new version does not have is fixed, and
// only when the new version runs in the later phase.
func TestAlertsFixed(t *testing.T) {
	state := func(name, status, id string) kube.ObjectState {
		return kube.ObjectState{Namespace: "ns", Name: name, State: status, ID: id, Reason: "R"}
	}
	before := []kube.ObjectState{
		state("unstable", kube.StateSynced, "1"),
		state("failed", kube.StateFailed, "2"),
		state("still-failed", kube.StateFailed, "3"),
		state("no-write", kube.StateSynced, "4"),
	}
	after := []kube.ObjectState{
		state("unstable", kube.StateSynced, "1"),
		state("failed", kube.StateSynced, "2"),
		state("still-failed", kube.StateFailed, "3"),
		state("no-write", kube.StateSynced, "4"),
	}
	records := []fake.Record{
		put("before", alertsPath, "1", `"v":1`),
		put("before", alertsPath, "1", `"v":2`),
		put("after", alertsPath, "1", `"v":2`),
		put("before", alertsPath, "2", `"v":1`),
		put("after", alertsPath, "2", `"v":1`),
		put("before", alertsPath, "3", `"v":1`),
		put("after", alertsPath, "3", `"v":1`),
		put("after", alertsPath, "4", `"v":1`),
	}
	for _, newVersion := range []bool{true, false} {
		got, err := Alerts(before, after, records, "before", "after", newVersion)
		if err != nil {
			t.Fatal(err)
		}
		byName := map[string]Alert{}
		for _, a := range got {
			byName[a.Name] = a
		}
		expect := map[string]string{
			"unstable":     StatusNotStable,
			"failed":       StatusFailed,
			"still-failed": StatusFailed,
			"no-write":     StatusNoWrite, // no write is never fixed: nothing shows what the old version sends
		}
		if newVersion {
			expect["unstable"], expect["failed"] = StatusFixed, StatusFixed
		}
		for name, want := range expect {
			if a := byName[name]; a.Status != want {
				t.Errorf("new version %v: %s: status %q, want %q", newVersion, name, a.Status, want)
			}
		}
		if a := byName["failed"]; newVersion && (a.ID != "2" || a.Request != "PUT "+alertsPath || a.Phase != "before") {
			t.Errorf("a fixed Alert keeps the old phase and gets the new request and id: %+v", a)
		}
	}
}

func TestAlerts(t *testing.T) {
	state := func(name, status, id string) kube.ObjectState {
		return kube.ObjectState{Namespace: "ns", Name: name, State: status, ID: id, Reason: "R"}
	}
	before := []kube.ObjectState{
		state("same", kube.StateSynced, "1"),
		state("changed", kube.StateSynced, "2"),
		state("failed-in-y", kube.StateSynced, "3"),
		state("not-stable-in-x", kube.StateSynced, "4"),
		state("no-write-in-y", kube.StateSynced, "5"),
		state("moved", kube.StateSynced, "6"),
	}
	after := []kube.ObjectState{
		state("same", kube.StateSynced, "1"),
		state("changed", kube.StateSynced, "2"),
		state("failed-in-y", kube.StateFailed, "3"),
		state("not-stable-in-x", kube.StateSynced, "4"),
		state("no-write-in-y", kube.StateSynced, "5"),
		state("moved", kube.StateSynced, "6"),
	}
	records := []fake.Record{
		put("create", alertsPath, "2", `"v":0`), // another phase: not compared
		put("before", alertsPath, "1", `"v":1,"w":2`),
		put("before", alertsPath, "1", `"w":2,"v":1`), // the same body twice
		put("after", alertsPath, "1", `"v":1,"w":2`),
		put("before", alertsPath, "2", `"enabled":true`),
		put("after", alertsPath, "2", `"enabled":false`),
		put("before", alertsPath, "3", `"v":1`),
		put("before", alertsPath, "4", `"v":1`),
		put("before", alertsPath, "4", `"v":2`),
		put("after", alertsPath, "4", `"v":2`),
		put("before", alertsPath, "5", `"v":1`),
		put("before", "/mgmt/openapi/3/alerts/alerts-general/v3", "6", `"v":1`),
		put("after", alertsPath, "6", `"v":1`),
	}
	got, err := Alerts(before, after, records, "before", "after", false)
	if err != nil {
		t.Fatal(err)
	}

	byName := map[string]Alert{}
	for _, a := range got {
		byName[a.Name] = a
	}
	expect := map[string][2]string{ // name -> status, phase
		"same":            {StatusSame, ""},
		"changed":         {StatusChanged, ""},
		"failed-in-y":     {StatusFailed, "after"},
		"not-stable-in-x": {StatusNotStable, "before"},
		"no-write-in-y":   {StatusNoWrite, "after"},
		"moved":           {StatusChanged, ""},
	}
	for name, want := range expect {
		a := byName[name]
		if a.Status != want[0] || a.Phase != want[1] {
			t.Errorf("%s: status %q phase %q, want %q %q", name, a.Status, a.Phase, want[0], want[1])
		}
	}
	if c := byName["changed"].Changes; len(c) != 1 || c[0].Path != "enabled" {
		t.Errorf("changed: %s", show(c))
	}
	if byName["failed-in-y"].Reason != "R" {
		t.Errorf("a failed Alert keeps the reason of its condition")
	}
	if c := byName["moved"].Changes; len(c) != 1 || c[0].Path != RequestPath {
		t.Errorf("a new endpoint is a change of the request: %s", show(c))
	}
}

func TestAlertMissingInPhase(t *testing.T) {
	before := []kube.ObjectState{{Namespace: "ns", Name: "a", State: kube.StateSynced, ID: "1"}}
	records := []fake.Record{put("before", alertsPath, "1", `"v":1`)}
	got, err := Alerts(before, nil, records, "before", "after", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Status != StatusNotHandled || got[0].Phase != "after" {
		t.Errorf("an Alert that the new phase does not list is not handled there: %+v", got)
	}
}

func TestObjectID(t *testing.T) {
	if id := ObjectID(put("before", alertsPath, "abc", `"x":1`)); id != "abc" {
		t.Errorf("id from the body: %q", id)
	}
	del := fake.Record{Method: "DELETE", Path: alertsPath + "/xyz"}
	if id := ObjectID(del); id != "xyz" {
		t.Errorf("id from the path: %q", id)
	}
}

func TestFormat(t *testing.T) {
	if got := Format(nil, 10); got != "(absent)" {
		t.Errorf("nil: %q", got)
	}
	if got := Format(json.RawMessage(`"abcdefghijkl"`), 5); got != `"abcd…` {
		t.Errorf("long: %q", got)
	}
}

func TestSpecRewrites(t *testing.T) {
	before := map[string][]byte{
		"ns/kept":      []byte(`{"enabled":true}`),
		"ns/rewritten": []byte(`{"enabled":false,"name":"x"}`),
		"ns/gone":      []byte(`{}`),
	}
	after := map[string][]byte{
		"ns/kept":      []byte(`{"enabled":true}`),
		"ns/rewritten": []byte(`{"name":"x","enabled":true}`),
	}
	got, err := SpecRewrites("Alert", before, after, "create", "v2.0.3", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "rewritten" || got[0].Phase != "create" || got[0].Version != "v2.0.3" {
		t.Fatalf("rewrites: %+v", got)
	}
	if c := got[0].Changes; len(c) != 1 || c[0].Path != "enabled" || string(c[0].After) != "true" {
		t.Errorf("changes: %s", show(c))
	}
}

func TestSpecRewritesNormalizeQuantityForms(t *testing.T) {
	var specSchema map[string]any
	if err := json.Unmarshal([]byte(`{"properties":{
		"threshold":{"x-kubernetes-int-or-string":true},
		"count":{"x-kubernetes-int-or-string":true},
		"name":{"type":"string"}}}`), &specSchema); err != nil {
		t.Fatal(err)
	}
	before := map[string][]byte{
		"ns/same":    []byte(`{"threshold":"100.4","count":2}`),
		"ns/changed": []byte(`{"threshold":"100.4"}`),
		"ns/string":  []byte(`{"name":"1k"}`),
	}
	after := map[string][]byte{
		"ns/same":    []byte(`{"threshold":"100400m","count":"2"}`),
		"ns/changed": []byte(`{"threshold":"100"}`),
		"ns/string":  []byte(`{"name":"1000"}`),
	}
	got, err := SpecRewrites("Alert", before, after, "create", "v1", specSchema)
	if err != nil {
		t.Fatal(err)
	}
	rewritten := map[string]int{}
	for _, w := range got {
		rewritten[w.Name] = len(w.Changes)
	}
	// An equal quantity in another form is normalized only in a Quantity field; a plain string
	// that the operator changes is a rewrite.
	if rewritten["same"] != 0 || rewritten["changed"] != 1 || rewritten["string"] != 1 {
		t.Fatalf("rewrites: %+v", got)
	}
}

func TestSpecRewritesIgnoreCRDDefaults(t *testing.T) {
	var specSchema map[string]any
	if err := json.Unmarshal([]byte(`{"properties":{
		"enabled":{"type":"boolean","default":true},
		"rules":{"type":"array","items":{"properties":{"condition":{"properties":{
			"conditionType":{"type":"string","default":"moreThan"}}}}}},
		"window":{"type":"object","default":{},"properties":{"minutes":{"type":"integer","default":5}}}}}`),
		&specSchema); err != nil {
		t.Fatal(err)
	}
	before := map[string][]byte{"ns/a": []byte(`{"enabled":false,"rules":[{"condition":{}}]}`)}
	after := map[string][]byte{"ns/a": []byte(
		`{"enabled":true,"rules":[{"condition":{"conditionType":"moreThan"}}],"window":{"minutes":5}}`)}
	got, err := SpecRewrites("Alert", before, after, "after", "v2", specSchema)
	if err != nil {
		t.Fatal(err)
	}
	// A default that the API server adds is no rewrite. A value that the user wrote and the
	// operator changed is, even when the new value is the default.
	if len(got) != 1 || len(got[0].Changes) != 1 || got[0].Changes[0].Path != "enabled" || len(got[0].Normalized) != 2 {
		t.Fatalf("rewrites: %+v", got)
	}
}

func TestAlertsIgnoreTheSDKPrefix(t *testing.T) {
	before := []kube.ObjectState{{Namespace: "ns", Name: "a", State: kube.StateSynced, ID: "1"}}
	records := []fake.Record{
		put("before", "/mgmt/openapi/4/alerts/alerts/v3", "1", `"v":1`),
		put("after", alertsPath, "1", `"v":1`),
	}
	got, err := Alerts(before, before, records, "before", "after", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Status != StatusSame {
		t.Errorf("a new SDK prefix on the same route is no change: %+v", got)
	}
}

func TestSpecRewritesKeepEmptyDrops(t *testing.T) {
	var specSchema map[string]any
	if err := json.Unmarshal([]byte(`{"properties":{
		"labels":{"type":"object","additionalProperties":{"type":"string"}},
		"arm":{"type":"object","properties":{"x":{"type":"string"}}}}}`), &specSchema); err != nil {
		t.Fatal(err)
	}
	before := map[string][]byte{"ns/a": []byte(
		`{"webhooks":[],"labels":{},"arm":{},"text":"","on":false,"n":0,"kept":[1],"list":["a",""]}`)}
	after := map[string][]byte{"ns/a": []byte(`{"list":["a"]}`)}
	got, err := SpecRewrites("Alert", before, after, "create", "v1", specSchema)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, c := range got[0].Changes {
		paths = append(paths, c.Path)
	}
	// Every removal is a rewrite, an empty value too: a version can read "" and an absent field
	// differently, such as Alert spec.accessPolicy.
	want := []string{"arm", "kept", "labels", "list[1]", "n", "on", "text", "webhooks"}
	if !reflect.DeepEqual(paths, want) || len(got[0].Normalized) != 0 {
		t.Fatalf("rewrites %q, want %q; normalized %d", paths, want, len(got[0].Normalized))
	}
}

func TestAlertsCompareTheWholeRequest(t *testing.T) {
	states := []kube.ObjectState{
		{Namespace: "ns", Name: "query", State: kube.StateSynced, ID: "1"},
		{Namespace: "ns", Name: "auth", State: kube.StateSynced, ID: "2"},
		{Namespace: "ns", Name: "number", State: kube.StateSynced, ID: "3"},
	}
	with := func(rec fake.Record, query, auth string) fake.Record {
		rec.Query, rec.Auth, rec.ContentType = query, auth, "application/json"
		return rec
	}
	records := []fake.Record{
		with(put("before", alertsPath, "1", `"v":1`), "", "Bearer <key>"),
		with(put("after", alertsPath, "1", `"v":1`), "force=true", "Bearer <key>"),
		with(put("before", alertsPath, "2", `"v":1`), "", "Bearer <key>"),
		with(put("after", alertsPath, "2", `"v":1`), "", "<key>"),
		with(put("before", alertsPath, "3", `"v":1`), "", "Bearer <key>"),
		with(put("after", alertsPath, "3", `"v":1.0`), "", "Bearer <key>"),
	}
	got, err := Alerts(states, states, records, "before", "after", true)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"query": RequestPath, "auth": AuthPath, "number": "v"}
	for _, a := range got {
		if a.Status != StatusChanged || len(a.Changes) != 1 || a.Changes[0].Path != want[a.Name] {
			t.Errorf("%s: %s %s", a.Name, a.Status, show(a.Changes))
		}
	}
}

func TestRemoteState(t *testing.T) {
	store := func(objects map[string]string) map[string]map[string]json.RawMessage {
		out := map[string]map[string]json.RawMessage{}
		for key, value := range objects {
			kind, id, _ := strings.Cut(key, "/")
			if out[kind] == nil {
				out[kind] = map[string]json.RawMessage{}
			}
			out[kind][id] = json.RawMessage(value)
		}
		return out
	}
	before := store(map[string]string{
		"webhook/1": `{"name":"hook","url":"a"}`,
		"webhook/2": `{"name":"gone"}`,
		"alert/3":   `{"alertDefProperties":{"name":"x","v":1}}`,
		"slo/4":     `{"name":"same"}`,
	})
	after := store(map[string]string{
		"webhook/1": `{"name":"hook","url":"b"}`,
		"alert/3":   `{"alertDefProperties":{"name":"x","v":2}}`,
		"alert/5":   `{"alertDefProperties":{"name":"extra"}}`,
		"slo/4":     `{"name":"same"}`,
	})
	got, err := RemoteState(before, after, fake.AlertKind, nil)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, c := range got {
		lines = append(lines, c.Kind+"/"+c.ID+" "+c.Status+" "+c.Name)
	}
	want := []string{"alert/5 created extra", "webhook/1 changed hook", "webhook/2 deleted gone"}
	if !reflect.DeepEqual(lines, want) {
		t.Errorf("remote changes:\n got %q\nwant %q", lines, want)
	}
}

func TestNotes(t *testing.T) {
	records := []fake.Record{
		{Phase: "before", Host: "localhost", Path: "/mgmt/openapi/3/alerts/alerts-general/v3"},
		{Phase: "after", Host: "api.localhost", Path: alertsPath},
	}
	if got := Notes(records, "before", "after"); len(got) != 1 ||
		got[0] != "The API base path changed: /mgmt/openapi/3 -> /mgmt/openapi/5" {
		t.Errorf("notes: %q", got)
	}
	if got := Notes(records[:1], "before", "before"); got != nil {
		t.Errorf("no change, no note: %q", got)
	}
	before := []string{"before"}
	if got, known := HostChange(records, before, "after"); got != "localhost -> api.localhost" || !known {
		t.Errorf("host change: %q %v", got, known)
	}
	if got, _ := HostChange(records[:1], before, "before"); got != "" {
		t.Errorf("no change: %q", got)
	}
	gone := []fake.Record{{Phase: "before", Host: "a"}, {Phase: "before", Host: "b"}, {Phase: "after", Host: "a"}}
	if got, _ := HostChange(gone, before, "after"); got != "" {
		t.Errorf("a host that is no longer called breaks nothing: %q", got)
	}
	// Every object of the old version failed before its first request: no base host.
	failed := []fake.Record{{Phase: "after", Host: "api.localhost"}}
	if got, known := HostChange(failed, before, "after"); got != "" || known {
		t.Errorf("without a base host there is no change: %q %v", got, known)
	}
	// The base is every phase of the old version.
	created := []fake.Record{{Phase: "create", Host: "localhost"}, {Phase: "after", Host: "localhost"}}
	if got, known := HostChange(created, []string{"create", "before"}, "after"); got != "" || !known {
		t.Errorf("a host of the create phase is a base host: %q %v", got, known)
	}
}

func TestVolatile(t *testing.T) {
	create := Store{"webhook": {"1": json.RawMessage(`{"name":"h","uuid":"a","url":"x"}`)}}
	before := Store{"webhook": {"1": json.RawMessage(`{"name":"h","uuid":"b","url":"x"}`)}}
	after := Store{"webhook": {"1": json.RawMessage(`{"name":"h","uuid":"c","url":"y"}`)}}
	volatile, err := Volatile(create, before)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RemoteState(before, after, "", volatile)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got[0].Changes) != 1 || got[0].Changes[0].Path != "url" {
		t.Errorf("a field that the old version changes on each write is no change: %+v", got)
	}
	if note := VolatileNote(volatile); !strings.Contains(note, "webhook uuid") {
		t.Errorf("note: %q", note)
	}
}

func TestAlertsLeaveOutTheCreateOfThePhase(t *testing.T) {
	states := []kube.ObjectState{{Namespace: "ns", Name: "a", State: kube.StateSynced, ID: "1"}}
	create := put("bridge", alertsPath, "1", `"v":1`)
	create.Method = http.MethodPost
	records := []fake.Record{create, put("bridge", alertsPath, "1", `"v":2`), put("after", alertsPath, "1", `"v":2`)}
	got, err := Alerts(states, states, records, "bridge", "after", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Status != StatusSame {
		t.Errorf("a Create and the Update after it are stable: %+v", got)
	}
}
