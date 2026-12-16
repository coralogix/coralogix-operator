package generator

import (
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"go.yaml.in/yaml/v4"
)

// A property of the contract can state a valid test value in plain OpenAPI: `examples` (a list) or
// `example`. A property that has none takes the ones of its `items`. The e2e specs read it as the
// x-coralogix-iac `examples` knob, as the Terraform generator does, and the knob wins when both exist.
// An example that is an object, or an array that holds one, is left out: no value is made from it.

// plainExamples returns the plain examples of the properties of the component schemas, keyed
// "<component>.<property>". The value is a list of JSON values, in order, as the knob holds them.
// A property that takes its examples from its `items` holds one list of them, so a list field takes
// one element, as the Terraform generator does.
func plainExamples(doc docType) map[string][]any {
	if doc == nil || doc.Components == nil || doc.Components.Schemas == nil {
		return nil
	}
	out := map[string][]any{}
	for name, proxy := range doc.Components.Schemas.FromOldest() {
		schema := proxy.Schema()
		if schema == nil || schema.Properties == nil {
			continue
		}
		for prop, propProxy := range schema.Properties.FromOldest() {
			p := propProxy.Schema()
			if p == nil {
				continue
			}
			if values := examplesOf(p.Examples, p.Example); len(values) != 0 {
				out[name+"."+prop] = values
				continue
			}
			if p.Items != nil && p.Items.IsA() && p.Items.A != nil {
				if item := p.Items.A.Schema(); item != nil {
					if values := examplesOf(item.Examples, item.Example); len(values) != 0 {
						out[name+"."+prop] = []any{[]any{values[0]}}
					}
				}
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// examplesOf decodes the examples of one schema. It returns nil when any of them is an object or
// holds one.
func examplesOf(list []*yaml.Node, one *yaml.Node) []any {
	nodes := list
	if len(nodes) == 0 && one != nil {
		nodes = []*yaml.Node{one}
	}
	var out []any
	for _, n := range nodes {
		var v any
		if err := n.Decode(&v); err != nil || !plainScalarOrList(v) {
			return nil
		}
		out = append(out, v)
	}
	return out
}

func plainScalarOrList(v any) bool {
	switch x := v.(type) {
	case map[string]any, map[any]any, nil:
		return false
	case []any:
		for _, item := range x {
			if _, isList := item.([]any); isList || !plainScalarOrList(item) {
				return false
			}
		}
	}
	return true
}

// plainExample gives the field the plain example of the contract when the field has no
// x-coralogix-iac examples. The components are those of the parent object in the resource
// response, the Create request, and the Update request, in that order.
func (b *builder) plainExample(f *crField, components []string, name string) {
	if f.iac != nil && len(f.iac.Examples) != 0 {
		return
	}
	for _, c := range components {
		values, ok := b.plain[c+"."+name]
		if c == "" || !ok {
			continue
		}
		hints := model.IaCHints{}
		if f.iac != nil {
			hints = *f.iac
		}
		hints.Examples = make([]any, 0, len(values))
		for _, v := range values {
			if _, isList := v.([]any); !isList && f.typ != nil && (f.typ.Kind == model.List || f.typ.Kind == model.Set) {
				v = []any{v}
			}
			hints.Examples = append(hints.Examples, v)
		}
		f.iac = &hints
		return
	}
}
