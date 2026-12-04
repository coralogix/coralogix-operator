package generator

import (
	"reflect"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// armValuesContract has a oneOf arm with a requires knob, and a plain string field with one. Only the
// arm states a value of the discriminator. The plain field is a field rule: the API takes the text
// only next to one value of the enum.
const armValuesContract = `openapi: 3.1.0
info: {title: test, version: "1"}
paths: {}
components:
  schemas:
    Thing:
      type: object
      properties:
        kind:
          type: string
          enum: [KIND_UNSPECIFIED, KIND_A, KIND_TEXT]
        armA:
          allOf:
            - $ref: '#/components/schemas/ArmA'
          x-coralogix-iac:
            requires:
              - field: kind
                equals: KIND_A
        text:
          type: string
          x-coralogix-iac:
            requires:
              - field: kind
                equals: KIND_TEXT
      oneOf:
        - required: [armA]
          type: object
    ArmA:
      type: object
      properties:
        name: {type: string}
`

func TestArmValuesOfCountsOnlyOneOfArms(t *testing.T) {
	t.Parallel()
	doc, err := model.Load([]byte(armValuesContract))
	if err != nil {
		t.Fatal(err)
	}
	got := armValuesOf(doc, "Thing")
	want := map[string]map[string]map[string]string{"Thing": {"kind": {"armA": "KIND_A"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("armValuesOf() = %v, want %v (the plain text field states no arm value)", got, want)
	}
}
