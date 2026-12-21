package generator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// The final check of the e2e specs. The pass of the rule knobs (iacrules.go) makes the specs in one
// pass and promises nothing. This check reads every spec that a test sends: the full spec, the
// minimal spec after the minimal lines of e2e.yaml, and every copy of every coverage step. In each
// object it checks that each oneOf has a valid number of arms and that each rule knob holds. It
// reads the values of e2e.yaml as objects too. A broken rule fails the run with E2E_INVALID, and the
// message names the field, the spec, and the line of e2e.yaml that fixes it.
//
// A requires rule whose sibling e2e.yaml sets, by a line or in a fixed object, checks only that the
// sibling is in the spec: the file wins over the value of the knob. A conflictsWith rule whose two
// sides e2e.yaml sets by lines is not checked.

// checkSpecs runs the final check on every spec of a kind.
func (v *sampleValues) checkSpecs(root *crType, full, minimal *omap, steps [][]sweepCopy) error {
	type spec struct {
		name    string
		value   *omap
		minimal bool
		when    []string // the paths of the when entries that the spec applies
	}
	specs := []spec{{"the full spec", full, false, nil}, {"the minimal spec", minimal, true, nil}}
	for i, step := range steps {
		for j, c := range step {
			specs = append(specs, spec{fmt.Sprintf("the spec of step %d copy %d", i+1, j+1), c.spec, false, c.lines})
		}
	}
	for _, s := range specs {
		if err := checkGates(v.cov.gates, s.name, s.value); err != nil {
			return err
		}
		g := v.gate(s.name, s.minimal, s.when)
		if err := g.object(root, v.asSent(s.value), ""); err != nil {
			return err
		}
	}
	return nil
}

// asSent returns a spec as the generated test sends it: the substitutions of e2e.yaml replace text in
// each string, in the order of their keys, and the test then sets the names of the run. A value that
// the test makes at run time (@{run}, @{uuid}, @{env.NAME}) stays as its placeholder, which equals no
// value of a knob.
func (v *sampleValues) asSent(spec *omap) any {
	var out any = spec
	if len(v.file.Substitutions) != 0 {
		out = substituted(spec, v.file.Substitutions, sortedKeys(v.file.Substitutions))
	}
	sent, ok := out.(*omap)
	if !ok {
		return out
	}
	return v.names.apply(sent)
}

