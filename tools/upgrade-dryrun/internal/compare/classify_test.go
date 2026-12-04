package compare

import (
	"encoding/json"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/contract"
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
