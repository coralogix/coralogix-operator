package generator

import (
	"fmt"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// The rule knobs of the API contract (x-coralogix-iac) name sibling fields of one object:
//
//   - requires: when the field is in a spec, the sibling is too, with the value that the knob names;
//   - conflictsWith: a spec never sets the field and the sibling together;
//   - valueRequires: when an enum field has the value, the siblings are in the spec, as for requires.
//
// The e2e specs apply each knob once, in field order, in one pass, as the Terraform generator does.
// A requires knob follows one step: the requirement of a field that a knob added adds nothing more.
// There is no search. After the pass, the final check (specgate.go) checks every spec, and refuses a
// spec that breaks a rule. A combination that the pass does not make needs a line in e2e.yaml.
//
// A line of e2e.yaml for a field wins over a knob: the pass never changes a value that the file sets.

// knobSibling returns the CR field of t that holds the API property name, nil when the CR has none.
// A knob can name a field that the CR leaves out (skip, requestValueBy): no rule then applies.
func knobSibling(t *crType, name string) *crField {
	for _, f := range t.Fields {
		if f.API == name && !f.synthetic && f.secretOf == nil {
			return f
		}
	}
	return nil
}

// hasRuleKnobs says that a field of t has a requires, conflictsWith, or valueRequires knob.
func hasRuleKnobs(t *crType) bool {
	return slices.ContainsFunc(t.Fields, func(f *crField) bool {
		return f.iac != nil && (len(f.iac.Requires) != 0 || len(f.iac.ConflictsWith) != 0 || len(f.iac.ValueRequires) != 0)
	})
}

// conflictPeers returns, for each field of t in a conflictsWith knob, the fields that it conflicts
// with. A knob names one side, so the pair is symmetric.
func conflictPeers(t *crType) map[*crField][]*crField {
	peers := map[*crField][]*crField{}
	for _, f := range t.Fields {
		if f.iac == nil {
			continue
		}
		for _, name := range f.iac.ConflictsWith {
			other := knobSibling(t, name)
			if other == nil || other == f || slices.Contains(peers[f], other) {
				continue
			}
			peers[f] = append(peers[f], other)
			peers[other] = append(peers[other], f)
		}
	}
	return peers
}

// conflictGroups groups the fields of t that conflict, directly or through another, in field order.
func conflictGroups(t *crType, peers map[*crField][]*crField) [][]*crField {
	seen := map[*crField]bool{}
	var groups [][]*crField
	for _, f := range t.Fields {
		if seen[f] || len(peers[f]) == 0 {
			continue
		}
		member := map[*crField]bool{}
		var walk func(x *crField)
		walk = func(x *crField) {
			if member[x] {
				return
			}
			member[x], seen[x] = true, true
			for _, p := range peers[x] {
				walk(p)
			}
		}
		walk(f)
		var group []*crField
		for _, x := range t.Fields {
			if member[x] {
				group = append(group, x)
			}
		}
		groups = append(groups, group)
	}
	return groups
}

// conflictSides returns the fields of t, at the CR path prefix, whose side of a conflict the coverage
// counts: the fields of a conflict group with no required field and no field that e2e.yaml pins. A
// required field, or a field that e2e.yaml sets in every spec, keeps the other sides out of every
// spec, and an omitted field is in none.
func conflictSides(t *crType, prefix string, pinned func(path string) bool) []*crField {
	var out []*crField
	for _, group := range conflictGroups(t, conflictPeers(t)) {
		if !slices.ContainsFunc(group, func(f *crField) bool { return !f.Optional || (pinned != nil && pinned(prefix+f.JSON)) }) {
			out = append(out, group...)
		}
	}
	return out
}

// pinnedByFile returns a test of the CR paths that e2e.yaml sets in every spec (values, at the path
// or below it) or omits.
func pinnedByFile(file *e2eFile) func(path string) bool {
	return func(path string) bool {
		if slices.Contains(file.Omit, path) {
			return true
		}
		for p := range file.Values {
			if p == path || strings.HasPrefix(p, path+".") {
				return true
			}
		}
		return false
	}
}

func conflictKey(component string, f *crField) coverageKey {
	return coverageKey{"conflict", component, f.API}
}

// allowedValues returns the API values that a requires knob allows: equals, or equalsAny. nil: any value.
func allowedValues(r model.IaCRequires) []any {
	if r.HasEquals {
		return []any{r.Equals}
	}
	return r.EqualsAny
}

// knobRule is one rule of a knob of a field: the knob, and the sibling that it names.
type knobRule struct {
	knob   string // requires, conflictsWith, or valueRequires <VALUE>
	target *crField
}

// knobRules lists the rules of the knobs of f that name a field of t.
func knobRules(t *crType, f *crField) []knobRule {
	if f.iac == nil {
		return nil
	}
	var out []knobRule
	add := func(knob, name string) {
		if target := knobSibling(t, name); target != nil && target != f {
			out = append(out, knobRule{knob, target})
		}
	}
	for _, r := range f.iac.Requires {
		add("requires", r.Field)
	}
	for _, name := range f.iac.ConflictsWith {
		add("conflictsWith", name)
	}
	for _, entry := range f.iac.ValueRequires {
		for _, r := range entry.Requires {
			add("valueRequires "+entry.Value, r.Field)
		}
	}
	return out
}

// refuseListKeys fails before generation when a knob rule names a field at or below a path of the
// distinct or the sameGroup key. Those keys pick the values of list items in a plan of their own, and
// the pass would undo the plan, or the plan the rule.
func refuseListKeys(root *crType, file *e2eFile) error {
	if len(file.Distinct) == 0 && len(file.SameGroup) == 0 {
		return nil
	}
	type keyLine struct{ path, line string }
	var lines []keyLine
	for i, path := range file.Distinct {
		lines = append(lines, keyLine{path, fmt.Sprintf("distinct[%d]", i)})
	}
	for _, path := range sortedKeys(file.SameGroup) {
		lines = append(lines, keyLine{path, "sameGroup." + path})
	}
	under := func(path string) (keyLine, bool) {
		for _, l := range lines {
			if path == l.path || strings.HasPrefix(path, l.path+".") {
				return l, true
			}
		}
		return keyLine{}, false
	}
	var walk func(t *crType, prefix string, stack map[*crType]bool) error
	walk = func(t *crType, prefix string, stack map[*crType]bool) error {
		if stack[t] {
			return nil
		}
		stack[t] = true
		defer delete(stack, t)
		for _, f := range t.Fields {
			for _, rule := range knobRules(t, f) {
				for _, path := range []string{prefix + f.JSON, prefix + rule.target.JSON} {
					if l, ok := under(path); ok {
						return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":" + l.line,
							msg: fmt.Sprintf("the %s knob of %s names %s, and this key picks the values of %s in a plan of its own; set the values in %s: remove this line and set the items of the list in values",
								rule.knob, prefix+f.JSON, prefix+rule.target.JSON, l.path, e2eFileName)}
					}
				}
			}
			if f.object != nil {
				if err := walk(f.object, prefix+f.JSON+".", stack); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(root, "", map[*crType]bool{})
}

// rulePlan is the result of the pass over one object.
type rulePlan struct {
	t      *crType
	prefix string
	full   bool
	// in holds the fields that the value sets; out the ones that a rule took out.
	in, out map[*crField]bool
	// forced holds the fields that a knob adds, with the rule, and the field whose knob adds each one.
	forced map[*crField]model.IaCRequires
	source map[*crField]*crField
	// chosen is the arm of each oneOf group, "" for none, by the index of the group. picked holds
	// the arms that a knob made the arm of their group.
	chosen []string
	picked map[*crField]bool
	peers  map[*crField][]*crField
	// skip and selected are the arm maps of the object, which a picked arm changes.
	skip, selected map[string]bool
}

// fields returns the fields that the value sets, in field order.
func (p *rulePlan) fields() []*crField {
	var out []*crField
	for _, f := range p.t.Fields {
		if p.in[f] && !p.out[f] {
			out = append(out, f)
		}
	}
	return out
}

// planRules applies the conflictsWith and requires knobs of the fields of t, once, in field order.
// fields are the fields that the value would set without the knobs. selected and skip are the arms
// of the oneOf groups: a forced arm of a group that has none becomes its arm.
func (v *sampleValues) planRules(t *crType, prefix string, full bool, fields []*crField, skip, selected map[string]bool) *rulePlan {
	p := &rulePlan{t: t, prefix: prefix, full: full, in: map[*crField]bool{}, out: map[*crField]bool{},
		forced: map[*crField]model.IaCRequires{}, source: map[*crField]*crField{}, picked: map[*crField]bool{}, peers: conflictPeers(t), skip: skip, selected: selected}
	for _, f := range fields {
		p.in[f] = true
	}
	for _, g := range t.groups {
		chosen := ""
		for _, arm := range g.Arms {
			if selected[arm] {
				chosen = arm
			}
		}
		p.chosen = append(p.chosen, chosen)
	}
	if !hasRuleKnobs(t) {
		return p
	}
	v.conflictLosers(p)
	v.gateRequires(p)
	p.collect(v)
	// A field that a requires knob adds wins over a conflict, because the API needs it (as the
	// Terraform generator does). A sweep copy keeps the side that it picked instead: it takes out the
	// field that requires the other side, so each side is in some copy.
	for _, f := range t.Fields {
		if _, ok := p.forced[f]; !ok {
			continue
		}
		if v.sweeping && v.record && p.out[f] && p.source[f].Optional && !v.hasLine(prefix+p.source[f].JSON) {
			p.out[p.source[f]] = true
			continue
		}
		p.out[f] = false
		p.dropPeers(v, f, nil)
	}
	p.collect(v) // a field that a rule took out requires nothing
	for _, f := range t.Fields {
		if _, ok := p.forced[f]; ok {
			p.in[f], p.out[f] = true, false
			p.selectArm(f)
		}
	}
	return p
}

// conflictLosers takes out all but one side of each conflict group. A field that e2e.yaml sets
// stays. The full spec keeps the first side; a sweep copy keeps the side that adds the most coverage.
// A required field keeps every other side out.
func (v *sampleValues) conflictLosers(p *rulePlan) {
	for _, group := range conflictGroups(p.t, p.peers) {
		var candidates []*crField
		required := false
		for _, f := range group {
			switch {
			case !p.in[f]:
			case !f.Optional:
				required = true
			default:
				candidates = append(candidates, f)
			}
		}
		if !required && len(candidates) < 2 {
			continue
		}
		var winner *crField
		if !required {
			winner = v.conflictWinner(p, candidates)
		}
		for _, f := range candidates {
			if f != winner && !v.hasLine(p.prefix+f.JSON) {
				p.out[f] = true
			}
		}
	}
}

// conflictWinner returns the side of a conflict that the value sets: the first side that e2e.yaml
// sets, else the first side, else, in a sweep copy, the side with a side or values no test sends yet.
func (v *sampleValues) conflictWinner(p *rulePlan, candidates []*crField) *crField {
	for _, f := range candidates {
		if v.hasLine(p.prefix + f.JSON) {
			return f
		}
	}
	if !v.sweeping || !v.record {
		return candidates[0]
	}
	winner, best := candidates[0], -1
	for _, f := range candidates {
		score := 0
		if key := conflictKey(v.cov.owner[p.t], f); v.cov.label[key] != "" && v.cov.open(key) {
			score = uncoveredArmWeight
		}
		score += v.cov.openBelow(f, map[*crType]bool{})
		if score > best {
			winner, best = f, score
		}
	}
	return winner
}

// gateRequires takes out of a sweep copy each optional field whose requires knob allows only some
// values of an enum sibling, while the sibling has another value that no test sends yet. The copy
// then sends that value. Once no such value is left, the field stays and its knob picks the value.
func (v *sampleValues) gateRequires(p *rulePlan) {
	if !v.sweeping || !v.record {
		return
	}
	for _, f := range p.t.Fields {
		if !p.in[f] || p.out[f] || !f.Optional || f.iac == nil || v.hasLine(p.prefix+f.JSON) {
			continue
		}
		for _, r := range f.iac.Requires {
			s := knobSibling(p.t, r.Field)
			if s == nil || s.enum == nil || s.typ.Kind != model.Enum || !p.in[s] || p.out[s] || v.hasLine(p.prefix+s.JSON) || (!r.HasEquals && r.EqualsAny == nil) {
				continue
			}
			allowed := allowedValues(r)
			for _, value := range s.enum.Values {
				key := coverageKey{"enum", s.enum.schema, value.sent()}
				if value.API != enumZero(s) && v.cov.open(key) && !slices.Contains(allowed, any(value.sent())) {
					p.out[f] = true
				}
			}
		}
	}
}

// collect finds the fields that the requires knobs of the fields in the value add. It follows one
// step: the knob of a field that it adds adds nothing.
func (p *rulePlan) collect(v *sampleValues) {
	p.forced, p.source = map[*crField]model.IaCRequires{}, map[*crField]*crField{}
	for _, f := range p.t.Fields {
		if !p.in[f] || p.out[f] || f.iac == nil {
			continue
		}
		for _, r := range f.iac.Requires {
			p.force(v, f, r)
		}
	}
}

// force adds the sibling that the rule of f names, when the value can set it: e2e.yaml does not
// omit it, and it is not an arm of a oneOf that has another arm. A field that a rule adds already
// keeps its first rule; the final check refuses a second rule that it breaks.
func (p *rulePlan) force(v *sampleValues, f *crField, r model.IaCRequires) {
	s := knobSibling(p.t, r.Field)
	if s == nil || s == f || s.refForm == "split" {
		return
	}
	if _, ok := p.forced[s]; ok {
		return
	}
	if p.full && slices.Contains(v.file.Omit, p.prefix+s.JSON) {
		return // e2e.yaml omits it, and the file wins
	}
	if v.cov.omits(p.prefix + s.JSON) {
		return // it has no testable value: the final check refuses the spec
	}
	for i, g := range p.t.groups {
		if slices.Contains(g.Arms, s.API) && p.chosen[i] != "" && p.chosen[i] != s.API {
			return // the group has another arm: the final check refuses the spec
		}
	}
	p.forced[s], p.source[s] = r, f
}

// selectArm makes a forced arm the arm of its group, when the group has none.
func (p *rulePlan) selectArm(f *crField) {
	for i, g := range p.t.groups {
		if slices.Contains(g.Arms, f.API) && p.chosen[i] == "" {
			p.chosen[i], p.picked[f] = f.API, true
			p.skip[f.API], p.selected[f.API] = false, true
		}
	}
}

// dropPeers takes out the optional sides that conflict with a forced field, except a side that
// e2e.yaml sets, another forced field, and a field that the value has already made (done).
func (p *rulePlan) dropPeers(v *sampleValues, f *crField, done map[*crField]any) {
	for _, peer := range p.peers[f] {
		_, forced := p.forced[peer]
		_, made := done[peer]
		if peer.Optional && !forced && !made && !v.hasLine(p.prefix+peer.JSON) {
			p.out[peer] = true
		}
	}
}

// valueRequires adds the siblings that the valueRequires knobs of the made enum values need. made
// holds the values that the object has made so far.
func (p *rulePlan) valueRequires(v *sampleValues, made map[*crField]any) {
	for _, f := range p.t.Fields {
		value, ok := made[f]
		if !ok || f.enum == nil || f.iac == nil || len(f.iac.ValueRequires) == 0 {
			continue
		}
		for _, name := range literalStrings(value) {
			api, ok := enumAPI(f, name)
			if !ok {
				continue
			}
			for _, entry := range f.iac.ValueRequires {
				if entry.Value != api {
					continue
				}
				for _, r := range entry.Requires {
					s := knobSibling(p.t, r.Field)
					if s == nil {
						continue
					}
					if _, done := made[s]; done {
						continue // made already: the final check checks it
					}
					p.force(v, f, r)
					if _, forced := p.forced[s]; forced {
						p.in[s], p.out[s] = true, false
						p.selectArm(s)
						p.dropPeers(v, s, made)
					}
				}
			}
		}
	}
}

// hasValueRequires says that the value of f decides which siblings a valueRequires knob adds, so
// the object makes f before the other fields.
func hasValueRequires(f *crField) bool {
	return f.enum != nil && f.iac != nil && len(f.iac.ValueRequires) != 0
}

// enumAPI returns the API value that the CR spelling of an enum sends.
func enumAPI(f *crField, name string) (string, bool) {
	for _, value := range f.enum.Values {
		if value.Name == name {
			return value.sent(), true
		}
	}
	return "", false
}

// skippedArm fails with E2E_INVALID when a knob made an arm that e2e.yaml skips the arm of its group:
// the pass never sends a skipped arm.
func (v *sampleValues) skippedArm(p *rulePlan, f *crField) error {
	if !p.picked[f] || !v.cov.skipped[coverageKey{"arm", v.cov.owner[p.t], f.API}] {
		return nil
	}
	path := p.prefix + f.JSON
	return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
		msg: fmt.Sprintf("a knob of %s needs the oneOf arm %s, which %s skips (skipChoices); set the oneOf in %s values, or fix the knob in the API contract",
			p.prefix+p.source[f].JSON, path, e2eFileName, e2eFileName)}
}

// forcedValue returns the value of a field that a requires knob adds with a value: equals, or the
// first value of equalsAny that the CR accepts and e2e.yaml does not skip. It fails with E2E_INVALID
// when there is none: the pass never sends a value that e2e.yaml skips.
func (v *sampleValues) forcedValue(f *crField, path string, r model.IaCRequires, source string) (any, error) {
	var problems []string
	for _, x := range allowedValues(r) {
		value, problem := knobLiteral(f, x)
		if problem == "" {
			for _, key := range v.cov.literalKeys(f, value) {
				if v.cov.skipped[key] {
					problem = fmt.Sprintf("sends %s %s, which %s skips", key.kind, key.name, e2eFileName)
				}
			}
		}
		if problem == "" {
			if v.record {
				v.cov.literal(f, value)
			}
			return generatedObjects(value), nil
		}
		problems = append(problems, fmt.Sprintf("%v %s", x, problem))
	}
	if len(problems) == 0 {
		problems = append(problems, "the knob lists no value")
	}
	return nil, &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
		msg: fmt.Sprintf("the requires knob of %s needs %s, and no value of the knob can be sent: %s; set %s in %s values, or fix the knob in the API contract",
			source, path, strings.Join(problems, "; "), path, e2eFileName)}
}

// generatedObjects turns the objects of a knob value into made-up objects, with sorted keys. The
// final check reads a plain map as an object of e2e.yaml, whose values win over the knobs, and a
// value of a knob is no such object.
func generatedObjects(value any) any {
	switch x := value.(type) {
	case map[string]any:
		out := &omap{}
		for _, key := range sortedKeys(x) {
			out.set(key, generatedObjects(x[key]))
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = generatedObjects(item)
		}
		return out
	}
	return value
}

// knobLiteral turns a value of a knob, as the API writes it, into the CR value of f. It returns the
// problem when the CR cannot hold the value.
func knobLiteral(f *crField, x any) (any, string) {
	if f.enum != nil {
		return enumLiteral(f, x)
	}
	if f.object != nil {
		switch f.typ.Kind {
		case model.List, model.Set:
			items, ok := x.([]any)
			if !ok {
				return nil, "is not a list"
			}
			if problem := itemCount(f.typ, len(items)); problem != "" {
				return nil, problem
			}
			out := make([]any, 0, len(items))
			for _, item := range items {
				value, problem := objectLiteral(f.object, item)
				if problem != "" {
					return nil, problem
				}
				out = append(out, value)
			}
			return out, ""
		case model.Map:
			entries, ok := x.(map[string]any)
			if !ok {
				return nil, "is not an object"
			}
			if problem := itemCount(f.typ, len(entries)); problem != "" {
				return nil, problem
			}
			out := make(map[string]any, len(entries))
			for key, entry := range entries {
				value, problem := objectLiteral(f.object, entry)
				if problem != "" {
					return nil, problem
				}
				out[key] = value
			}
			return out, ""
		case model.Object, model.OneOf, model.String, model.Bool, model.Integer, model.Number, model.Enum:
		}
		return objectLiteral(f.object, x)
	}
	if f.ref != "" || f.joinedBy != "" || f.numericString || f.fold != nil || f.secret != nil || f.group || f.typ == nil {
		return nil, "is a value of a field that the CR holds in another form than the API"
	}
	return crExample(f, f.typ, x)
}

func enumLiteral(f *crField, x any) (any, string) {
	name := func(item any) (string, string) {
		s, ok := item.(string)
		if !ok {
			return "", "is not a string"
		}
		for _, value := range f.enum.Values {
			if value.API == s {
				return value.Name, ""
			}
		}
		for _, value := range f.enum.Values {
			if value.sent() == s {
				return value.Name, ""
			}
		}
		return "", "is not an accepted value of " + f.enum.schema
	}
	if f.typ.Kind == model.Enum {
		return name(x)
	}
	items, ok := x.([]any)
	if !ok {
		return nil, "is not a list"
	}
	if problem := itemCount(f.typ, len(items)); problem != "" {
		return nil, problem
	}
	out := make([]any, 0, len(items))
	seen := map[string]bool{}
	for _, item := range items {
		value, problem := name(item)
		if problem != "" {
			return nil, problem
		}
		if f.typ.Kind == model.Set && seen[value] {
			return nil, fmt.Sprintf("has the item %v twice in a set", item)
		}
		seen[value] = true
		out = append(out, value)
	}
	return out, ""
}

// itemCount returns the problem when a list, a set, or a map of type t cannot hold n items, as the
// CRD states its limits.
func itemCount(t *model.Type, n int) string {
	switch {
	case t.MinItems != nil && int64(n) < *t.MinItems:
		return fmt.Sprintf("has fewer than %d items", *t.MinItems)
	case t.MaxItems != nil && int64(n) > *t.MaxItems:
		return fmt.Sprintf("has more than %d items", *t.MaxItems)
	}
	return ""
}

// objectLiteral turns an object of API properties into the CR object of t.
func objectLiteral(t *crType, x any) (any, string) {
	object, ok := x.(map[string]any)
	if !ok {
		return nil, "is not an object"
	}
	out := make(map[string]any, len(object))
	for _, key := range sortedKeys(object) {
		f := knobSibling(t, key)
		if f == nil {
			return nil, fmt.Sprintf("has the property %s, which the CR does not have", key)
		}
		value, problem := knobLiteral(f, object[key])
		if problem != "" {
			return nil, fmt.Sprintf("has the property %s that %s", key, problem)
		}
		out[f.JSON] = value
	}
	// The CRD requires these fields, so an object without one fails admission. A group is a CR
	// object that no API property names, and a Secret source stands in for its field.
	for _, f := range t.Fields {
		if f.Optional || f.synthetic || f.secretOf != nil || f.group {
			continue
		}
		if _, ok := out[f.JSON]; !ok {
			return nil, fmt.Sprintf("misses the required field %s", f.API)
		}
	}
	return out, ""
}

// hasLine says that e2e.yaml, or a when entry of the copy, sets the value at the path or below it.
func (v *sampleValues) hasLine(path string) bool {
	if v.hasValue(path) {
		return true
	}
	if _, ok := v.layerArm(path); ok {
		return true
	}
	below := path + "."
	for p := range v.file.Values {
		if strings.HasPrefix(p, below) {
			return true
		}
	}
	for p := range v.virtual {
		if strings.HasPrefix(p, below) {
			return true
		}
	}
	for _, layer := range v.layers {
		for p := range layer.values {
			if strings.HasPrefix(p, below) {
				return true
			}
		}
		for p := range layer.arms {
			if p == path || strings.HasPrefix(p, below) {
				return true
			}
		}
	}
	for p, planned := range v.items {
		if len(planned) != 0 && (p == path || strings.HasPrefix(p, below)) {
			return true
		}
	}
	return false
}
