package generator

import (
	"fmt"
	"slices"
	"strings"
)

// The untestable knob: a valueRequires entry of the contract with untestable states that no test can
// use one value of an enum field, and why. The value then counts as covered, as a skipValues line of
// e2e.yaml does, and no spec sends it. e2e.yaml wins over the knob: a when entry that names the value
// sends it, and a values line can set it.

// untestableReason returns the reason of the untestable knob of f for the API value, "" when the
// value is testable.
func untestableReason(f *crField, api string) string {
	if f.iac == nil {
		return ""
	}
	for _, entry := range f.iac.ValueRequires {
		if entry.Value == api && entry.Untestable != "" {
			return entry.Untestable
		}
	}
	return ""
}

// untestableValue says that f has the untestable knob for the value.
func untestableValue(f *crField, value enumValue) bool {
	return untestableReason(f, value.sent()) != ""
}

// skipsUntestable says that the knob of f keeps the value out of the specs. A when entry that names
// the value wins: e2e.yaml then says how to test it, so any spec can send it.
func (c *coverage) skipsUntestable(f *crField, value enumValue) bool {
	return untestableValue(f, value) && (c == nil || !c.whenNamed[coverageKey{"enum", f.enum.schema, value.sent()}])
}

// readUntestable marks the values that the untestable knob skips. A value is skipped when every field
// of its enum has the knob for it and no when entry names it. A field whose every value is untestable
// or skipped, which e2e.yaml does not set, fails with E2E_INVALID: no spec could set it. It runs after
// parseWhen and before checkWhenCoverage.
func (c *coverage) readUntestable(root *crType, file *e2eFile) error {
	c.whenNamed = map[coverageKey]bool{}
	for _, entry := range c.whens {
		for _, choice := range entry.choices {
			for _, option := range choice.options {
				c.whenNamed[option.key] = true
			}
		}
	}
	reasons := map[coverageKey]string{}
	testable := map[coverageKey]bool{}
	var fields []untestableField
	c.walkEnums(root, "", map[*crType]bool{}, func(f *crField, path string) {
		knob := false
		for _, value := range f.enum.Values {
			key := coverageKey{"enum", f.enum.schema, value.sent()}
			if reason := untestableReason(f, value.sent()); reason != "" {
				knob = true
				if reasons[key] == "" {
					reasons[key] = reason
				}
			} else {
				testable[key] = true
			}
		}
		if knob {
			fields = append(fields, untestableField{f, path})
		}
	})
	c.untestable = map[coverageKey]string{}
	for _, key := range c.universe {
		if reasons[key] != "" && !testable[key] && !c.whenNamed[key] && !c.skipped[key] && c.live[key] {
			c.skipped[key] = true
			c.untestable[key] = reasons[key]
		}
	}
	for _, uf := range fields {
		if !setByFile(file, uf.path) && !c.coupled[uf.path] && !slices.ContainsFunc(uf.f.enum.Values, func(value enumValue) bool {
			return !c.skipped[coverageKey{"enum", uf.f.enum.schema, value.sent()}] && !c.skipsUntestable(uf.f, value)
		}) {
			return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + uf.path,
				msg: fmt.Sprintf("every value of %s is untestable (the valueRequires knob of the contract) or skipped, so no spec can set it: set the value in %s values, or give one value a requires entry in the contract instead of untestable", uf.path, e2eFileName)}
		}
	}
	return nil
}

type untestableField struct {
	f    *crField
	path string
}

// walkEnums calls fn for each enum field that a test can reach. It does not enter a skipped arm, as
// markLive does not. A struct that two CR paths share is visited once, at its first path.
func (c *coverage) walkEnums(t *crType, prefix string, seen map[*crType]bool, fn func(f *crField, path string)) {
	if seen[t] {
		return
	}
	seen[t] = true
	cut := map[string]bool{}
	for _, g := range t.groups {
		for _, arm := range g.Arms {
			cut[arm] = c.skipped[coverageKey{"arm", c.owner[t], arm}]
		}
	}
	for _, f := range t.Fields {
		if f.synthetic || cut[f.API] {
			continue
		}
		if f.enum != nil {
			fn(f, prefix+f.JSON)
		}
		if f.object != nil {
			c.walkEnums(f.object, prefix+f.JSON+".", seen, fn)
		}
	}
}

// setByFile says that e2e.yaml sets or omits the field at the CR path in every spec: a values line at
// the path, above it, or below it, or an omit line.
func setByFile(file *e2eFile, path string) bool {
	if slices.Contains(file.Omit, path) {
		return true
	}
	for line := range file.Values {
		if line == path || strings.HasPrefix(path, line+".") || strings.HasPrefix(line, path+".") {
			return true
		}
	}
	return false
}

// untestableReport lists the values that the untestable knob skips, each with the reason of the
// contract, in contract order. A value that e2e.yaml skips (skipValues) or sends (values) is not
// listed: the line wins.
func (c *coverage) untestableReport() []string {
	var out []string
	for _, key := range c.universe {
		if reason := c.untestable[key]; reason != "" && !c.covered[key] {
			out = append(out, fmt.Sprintf("%s: %s", c.label[key], strings.Join(strings.Fields(reason), " ")))
		}
	}
	return out
}

// untestableSent refuses a spec that sends a value that the untestable knob of f skips, unless
// e2e.yaml sets it (by a line or in a fixed object) or a when entry names it.
func (g *specGate) untestableSent(f *crField, x any, path string, fixed bool) error {
	if f.enum == nil || f.iac == nil || fixed || g.covered(path) {
		return nil
	}
	names := literalStrings(x)
	for _, value := range f.enum.Values {
		if !slices.Contains(names, value.Name) || !g.cov.skipsUntestable(f, value) {
			continue
		}
		line, _ := g.fixLine(path)
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":" + line,
			msg: fmt.Sprintf("%s sends the value %s at %s, which the contract marks untestable (valueRequires: %s); the pass never sends it: set another value in %s values, or add a when entry for the value",
				g.name, value.Name, path, untestableReason(f, value.sent()), e2eFileName)}
	}
	return nil
}