// substituted returns a copy of value with each substitution applied to every string in it. It keeps
// the kind of each object: an object of e2e.yaml stays one.
func substituted(value any, subs map[string]string, order []string) any {
	switch x := value.(type) {
	case string:
		for _, from := range order {
			x = strings.ReplaceAll(x, from, subs[from])
		}
		return x
	case *omap:
		if x == nil {
			return x
		}
		out := &omap{}
		for _, key := range x.keys {
			out.set(key, substituted(x.values[key], subs, order))
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for key, item := range x {
			out[key] = substituted(item, subs, order)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = substituted(item, subs, order)
		}
		return out
	}
	return value
}

// gate returns the check of one spec. The file does not win at a path that the test sets at run time.
func (v *sampleValues) gate(name string, minimal bool, when []string) *specGate {
	g := &specGate{file: v.file, cov: v.cov, name: name, minimal: minimal, lines: v.fileLines(minimal, when), runTime: map[string]bool{}}
	if v.names != nil {
		g.runTime[v.names.path()] = true
		delete(g.lines, v.names.path())
	}
	return g
}

// fileLines returns the CR paths that e2e.yaml sets in one spec: values, the paths of the when
// entries that the spec applies (only a sweep copy applies one), and, for the minimal spec, the
// minimal lines.
func (v *sampleValues) fileLines(minimal bool, when []string) map[string]bool {
	lines := map[string]bool{}
	for path := range v.file.Values {
		lines[path] = true
	}
	for _, path := range when {
		lines[path] = true
	}
	if minimal {
		for path := range v.file.Minimal {
			lines[path] = true
		}
	}
	return lines
}

// specGate checks one spec.
type specGate struct {
	file    *e2eFile
	cov     *coverage
	name    string // the spec, as a message names it
	minimal bool
	lines   map[string]bool
	changed string          // the CR path that the update step changes: e2e.yaml does not win there
	runTime map[string]bool // the CR paths that the test sets to a name at run time
}

// fileWins says that a value of e2e.yaml at the path stays in the request that the test sends.
func (g *specGate) fileWins(path string) bool {
	return path != g.changed && !g.runTime[path]
}

// covered says that e2e.yaml sets the value at the path, or a value below it.
func (g *specGate) covered(path string) bool {
	if g.lines[path] {
		return true
	}
	for line := range g.lines {
		if strings.HasPrefix(line, path+".") {
			return true
		}
	}
	return false
}

// place is a CR object in a spec: its type, its fields, its CR path prefix, and whether it is an
// object of e2e.yaml (each value in it is a value of the file).
type place struct {
	t      *crType
	obj    map[string]any
	prefix string
	fixed  bool
}

func newPlace(t *crType, value any, prefix string) place {
	obj, _ := specFields(value)
	_, fixed := value.(map[string]any)
	return place{t: t, obj: obj, prefix: prefix, fixed: fixed}
}

// family returns the CR objects that hold the fields of one API object: the object and each group
// that a groups line makes in it. A rule knob names a sibling of the API object, which a groups line
// can put in another object of the family. The pass reads a sibling only in the same object, so the
// check finds it, and e2e.yaml holds the rule with a line.
func family(p place) []place {
	out := []place{p}
	for _, f := range p.t.Fields {
		if f.group && f.object != nil {
			out = append(out, newPlace(f.object, p.obj[f.JSON], p.prefix+f.JSON+"."))
		}
	}
	return out
}

// sibling finds the CR field of the API property name for a rule of a field in p: in p, or in another
// object of its family. A field that the CR leaves out (skip, requestValueBy) is in none: the request
// conversion owns its value.
func sibling(p place, fam []place, name string) (*crField, place) {
	if s := knobSibling(p.t, name); s != nil {
		return s, p
	}
	for _, m := range fam {
		if s := knobSibling(m.t, name); s != nil && m.t != p.t {
			return s, m
		}
	}
	return nil, p
}

// object checks the value of an object of type t at the CR path prefix ("" or ending in a dot).
func (g *specGate) object(t *crType, value any, prefix string) error {
	return g.objectIn(t, value, prefix, nil)
}

// objectIn checks an object. fam is the family of its API object when the object is a group, and nil
// otherwise.
func (g *specGate) objectIn(t *crType, value any, prefix string, fam []place) error {
	obj, ok := specFields(value)
	if !ok {
		return nil
	}
	here := newPlace(t, value, prefix)
	fixed := here.fixed
	if fam == nil {
		fam = family(here)
	}
	for _, group := range t.groups {
		var set []string
		for _, arm := range group.Arms {
			if armIsSet(t, obj, arm) {
				set = append(set, armJSON(t, arm))
			}
		}
		if len(set) > 1 || (len(set) == 0 && !group.AllowNone) {
			return g.armError(prefix, group, set)
		}
		if err := g.skippedArm(t, group, obj, fixed, prefix); err != nil {
			return err
		}
	}
	for _, f := range t.Fields {
		x, ok := present(obj, f.JSON)
		if !ok {
			if secretSet(f, obj) {
				// The conversion reads the Secret and sends the field: its rules apply.
				if err := g.rules(here, fam, f, nil); err != nil {
					return err
				}
			}
			continue
		}
		if err := g.rules(here, fam, f, x); err != nil {
			return err
		}
		if err := g.untestableSent(f, x, prefix+f.JSON, fixed); err != nil {
			return err
		}
		if f.object == nil {
			continue
		}
		child := prefix + f.JSON + "."
		switch {
		case f.group:
			if err := g.objectIn(f.object, x, child, fam); err != nil {
				return err
			}
		case f.typ != nil && (f.typ.Kind == model.List || f.typ.Kind == model.Set):
			items, _ := x.([]any)
			for _, item := range items {
				if err := g.object(f.object, item, child); err != nil {
					return err
				}
			}
		case f.typ != nil && f.typ.Kind == model.Map:
			entries, _ := specFields(x)
			for _, key := range sortedKeys(entries) {
				if err := g.object(f.object, entries[key], child); err != nil {
					return err
				}
			}
		default:
			if err := g.object(f.object, x, child); err != nil {
				return err
			}
		}
	}
	return nil
}

// specFields returns the fields of an object value: a made-up object, or an object of e2e.yaml.
func specFields(value any) (map[string]any, bool) {
	switch x := value.(type) {
	case *omap:
		if x == nil {
			return map[string]any{}, true
		}
		return x.values, true
	case map[string]any:
		return x, true
	}
	return nil, false
}

// present returns the value of a field of an object. A field that is null is absent: the request
// leaves it out, so e2e.yaml cannot meet a rule with a null value.
func present(obj map[string]any, key string) (any, bool) {
	x, ok := obj[key]
	return x, ok && x != nil
}

// armIsSet says that the object sets the arm: its field, or the Secret reference that stands for it.
func armIsSet(t *crType, obj map[string]any, arm string) bool {
	for _, f := range t.Fields {
		if f.API == arm {
			return fieldSet(f, obj)
		}
	}
	_, ok := present(obj, arm)
	return ok
}

// fieldSet says that the object sets the field f: its value, or the Secret reference that stands for it.
func fieldSet(f *crField, obj map[string]any) bool {
	_, ok := present(obj, f.JSON)
	return ok || secretSet(f, obj)
}

// secretSet says that the object gives the value of f from a Secret.
func secretSet(f *crField, obj map[string]any) bool {
	if f.secret != nil {
		if _, ok := present(obj, f.secret.sibling); ok {
			return true
		}
	}
	if f.secretRef != "" {
		if _, ok := present(obj, f.secretRef); ok {
			return true
		}
	}
	return false
}

// rules checks the rule knobs of the field f, which the object p sets to x. fam is the family of the
// API object of p.
func (g *specGate) rules(p place, fam []place, f *crField, x any) error {
	if f.iac == nil {
		return nil
	}
	path := p.prefix + f.JSON
	for _, r := range f.iac.Requires {
		if err := g.requires(p, fam, f, "the requires knob of "+path, r); err != nil {
			return err
		}
	}
	for _, name := range f.iac.ConflictsWith {
		other, at := sibling(p, fam, name)
		if other == nil || other == f {
			continue
		}
		otherPath := at.prefix + other.JSON
		if !fieldSet(other, at.obj) || (g.covered(path) && g.covered(otherPath)) {
			continue
		}
		line, fix := g.fixLine(otherPath)
		if g.changed == "" {
			fix = fmt.Sprintf("set only one of them: remove one from %s, or add one to omit", e2eFileName)
		}
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":" + line,
			msg: fmt.Sprintf("%s sets %s and %s, and the conflictsWith knob of %s refuses them together; %s",
				g.name, path, otherPath, path, fix)}
	}
	if f.enum == nil {
		return nil
	}
	for _, name := range literalStrings(x) {
		api, ok := enumAPI(f, name)
		if !ok {
			continue
		}
		for _, entry := range f.iac.ValueRequires {
			if entry.Value != api {
				continue
			}
			for _, r := range entry.Requires {
				if err := g.requires(p, fam, f, fmt.Sprintf("the valueRequires knob of %s for the value %s", path, api), r); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// requires checks one requirement: the sibling is in the object, with a value that the rule allows.
func (g *specGate) requires(p place, fam []place, f *crField, knob string, r model.IaCRequires) error {
	s, at := sibling(p, fam, r.Field)
	if s == nil || s == f {
		return nil
	}
	target := at.prefix + s.JSON
	x, ok := present(at.obj, s.JSON)
	if !ok && secretSet(s, at.obj) {
		// e2e.yaml gives the value from a Secret: the conversion reads it and sends it, and the file
		// wins over the value of the knob.
		return nil
	}
	allowed := allowedValues(r)
	if ok && (allowed == nil || (at.fixed && g.fileWins(target)) || g.covered(target) || valueAllowed(s, x, allowed)) {
		return nil
	}
	want := "must be set"
	switch {
	case !ok:
	case len(allowed) == 1:
		want = "must be " + knobText(allowed[0])
	default:
		texts := make([]string, len(allowed))
		for i, a := range allowed {
			texts[i] = knobText(a)
		}
		want = "must be one of " + strings.Join(texts, ", ")
	}
	line, fix := g.fixLine(target)
	if g.minimal && !s.Optional && at.prefix == "" {
		// minimal names only optional fields: a required one takes a value line.
		line, fix = "values."+target, fmt.Sprintf("set %s in %s values", target, e2eFileName)
	}
	return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":" + line,
		msg: fmt.Sprintf("%s breaks %s: %s %s; %s", g.name, knob, target, want, fix)}
}

// valueAllowed says that the value x of s is one of the API values of a rule, compared in the CR
// form of s: 2 and 2.0 of an integer are equal, and object keys compare in any order.
func valueAllowed(s *crField, x any, allowed []any) bool {
	if s.enum != nil && s.typ.Kind == model.Enum {
		name, _ := x.(string)
		api, ok := enumAPI(s, name)
		return ok && slices.Contains(allowed, any(api))
	}
	got, ok := canonicalJSON(x)
	if !ok {
		return false
	}
	for _, a := range allowed {
		value, problem := knobLiteral(s, a)
		if problem != "" {
			continue
		}
		if want, ok := canonicalJSON(value); ok && want == got {
			return true
		}
	}
	return false
}

// canonicalJSON writes a value as JSON with sorted object keys and exact numbers.
func canonicalJSON(value any) (string, bool) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", false
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var plain any
	if err := dec.Decode(&plain); err != nil {
		return "", false
	}
	data, err = json.Marshal(plain)
	return string(data), err == nil
}

func knobText(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(data)
}

// fixLine returns the line of e2e.yaml that fixes the value at the target path, and how. A fixed
// object of e2e.yaml above the path takes the value; otherwise a line of its own does.
func (g *specGate) fixLine(target string) (line, fix string) {
	if g.runTime[target] {
		return "values", fmt.Sprintf("the test sets %s to the name of the CR at run time, so no line of %s holds the rule; the generated test cannot run this rule", target, e2eFileName)
	}
	if g.changed != "" {
		return "update", fmt.Sprintf("set update in %s to change another field or to an allowed value, or skip the step", e2eFileName)
	}
	segments := strings.Split(target, ".")
	for i := len(segments) - 1; i >= 1; i-- {
		above, rest := strings.Join(segments[:i], "."), strings.Join(segments[i:], ".")
		if _, ok := g.file.Values[above]; ok {
			return "values." + above, fmt.Sprintf("add %s to the value of %s in %s values", rest, above, e2eFileName)
		}
		if _, ok := g.file.Minimal[above]; ok && g.minimal {
			return "minimal." + above, fmt.Sprintf("add %s to the value of %s in %s minimal", rest, above, e2eFileName)
		}
		if g.lines[above] && !g.minimal {
			if _, ok := g.file.Values[above]; !ok {
				return "when", fmt.Sprintf("add %s to each when entry that sets %s", rest, above)
			}
		}
	}
	if g.minimal {
		if len(segments) == 1 {
			return "minimal." + target, fmt.Sprintf("add %s to %s minimal", target, e2eFileName)
		}
		return "minimal." + segments[0], fmt.Sprintf("set %s in %s minimal, with %s", segments[0], e2eFileName, target)
	}
	return "values." + target, fmt.Sprintf("set %s in %s values", target, e2eFileName)
}

// skippedArm refuses an arm that skipChoices skips, unless e2e.yaml sets the arm (by a line or in a
// fixed object), or the group needs an arm and skips every arm (the generator then sends the first).
func (g *specGate) skippedArm(t *crType, group model.OneOfGroup, obj map[string]any, fixed bool, prefix string) error {
	if fixed {
		return nil
	}
	allSkipped := true
	for _, arm := range group.Arms {
		allSkipped = allSkipped && g.cov.skipped[coverageKey{"arm", g.cov.owner[t], arm}]
	}
	if allSkipped && !group.AllowNone {
		return nil
	}
	for _, arm := range group.Arms {
		path := prefix + armJSON(t, arm)
		if !armIsSet(t, obj, arm) || !g.cov.skipped[coverageKey{"arm", g.cov.owner[t], arm}] || g.covered(path) {
			continue
		}
		line, _ := g.fixLine(path)
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":" + line,
			msg: fmt.Sprintf("%s sends the oneOf arm %s, which %s skips (skipChoices); the pass never sends a skipped arm: set another arm in %s values, or remove the skip",
				g.name, path, e2eFileName, e2eFileName)}
	}
	return nil
}

func (g *specGate) armError(prefix string, group model.OneOfGroup, set []string) error {
	at := pathLabel(prefix)
	need := "exactly one"
	if group.AllowNone {
		need = "at most one"
	}
	line := "values"
	if prefix != "" || g.changed != "" {
		line, _ = g.fixLine(strings.TrimSuffix(prefix, "."))
	}
	return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":" + line,
		msg: fmt.Sprintf("%s sets %d arms of the oneOf in %s (%s), and the oneOf takes %s; set the arm in %s",
			g.name, len(set), at, strings.Join(set, ", "), need, e2eFileName)}
}

