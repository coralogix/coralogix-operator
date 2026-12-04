package coverage

import (
	"reflect"
	"testing"

	"sigs.k8s.io/yaml"
)

func TestItemsAndMissing(t *testing.T) {
	var schema map[string]any
	if err := yaml.Unmarshal([]byte(`
properties:
  mode: {type: string, enum: [a, b]}
  rules:
    type: array
    items:
      properties:
        limit: {type: integer}
  labels:
    type: object
    additionalProperties: {type: string}
`), &schema); err != nil {
		t.Fatal(err)
	}
	set := Set{}
	set.Add(map[string]any{"mode": "a", "rules": []any{map[string]any{}}, "labels": map[string]any{"team": "x"}})
	got := set.Missing(Items(schema))
	want := []Item{{Path: "mode", Value: "b", Enum: "b"}, {Path: "rules[].limit"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("missing: %v, want %v", got, want)
	}
}

// An empty name or id of a reference names no object, so it is no presence item. Absent still is.
func TestPresenceItemsLeaveOutAnEmptyReference(t *testing.T) {
	var schema map[string]any
	if err := yaml.Unmarshal([]byte(`
properties:
  title: {type: string}
  alertRef:
    type: object
    properties:
      backendRef:
        type: object
        properties:
          name: {type: string}
`), &schema); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, item := range PresenceItems(schema) {
		got = append(got, item.String())
	}
	want := []string{
		"alertRef = (absent)",
		"alertRef.backendRef = (absent)",
		"alertRef.backendRef.name = (absent)",
		"title = (absent)",
		"title = (zero)",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("items:\n%v\nwant\n%v", got, want)
	}
}
