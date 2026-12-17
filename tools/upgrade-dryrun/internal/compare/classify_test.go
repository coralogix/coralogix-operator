package compare

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/contract"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
)

// A contract with one write. The new version of it adds a field and drops one, as a regenerated
// SDK does. The tests read both with no hand-written list of fields.
func thingContract(t *testing.T, route string, fields string) *contract.Contract {
	t.Helper()
	c, err := contract.Parse([]byte(`
paths:
  ` + route + `:
    put:
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
` + fields))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

const (
	oldFields = `
                name: {type: string}
                legacy: {type: string}
                description: {type: string}
`
	newFields = `
                name: {type: string}
                ignoreInfinity: {type: boolean, x-coralogix-presence: true}
                description: {type: string, x-coralogix-presence: true}
                priority: {type: integer}
`
)

func requestChange(path, kind, before, after string) Change {
	c := Change{Path: path, Kind: kind}
	if before != "" {
		c.Before = json.RawMessage(before)
	}
	if after != "" {
		c.After = json.RawMessage(after)
	}
	return c
}

func TestClassify(t *testing.T) {
	route := "/things/v1/{id}"
	c := Classifier{Old: thingContract(t, route, oldFields), New: thingContract(t, route, newFields), To: "v2"}
	request := "PUT /mgmt/openapi/5/things/v1/7"
	alerts := []Alert{
		{Name: "new-field", Status: StatusChanged, Request: request,
			Changes: []Change{requestChange("ignoreInfinity", KindAdded, "", "false")}},
		{Name: "dropped-field", Status: StatusChanged, Request: request,
			Changes: []Change{requestChange("legacy", KindRemoved, `"x"`, "")}},
		{Name: "empty-without-presence", Status: StatusChanged, Request: request,
			Changes: []Change{requestChange("name", KindAdded, "", `""`), requestChange("priority", KindRemoved, "0", "")}},
		{Name: "empty-with-presence", Status: StatusChanged, Request: request,
			Changes: []Change{requestChange("description", KindAdded, "", `""`)}},
		{Name: "new-value", Status: StatusChanged, Request: request,
			Changes: []Change{requestChange("name", KindChanged, `"a"`, `"b"`)}},
		{Name: "mixed", Status: StatusChanged, Request: request,
			Changes: []Change{requestChange("ignoreInfinity", KindAdded, "", "true"), requestChange("name", KindChanged, `"a"`, `"b"`)}},
		{Name: "moved", Status: StatusChanged, Request: request,
			Changes: []Change{requestChange(RequestPath, KindChanged, `"PUT /mgmt/openapi/3/things/v0/7"`, `"`+request+`"`)}},
		{Name: "failed", Status: StatusFailed},
	}
	c.Classify(alerts)

	want := map[string]string{
		"new-field":              StatusExpected,
		"dropped-field":          StatusExpected,
		"empty-without-presence": StatusExpected,
		"empty-with-presence":    StatusChanged,
		"new-value":              StatusChanged,
		"mixed":                  StatusChanged,
		"moved":                  StatusChanged,
		"failed":                 StatusFailed,
	}
	for _, a := range alerts {
		if a.Status != want[a.Name] {
			t.Errorf("%s: status %q, want %q: %s", a.Name, a.Status, want[a.Name], show(a.Changes))
		}
	}
	if got := alerts[0].Changes[0].Expected; got != "new in the API of v2" {
		t.Errorf("reason of a new field: %q", got)
	}
	if got := alerts[1].Changes[0].Expected; got != "no longer in the API of v2" {
		t.Errorf("reason of a dropped field: %q", got)
	}
	mixed := alerts[5].Changes
	if mixed[0].Expected == "" || mixed[1].Expected != "" {
		t.Errorf("each change of a mixed Alert is classified alone: %s", show(mixed))
	}
}

// TestClassifyOldRoute: the old version can call another route. Each side reads its own contract.
func TestClassifyOldRoute(t *testing.T) {
	c := Classifier{Old: thingContract(t, "/things/v0/{id}", oldFields),
		New: thingContract(t, "/things/v1/{id}", newFields), To: "v2"}
	alerts := []Alert{{Status: StatusChanged, Request: "PUT /mgmt/openapi/5/things/v1/7", Changes: []Change{
		requestChange(RequestPath, KindChanged, `"PUT /mgmt/openapi/3/things/v0/7"`, `"PUT /mgmt/openapi/5/things/v1/7"`),
		requestChange("ignoreInfinity", KindAdded, "", "true"),
	}}}
	c.Classify(alerts)
	if alerts[0].Changes[1].Expected == "" {
		t.Errorf("a field that only the new contract has is new on a moved route too: %s", show(alerts[0].Changes))
	}
	if alerts[0].Changes[0].Expected != "" || alerts[0].Status != StatusChanged {
		t.Error("a new route stays a finding")
	}
}

// TestClassifyRemote: a stored object has no request of its own, so each side reads the last write
// of its version. The old version wraps the object in one key and the new one sends it flat; each
// finds the field at its own path.
func TestClassifyRemote(t *testing.T) {
	parse := func(src string) *contract.Contract {
		c, err := contract.Parse([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	c := Classifier{To: "v2", Old: parse(`
paths:
  /things/v1:
    put:
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                thing:
                  type: object
                  properties:
                    name: {type: string}
                    description: {type: string}
`), New: parse(`
paths:
  /things/v1/{id}:
    patch:
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                name: {type: string}
                description: {type: string, x-coralogix-presence: true}
                shared: {type: boolean, x-coralogix-presence: true}
`)}
	records := []fake.Record{
		{Phase: "before", Method: "PUT", Path: "/mgmt/openapi/5/things/v1", ID: "7", Status: 200,
			Body: json.RawMessage(`{"thing":{"name":"a"}}`)},
		{Phase: "after", Method: "GET", Path: "/mgmt/openapi/5/things/v1/7", ID: "7", Status: 200},
		{Phase: "after", Method: "PATCH", Path: "/mgmt/openapi/5/things/v1/7", ID: "7", Status: 200,
			Body: json.RawMessage(`{"name":"b","description":"d","shared":false}`)},
	}
	changes := []RemoteChange{
		{Kind: "thing", ID: "7", Status: RemoteChanged, Changes: []Change{
			requestChange("shared", KindAdded, "", "false"),
			requestChange("description", KindAdded, "", `"d"`),
			requestChange("name", KindChanged, `"a"`, `"b"`),
		}},
		{Kind: "thing", ID: "8", Status: RemoteChanged, Changes: []Change{
			requestChange("shared", KindAdded, "", "false"),
		}},
	}
	c.ClassifyRemote(changes, records, []string{"before"}, "after")
	got := changes[0].Changes
	if got[0].Expected != "new in the API of v2" {
		t.Errorf("a field that only the new contract has: %s", show(got))
	}
	if got[1].Expected != "" {
		t.Errorf("a field that the old contract has below the wrapper is a finding: %s", show(got))
	}
	if got[2].Expected != "" {
		t.Errorf("a changed value is a finding: %s", show(got))
	}
	if changes[1].Changes[0].Expected != "" {
		t.Error("an object without a write on each side stays a finding")
	}
}

func TestClassifyWithoutContracts(t *testing.T) {
	alerts := []Alert{{Status: StatusChanged, Request: "PUT /x", Changes: []Change{requestChange("a", KindAdded, "", "1")}}}
	Classifier{}.Classify(alerts)
	if alerts[0].Status != StatusChanged || alerts[0].Changes[0].Expected != "" {
		t.Error("without contracts every change stays unexpected")
	}
}

func TestRequestDiffDropsUnset(t *testing.T) {
	changes, err := RequestDiff([]byte(`{"a":null,"b":[],"c":{"d":null},"e":[null,1],"f":""}`),
		[]byte(`{"c":{},"e":[null,1],"f":"","g":{"h":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].Path != "g" {
		t.Errorf("null and [] are absent; list items and empty strings stay: %s", show(changes))
	}
}

// TestCreatesReferencedIDs: the fake makes a remote id from the Create body, so a referenced object
// gets another id when a new version changes its Create. The comparison reads each known id as the
// object that it names.
func TestCreatesReferencedIDs(t *testing.T) {
	post := func(id, body string) fake.Record {
		return fake.Record{Phase: "create", Method: "POST", Path: alertsPath, ID: id, Body: json.RawMessage(body)}
	}
	state := func(name, id string) kube.ObjectState {
		return kube.ObjectState{Namespace: "ns", Name: name, State: kube.StateSynced, ID: id}
	}
	oldIDs, newIDs := RemoteIDs{}, RemoteIDs{}
	oldIDs.Add("old-target", "Alert", "ns", "target")
	newIDs.Add("new-target", "Alert", "ns", "target")
	oldIDs.Add("old-other", "Alert", "ns", "other")
	newIDs.Add("new-other", "Alert", "ns", "other")
	oldIDs.Add("old-hook", "OutboundWebhook", "ns", "hook")
	newIDs.Add("new-hook", "OutboundWebhook", "ns", "hook")
	hook := func(id string) string { return strconv.FormatInt(fake.ExternalID(id), 10) }

	old := []kube.ObjectState{state("same-ref", "1"), state("switched-ref", "2")}
	updated := []kube.ObjectState{state("same-ref", "11"), state("switched-ref", "12")}
	oldRecords := []fake.Record{
		post("1", `{"flow":{"alertId":"old-target"},"webhook":`+hook("old-hook")+`}`),
		post("2", `{"flow":{"alertId":"old-target"}}`),
	}
	newRecords := []fake.Record{
		post("11", `{"flow":{"alertId":"new-target"},"webhook":`+hook("new-hook")+`}`),
		post("12", `{"flow":{"alertId":"new-other"}}`),
	}
	got, err := Creates(old, updated, oldRecords, newRecords, "create", oldIDs, newIDs)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Alert{}
	for _, a := range got {
		byName[a.Name] = a
	}
	if a := byName["same-ref"]; a.Status != StatusSame {
		t.Errorf("the same referenced objects with other ids are the same: %s", show(a.Changes))
	}
	a := byName["switched-ref"]
	var after string
	if len(a.Changes) == 1 {
		_ = json.Unmarshal(a.Changes[0].After, &after)
	}
	if a.Status != StatusChanged || after != "<Alert ns/other>" {
		t.Errorf("a reference to another object is a change: %s", show(a.Changes))
	}
}