// updateChange is the change that the update step makes to the full spec: the field, its path (object
// keys, and the index 0 of a list item), and the new value. A value that holds the name of the CR is
// known only at run time (known is false).
type updateChange struct {
	field *crField
	at    []any
	next  any
	known bool
}

// runTimeValue stands for a value that the update step makes at run time. It equals no value of a
// knob.
const runTimeValue = "@{run}"

// checkUpdate runs the final check on the update spec: the full spec with the change of the update
// step. The update step changes a value that e2e.yaml may set, so the check does not let the file win
// at the changed path. A broken rule fails at e2e.yaml:update.
func (v *sampleValues) checkUpdate(root *crType, full *omap, change *updateChange) error {
	if change == nil {
		return nil
	}
	next := change.next
	if !change.known {
		next = runTimeValue
	}
	sent, _ := v.asSent(full).(*omap)
	spec, ok := withChange(sent, change.at, next)
	if !ok {
		return nil
	}
	var keys []string
	for _, step := range change.at {
		if key, ok := step.(string); ok {
			keys = append(keys, key)
		}
	}
	changed := strings.Join(keys, ".")
	g := v.gate("the update spec", false, nil)
	g.changed = changed
	delete(g.lines, changed)
	return g.object(root, spec, "")
}

// withChange returns a copy of value with next at the path. It copies only the objects and lists on
// the path, and keeps the kind of each object: an object of e2e.yaml stays one. It fails when the
// value has no object or item on the path.
func withChange(value any, at []any, next any) (any, bool) {
	if len(at) == 0 {
		return next, true
	}
	switch step := at[0].(type) {
	case string:
		var inner any
		switch x := value.(type) {
		case *omap:
			if x == nil {
				return nil, false
			}
			inner = x.get(step)
		case map[string]any:
			inner = x[step]
		default:
			return nil, false
		}
		changed, ok := withChange(inner, at[1:], next)
		if !ok {
			return nil, false
		}
		switch x := value.(type) {
		case *omap:
			out := &omap{}
			for _, key := range x.keys {
				out.set(key, x.values[key])
			}
			return out.set(step, changed), true
		case map[string]any:
			out := make(map[string]any, len(x)+1)
			for key, item := range x {
				out[key] = item
			}
			out[step] = changed
			return out, true
		}
	case int:
		items, ok := value.([]any)
		if !ok || step >= len(items) {
			return nil, false
		}
		changed, ok := withChange(items[step], at[1:], next)
		if !ok {
			return nil, false
		}
		out := slices.Clone(items)
		out[step] = changed
		return out, true
	}
	return nil, false
}

