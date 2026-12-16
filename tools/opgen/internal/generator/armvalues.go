package generator

import (
	"fmt"
	"maps"
	"slices"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// knobExtension is the extension that the OpenAPI fork writes from the knobs of a proto field.
const knobExtension = "x-coralogix-iac"

// deriveArmValues reads the value that each oneOf arm of the contract states for a discriminator
// string, and fills the lines that a kind would otherwise write by hand: requestValueBy on the
// discriminator, and requireOne on an arm. The API owner states it with a knob on the arm field,
//
//	requires: [{field: accessType, equals: permanent}]
//
// which says that the API needs accessType to be "permanent" when the arm is set. The value of an
// arm that has no knob is not derived, so a new arm without one still stops the run
// (requestValueBy needs every arm), and the contract owner adds the knob with the arm.
//
// A line that the file states wins, and one that contradicts a knob is an error. The returned file is
// a copy: the file of the kind is shared by every run that reads it. A file of a new kind, and a
// contract with no such knob, come back unchanged.
func deriveArmValues(doc docType, entry kindEntry, file *overrides.File) (*overrides.File, error) {
	if file == nil || file.Mode != overrides.ModeExisting || doc.Components == nil || doc.Components.Schemas == nil {
		return file, nil
	}
	derived := armValuesOf(doc, entry.Resource)
	if len(derived) == 0 {
		return file, nil
	}
	if file == nil {
		file = &overrides.File{Resource: entry.Resource, Mode: overrides.ModeNew}
	}
	out := *file
	out.Types = maps.Clone(file.Types)
	if out.Types == nil {
		out.Types = map[string]overrides.Type{}
	}
	changed := false
	for _, component := range slices.Sorted(maps.Keys(derived)) {
		for _, discriminator := range slices.Sorted(maps.Keys(derived[component])) {
			arms := derived[component][discriminator]
			typ := out.Types[component]
			typ.Fields = maps.Clone(typ.Fields)
			if typ.Fields == nil {
				typ.Fields = map[string]overrides.Field{}
			}
			line := typ.Fields[discriminator]
			if len(line.RequestValueBy) != 0 {
				for _, arm := range slices.Sorted(maps.Keys(arms)) {
					if want, ok := line.RequestValueBy[arm]; ok && want != arms[arm] {
						return nil, &shapeError{code: codeOverrideInvalid, path: overrides.FileName + ":types." + component + ".fields." + discriminator + ".requestValueBy." + arm,
							msg: fmt.Sprintf("the line says %q, and the contract says %q (a requires knob on the arm)", want, arms[arm])}
					}
				}
				continue // the line states it, and the knobs agree
			}
			line.RequestValueBy = maps.Clone(arms)
			typ.Fields[discriminator] = line
			// A discriminator that is sent from the arm needs an arm: an object with no arm cannot say
			// its value. The line goes on the first arm, unless an arm has it already.
			names := slices.Sorted(maps.Keys(arms))
			if !slices.ContainsFunc(names, func(name string) bool { return typ.Fields[name].RequireOne }) {
				first := typ.Fields[names[0]]
				first.RequireOne = true
				typ.Fields[names[0]] = first
			}
			out.Types[component] = typ
			// The CR hides the discriminator and sends the value of the arm, so it is never empty.
			for _, request := range []string{"create", "update"} {
				out.RequiredMayBeEmpty = append(slices.Clone(out.RequiredMayBeEmpty), overrides.EmptyAccepted{
					Path: request + "." + discriminator, Derived: true,
					Reason: "the value comes from the arm that the CR sets (a requires knob of the contract)",
				})
			}
			changed = true
		}
	}
	if !changed {
		return file, nil
	}
	return &out, nil
}

// armValuesOf returns, for each component that the resource reaches, each discriminator string that
// the arms name, and the value that each arm states for it: component, then discriminator, then arm.
// A component has a discriminator when at least one of its oneOf arms has a requires knob whose
// equals is a string and whose field is a string property of the same component. A requires knob on
// a property that no oneOf entry names is a plain field rule, such as a text that the API takes only
// next to one value of an enum, and states no arm value.
func armValuesOf(doc docType, resource string) map[string]map[string]map[string]string {
	out := map[string]map[string]map[string]string{}
	seen := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		proxy := doc.Components.Schemas.GetOrZero(name)
		if proxy == nil || proxy.Schema() == nil || proxy.Schema().Properties == nil {
			return
		}
		schema := proxy.Schema()
		arms := oneOfArms(schema)
		for property, child := range schema.Properties.FromOldest() {
			for _, requirement := range knobRequirements(child) {
				if !arms[property] {
					continue
				}
				target := schema.Properties.GetOrZero(requirement.field)
				if target == nil || target.Schema() == nil || !slices.Contains(target.Schema().Type, "string") {
					continue
				}
				if out[name] == nil {
					out[name] = map[string]map[string]string{}
				}
				if out[name][requirement.field] == nil {
					out[name][requirement.field] = map[string]string{}
				}
				out[name][requirement.field][property] = requirement.value
			}
			visit(referenceOf(child))
		}
	}
	visit(resource)
	return out
}

// oneOfArms returns the properties that an entry of the oneOf of a schema requires: the arms.
func oneOfArms(schema *base.Schema) map[string]bool {
	arms := map[string]bool{}
	for _, entry := range schema.OneOf {
		if entry == nil || entry.Schema() == nil {
			continue
		}
		for _, name := range entry.Schema().Required {
			arms[name] = true
		}
	}
	return arms
}

// knobRequirement is one requires entry of a knob: the sibling field and the string it must equal.
type knobRequirement struct{ field, value string }

// knobRequirements reads the requires entries with a string equals of the knob of a property.
func knobRequirements(proxy *base.SchemaProxy) []knobRequirement {
	if proxy == nil || proxy.Schema() == nil || proxy.Schema().Extensions == nil {
		return nil
	}
	node := proxy.Schema().Extensions.GetOrZero(knobExtension)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	var out []knobRequirement
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value != "requires" || node.Content[i+1].Kind != yaml.SequenceNode {
			continue
		}
		for _, item := range node.Content[i+1].Content {
			if item.Kind != yaml.MappingNode {
				continue
			}
			var field, value string
			var hasValue bool
			for j := 0; j+1 < len(item.Content); j += 2 {
				switch item.Content[j].Value {
				case "field":
					field = item.Content[j+1].Value
				case "equals":
					if item.Content[j+1].Kind == yaml.ScalarNode {
						value, hasValue = item.Content[j+1].Value, true
					}
				}
			}
			if field != "" && hasValue && value != "" {
				out = append(out, knobRequirement{field, value})
			}
		}
	}
	return out
}

// referenceOf is the component that a property holds: a direct reference, one inside an allOf of one
// item (how the contract writes a property that has attributes beside its reference), the item of
// an array, or the value of a map (additionalProperties). The forms nest: a map of lists of a
// component reaches the component.
func referenceOf(proxy *base.SchemaProxy) string {
	if proxy == nil {
		return ""
	}
	if name := componentName(proxy); name != "" {
		return name
	}
	schema := proxy.Schema()
	switch {
	case schema == nil:
		return ""
	case len(schema.AllOf) == 1:
		return referenceOf(schema.AllOf[0])
	case schema.Items != nil && schema.Items.IsA():
		return referenceOf(schema.Items.A)
	case schema.AdditionalProperties != nil && schema.AdditionalProperties.IsA():
		return referenceOf(schema.AdditionalProperties.A)
	}
	return ""
}

// deriveEmptyArms applies the map form to each oneOf arm of the contract whose component has no
// fields: it gives the arm the emptyObject: map line, unless the file states one. A kind that
// states emptyArms: map gets it (an existing kind keeps its released struct arms without the key),
// and so does a new kind, with or without a file, because a struct arm with no fields fails CRD
// admission on Kubernetes 1.28 and older, which the live CI cluster runs. The arm is a struct again as
// soon as its component has a field, with no line to change. The returned file is a copy, and a file
// that gets no arm comes back unchanged.
func deriveEmptyArms(doc docType, entry kindEntry, file *overrides.File) *overrides.File {
	newKind := file == nil || file.Mode == overrides.ModeNew
	if (!newKind && file.EmptyArms != "map") || doc.Components == nil || doc.Components.Schemas == nil {
		return file
	}
	arms := emptyArmsOf(doc, entry.Resource)
	if len(arms) == 0 {
		return file
	}
	if file == nil {
		file = &overrides.File{Resource: entry.Resource, Mode: overrides.ModeNew}
	}
	out := *file
	out.Types = maps.Clone(file.Types)
	if out.Types == nil {
		out.Types = map[string]overrides.Type{}
	}
	for _, component := range slices.Sorted(maps.Keys(arms)) {
		typ := out.Types[component]
		typ.Fields = maps.Clone(typ.Fields)
		if typ.Fields == nil {
			typ.Fields = map[string]overrides.Field{}
		}
		for _, arm := range arms[component] {
			line := typ.Fields[arm]
			if line.EmptyObject == "" {
				line.EmptyObject = "map"
				typ.Fields[arm] = line
			}
		}
		out.Types[component] = typ
	}
	return &out
}

// emptyArmsOf returns, for each component that the resource reaches, its oneOf arms whose component
// is an object with no properties. An arm is a property that a oneOf branch of the component names
// as its one required property.
func emptyArmsOf(doc docType, resource string) map[string][]string {
	out := map[string][]string{}
	seen := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		proxy := doc.Components.Schemas.GetOrZero(name)
		if proxy == nil || proxy.Schema() == nil || proxy.Schema().Properties == nil {
			return
		}
		schema := proxy.Schema()
		for _, branch := range schema.OneOf {
			if branch == nil || branch.Schema() == nil || branch.Schema().Not != nil || len(branch.Schema().Required) != 1 {
				continue
			}
			arm := branch.Schema().Required[0]
			property := schema.Properties.GetOrZero(arm)
			target := doc.Components.Schemas.GetOrZero(referenceOf(property))
			if target == nil || target.Schema() == nil || !slices.Contains(target.Schema().Type, "object") {
				continue
			}
			if props := target.Schema().Properties; props == nil || props.Len() == 0 {
				out[name] = append(out[name], arm)
			}
		}
		for _, child := range schema.Properties.FromOldest() {
			visit(referenceOf(child))
		}
	}
	visit(resource)
	return out
}