// runTimeName is a field that the generated e2e test sets to a name at run time, after it decodes the
// spec: the name field of the CR, or the name of each item of the list of an overwrite resource, from
// the item from on.
type runTimeName struct {
	list string   // the list of an overwrite resource; "" for the name field of the CR
	from int      // the first item whose name the test sets
	at   []string // the keys of the field in the spec, or in an item of the list
}

// runTimeNames finds the field whose value the generated e2e test of the kind replaces with a name,
// as the templates do: nil when the test sets none.
func runTimeNames(d *kindData, full *omap) *runTimeName {
	if !d.Overwrite {
		for _, candidate := range updateCandidates(d.Spec, full) {
			if candidate.field.API == "name" && candidate.field.typ.Kind == model.String {
				return &runTimeName{at: strings.Split(candidate.jsonPath, ".")}
			}
		}
		return nil
	}
	var lists []*crField
	for _, f := range d.Spec.Fields {
		if f.object != nil && strings.HasPrefix(f.GoType, "[]") && (d.ServerOwned == nil || f.API == d.ServerOwned.ListAPI) {
			lists = append(lists, f)
		}
	}
	if len(lists) != 1 {
		return nil // the e2e step refuses the kind
	}
	for _, f := range lists[0].object.Fields {
		if f.API == "name" && f.typ.Kind == model.String && f.joinedBy == "" {
			n := &runTimeName{list: lists[0].JSON, at: []string{f.JSON}}
			if d.ServerOwned != nil {
				n.from = 1 // the test keeps the name of the first item, which the API may not let it change
			}
			return n
		}
	}
	return nil
}

// path is the CR path of the name, without an index.
func (n *runTimeName) path() string {
	if n.list != "" {
		return n.list + "." + strings.Join(n.at, ".")
	}
	return strings.Join(n.at, ".")
}

// apply returns a copy of the spec with runTimeValue at each name that the test sets. The test sets
// the name also when the spec has none.
func (n *runTimeName) apply(spec *omap) any {
	if n == nil {
		return spec
	}
	keys := func(at ...any) []any {
		for _, key := range n.at {
			at = append(at, key)
		}
		return at
	}
	if n.list == "" {
		if out, ok := withChange(spec, keys(), runTimeValue); ok {
			return out
		}
		return spec
	}
	var out any = spec
	items, _ := spec.get(n.list).([]any)
	for i := n.from; i < len(items); i++ {
		if changed, ok := withChange(out, keys(n.list, i), runTimeValue); ok {
			out = changed
		}
	}
	return out
}
