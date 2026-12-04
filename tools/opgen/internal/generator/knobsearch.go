package generator

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// The knob rules of an object are constraints: a requires entry of a field that the object sets, the
// value_requires entry of each enum value that it sets, a conflicts_with pair, and one arm of each
// oneOf. applyKnobRules searches for the object that keeps every constraint with the cheapest
// changes to the object that values built (the proposal). It finds such an object whenever one exists
// among the candidate values below, so a kind whose knobs can hold together never needs e2e.yaml.
//
// A candidate is a value of one field, or the field left out. What a change costs:
//
//	keep the proposed value                         0
//	set or change a plain value                     1
//	leave out a plain field                         2
//	change, add, or leave out an enum value, a list
//	  item, an object, or another collection         3 (each list item)
//	switch the arm of a oneOf                       5
//	change a value that sends what no spec has sent +5 in the sweep
//
// So a plain field leaves rather than change an enum, as the sweep sends the other enum values in
// other copies, and the sweep keeps what it has not sent yet. A field that e2e.yaml, a when entry, or
// the sweep plan sets has only its proposed value: a line of e2e.yaml wins over a knob.

// maxKnobSearch bounds the search of one object. The first object that the search reaches is the
// proposal itself, so an object that keeps its rules costs one step.
const maxKnobSearch = 200_000

// sweepKeep is what a candidate costs in a sweep copy when it sends nothing that no spec has sent yet,
// and another candidate of the field does. It is more than any other change of an object costs, so the
// sweep pays for every other change before it loses or skips an unsent value.
const sweepKeep = 1_000

// knobCandidate is one value that the search can give a field.
type knobCandidate struct {
	value any // nil: the field is left out
	cost  int
	text  string   // specJSON of the value, to see that the search changed it
	names []string // the enum value names that it holds
	build func() (any, error)
	built bool
	err   error // the build failed
}

// ensure builds a made candidate once.
func (c *knobCandidate) ensure() {
	if c.built {
		return
	}
	c.built = true
	value, err := c.build()
	if err != nil {
		c.err = err
		return
	}
	c.value, c.text, c.names = value, valueText(value), literalStrings(value)
}

// knobConstraint is one rule of the object: ok reads the candidates of its fields.
type knobConstraint struct {
	fields []*crField
	field  *crField // the field to name when no object keeps the rule
	ok     func(cur map[*crField]*knobCandidate) bool
}

type knobSearch struct {
	v      *sampleValues
	t      *crType
	prefix string
	full   bool
	out    *omap
	byAPI  map[string]*crField
	arm    map[string]bool
	rules  []knobConstraint
}

func newKnobSearch(v *sampleValues, t *crType, prefix string, out *omap, full bool) *knobSearch {
	s := &knobSearch{v: v, t: t, prefix: prefix, full: full, out: out, byAPI: map[string]*crField{}, arm: map[string]bool{}}
	for _, f := range t.Fields {
		s.byAPI[f.API] = f
	}
	for _, g := range t.groups {
		for _, a := range g.Arms {
			s.arm[a] = true
		}
	}
	s.rules = s.constraints()
	return s
}

// checked says that a rule about the sibling is the generator's to meet. A oneOf arm is checked too:
// the search can switch the arm or drop the field that needs it. A sibling that e2e.yaml, a when
// entry or the sweep fixes is checked as well: the API refuses a spec that breaks the rule whatever
// sets the value, so the other fields change around it.
func (s *knobSearch) checked(sibling *crField) bool {
	return sibling != nil
}

// fixed says that only e2e.yaml, a when entry, or the sweep plan decides the field.
func (s *knobSearch) fixed(f *crField) bool {
	return s.v.fileTouches(s.prefix+f.JSON) || (s.v.cov != nil && s.v.cov.coupled[s.prefix+f.JSON])
}

func (s *knobSearch) constraints() []knobConstraint {
	var rules []knobConstraint
	meets := func(sibling *crField, r model.IaCRequires) func(*knobCandidate) bool {
		var allowed []string
		for _, want := range allowedValues(r) {
			if value, ok := crValue(sibling, sibling.typ, want); ok {
				allowed = append(allowed, ruleText(sibling, value))
			} else {
				allowed = append(allowed, "\x00") // the CR cannot hold the value: no candidate meets it
			}
		}
		return func(c *knobCandidate) bool {
			return c.value != nil && (len(allowed) == 0 || slices.Contains(allowed, ruleText(sibling, c.value)))
		}
	}
	for _, f := range s.t.Fields {
		if f.iac == nil {
			continue
		}
		for _, r := range f.iac.Requires {
			sibling := s.byAPI[r.Field]
			if !s.checked(sibling) || sibling == f {
				continue
			}
			met := meets(sibling, r)
			rules = append(rules, knobConstraint{fields: []*crField{f, sibling}, field: f, ok: func(cur map[*crField]*knobCandidate) bool {
				return cur[f].value == nil || met(cur[sibling])
			}})
		}
		if f.enum != nil && len(f.iac.ValueRequires) != 0 && (s.v.cov == nil || !s.v.cov.coupled[s.prefix+f.JSON]) {
			fields := []*crField{f}
			needs := map[string][]func(map[*crField]*knobCandidate) bool{}
			for _, value := range f.enum.Values {
				entry := valueRequiresNamed(f, value.Name)
				if entry == nil {
					continue
				}
				for _, r := range entry.Requires {
					sibling := s.byAPI[r.Field]
					if !s.checked(sibling) || sibling == f {
						continue
					}
					if !slices.Contains(fields, sibling) {
						fields = append(fields, sibling)
					}
					met := meets(sibling, r)
					needs[value.Name] = append(needs[value.Name], func(cur map[*crField]*knobCandidate) bool { return met(cur[sibling]) })
				}
			}
			rules = append(rules, knobConstraint{fields: fields, field: f, ok: func(cur map[*crField]*knobCandidate) bool {
				for _, name := range cur[f].names {
					for _, need := range needs[name] {
						if !need(cur) {
							return false
						}
					}
				}
				return true
			}})
		}
	}
	for i, f := range s.t.Fields {
		for _, other := range s.t.Fields[i+1:] {
			if fieldsConflict(s.t, f, other) {
				rules = append(rules, knobConstraint{fields: []*crField{f, other}, field: other, ok: func(cur map[*crField]*knobCandidate) bool {
					return cur[f].value == nil || cur[other].value == nil
				}})
			}
		}
	}
	return rules
}

// involved lists the fields that a rule reads, in field order, with the arms of a oneOf that has
// an involved arm: only these can change.
func (s *knobSearch) involved() []*crField {
	in := map[*crField]bool{}
	for _, r := range s.rules {
		for _, f := range r.fields {
			in[f] = true
		}
	}
	for _, g := range s.t.groups {
		if slices.ContainsFunc(g.Arms, func(a string) bool { return in[s.byAPI[a]] }) {
			for _, a := range g.Arms {
				in[s.byAPI[a]] = true
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(s.t.Fields), func(f *crField) bool { return !in[f] })
}

// armRules keeps the arm count of each oneOf: exactly one arm, or at most one when the oneOf allows
// none. A rule can then add an arm to a oneOf that the proposal left empty.
func (s *knobSearch) armRules(fields []*crField) []knobConstraint {
	var rules []knobConstraint
	for _, g := range s.t.groups {
		var arms []*crField
		for _, a := range g.Arms {
			if f := s.byAPI[a]; f != nil && slices.Contains(fields, f) {
				arms = append(arms, f)
			}
		}
		if len(arms) == 0 {
			continue
		}
		allowNone := g.AllowNone
		rules = append(rules, knobConstraint{fields: arms, field: arms[0], ok: func(cur map[*crField]*knobCandidate) bool {
			set := 0
			for _, a := range arms {
				if cur[a].value != nil {
					set++
				}
			}
			return set == 1 || (set == 0 && allowNone)
		}})
	}
	return rules
}

func (s *knobSearch) candidate(value any, cost int) *knobCandidate {
	c := &knobCandidate{value: value, cost: cost, built: true}
	if value != nil {
		c.text = valueText(value)
		c.names = literalStrings(value)
	}
	return c
}

// made is a candidate that the values build when the search tries it. It records no coverage: the
// object that the search picks records its own.
func (s *knobSearch) made(f *crField, cost int) *knobCandidate {
	return &knobCandidate{cost: cost, build: func() (any, error) {
		record := s.v.record
		s.v.record = false
		defer func() { s.v.record = record }()
		return s.v.field(f, s.prefix+f.JSON, s.full)
	}}
}

// candidates lists the values that the search can give the field, the proposal first.
func (s *knobSearch) candidates(f *crField) []*knobCandidate {
	proposed := s.out.get(f.JSON)
	list := []*knobCandidate{s.candidate(proposed, 0)}
	if s.fixed(f) {
		if proposed == nil && s.v.hasValue(s.prefix+f.JSON) {
			list = append(list, s.made(f, 1)) // left out, as an omit path is: a rule can add the fixed value
		}
		return list
	}
	if proposed == nil && s.arm[f.API] && s.v.cov != nil && s.skipped(coverageKey{"arm", s.v.cov.owner[s.t], f.API}) {
		return list // e2e.yaml skips the arm: the search does not select it
	}
	leave := proposed != nil && f.Optional && !knobRequiredByAPI(f) && !s.arm[f.API]
	// A value that a rule names is a candidate of a list or an object too. The scalar branches below
	// offer it for a scalar.
	if f.object != nil || f.typ.Kind == model.List || f.typ.Kind == model.Set || f.typ.Kind == model.Map {
		for _, value := range s.ruleValues(f) {
			if valueText(value) != valueText(proposed) {
				list = append(list, s.candidate(value, 3))
			}
		}
	}
	switch {
	case s.arm[f.API]:
		if proposed != nil {
			list = append(list, s.candidate(nil, 5))
		} else {
			list = append(list, s.made(f, 5))
		}
		if f.object == nil && f.typ.Kind != model.List && f.typ.Kind != model.Set && f.typ.Kind != model.Map {
			cost := 1 // another value of the selected arm
			if proposed == nil {
				cost = 5 // the arm with the value
			}
			seen := map[string]bool{valueText(proposed): true}
			add := func(value any, cost int) {
				if text := valueText(value); !seen[text] {
					seen[text] = true
					list = append(list, s.candidate(value, cost+s.zeroItems(f, value)))
				}
			}
			for _, value := range s.ruleValues(f) {
				add(value, cost)
			}
			if f.enum != nil && f.typ.Kind == model.Enum {
				// A scalar enum arm takes every value, as another enum does. Moving off a
				// sent value costs 3, as for another enum, so a rule keeps the value.
				other := max(cost, 3)
				for _, value := range s.enumValues(f) {
					add(value, other)
				}
			}
		}
		if f.enum != nil && f.typ.Kind != model.Enum {
			list = append(list, s.listCandidates(f, proposed)...) // the arm with other items
		}
	case f.enum != nil && f.typ.Kind == model.Enum:
		cost := 3
		if proposed == nil {
			cost = 1 // enumValues puts the values that no spec has sent first
		}
		for _, value := range s.enumValues(f) {
			if valueText(value) != valueText(proposed) {
				list = append(list, s.candidate(value, cost+s.zeroItems(f, value)))
			}
		}
		if leave {
			list = append(list, s.candidate(nil, 3))
		}
	case f.enum != nil:
		if proposed == nil {
			list = append(list, s.made(f, 3))
		}
		list = append(list, s.listCandidates(f, proposed)...)
		if leave {
			list = append(list, s.candidate(nil, 3*max(1, len(literalStrings(proposed)))))
		}
	case f.object == nil && f.typ.Kind != model.List && f.typ.Kind != model.Set && f.typ.Kind != model.Map && plainForm(f):
		if proposed == nil {
			list = append(list, s.made(f, 1))
		}
		for _, value := range s.ruleValues(f) {
			if valueText(value) != valueText(proposed) {
				list = append(list, s.candidate(value, 1))
			}
		}
		if leave {
			list = append(list, s.candidate(nil, 2))
		}
	default:
		if proposed == nil {
			list = append(list, s.made(f, 3))
		} else if leave {
			list = append(list, s.candidate(nil, 3))
		}
	}
	s.preferUnsent(f, list)
	slices.SortStableFunc(list, func(a, b *knobCandidate) int { return cmp.Compare(a.cost, b.cost) })
	return list
}

// preferUnsent makes the sweep send what no spec has sent yet. When a candidate of the field sends
// such a value, every candidate that sends none costs sweepKeep more: the sweep keeps an unsent value
// that the proposal holds, and takes one that the proposal lacks. A made candidate is built first, so
// it pays as its value does.
func (s *knobSearch) preferUnsent(f *crField, list []*knobCandidate) {
	if !s.v.sweeping || !s.v.record {
		return
	}
	sends := make([]bool, len(list))
	found := false
	for i, c := range list {
		c.ensure()
		sends[i] = c.value != nil && s.v.sendsNew(s.t, f, c.value)
		found = found || sends[i]
	}
	if !found {
		return
	}
	for i, c := range list {
		if !sends[i] {
			c.cost += sweepKeep
		}
	}
}

// enumValues lists the values that the field can send: not a skipped one. In the sweep, the values
// that no spec has sent come first. The accepted zero value comes last: the API can reject it when it
// is sent, so zeroItems makes it cost more, and the search takes it only when no other value keeps
// the rules.
func (s *knobSearch) enumValues(f *crField) []any {
	var open, sent, zero []any
	for _, value := range s.groupValues(f) {
		key := coverageKey{"enum", f.enum.schema, value.sent()}
		switch {
		case s.v.cov != nil && s.v.cov.skipped[key]:
		case value.API == enumZero(f):
			zero = append(zero, value.Name)
		case s.v.sweeping && s.v.cov != nil && s.v.cov.covered[key]:
			sent = append(sent, value.Name)
		default:
			open = append(open, value.Name)
		}
	}
	return slices.Concat(open, sent, zero)
}

// groupValues lists the values of the field that the sameGroup group of its list allows: all values
// when the field has no group.
func (s *knobSearch) groupValues(f *crField) []enumValue {
	if f.typ.Kind != model.Enum {
		return f.enum.Values
	}
	if grouped := s.v.filterGroup(s.prefix+f.JSON, f.enum.Values); len(grouped) != 0 {
		return grouped
	}
	return f.enum.Values
}

// skipped says that e2e.yaml skips the key.
func (s *knobSearch) skipped(key coverageKey) bool {
	return s.v.cov != nil && s.v.cov.skipped[key]
}

// zeroItems is the extra cost of a value of an enum field: 1 for each zero value that it holds.
func (s *knobSearch) zeroItems(f *crField, value any) int {
	if f.enum == nil {
		return 0
	}
	n := 0
	for _, name := range literalStrings(value) {
		if v := enumValueNamed(f.enum, name); v != nil && v.API == enumZero(f) {
			n++
		}
	}
	return n
}

// ruleValues lists the values of a field that some rule of the object names, in the CR spelling. A
// value that the CRD or a rule of its own object refuses is left out.
func (s *knobSearch) ruleValues(f *crField) []any {
	if !plainForm(f) {
		return nil
	}
	var values []any
	seen := map[string]bool{}
	add := func(r model.IaCRequires) {
		if r.Field != f.API {
			return
		}
		for _, want := range allowedValues(r) {
			value, ok := crValue(f, f.typ, want)
			if !ok || seen[valueText(value)] || s.v.checkLiteral(f, s.prefix+f.JSON, value) != nil || s.v.sendsSkipped(f, value) ||
				(f.enum != nil && f.typ.Kind == model.Enum && !slices.ContainsFunc(s.groupValues(f), func(e enumValue) bool { return e.Name == value })) {
				continue // the CRD, a rule, a skip, or the sameGroup group of the list refuses it
			}
			seen[valueText(value)] = true
			values = append(values, value)
		}
	}
	for _, other := range s.t.Fields {
		if other.iac == nil {
			continue
		}
		for _, r := range other.iac.Requires {
			add(r)
		}
		for _, e := range other.iac.ValueRequires {
			for _, r := range e.Requires {
				add(r)
			}
		}
	}
	return values
}

// listCandidates lists other item lists of a list of enums: the proposed items without some, padded
// with other values up to the size that the list needs. Each item that changes costs 3. A list that
// the proposal leaves out gets every list of the least size: more items only add rules.
func (s *knobSearch) listCandidates(f *crField, proposed any) []*knobCandidate {
	items := literalStrings(proposed)
	least := 0
	if f.typ.MinItems != nil {
		least = int(*f.typ.MinItems)
	}
	if s.arm[f.API] || proposed == nil {
		least = max(least, 1) // the selected arm, or a list that the search adds, holds an item
	}
	// A set pads with values that it does not hold yet. A plain list can repeat a value it holds.
	unique := uniqueItems(f)
	var others []string
	for _, value := range s.enumValues(f) {
		if name := value.(string); !unique || !slices.Contains(items, name) {
			others = append(others, name)
		}
	}
	const most = 256
	var list []*knobCandidate
	keep := subsets(items, 8)
	for _, kept := range keep {
		removed := len(items) - len(kept)
		if removed == 0 && len(kept) >= least {
			continue // the proposal
		}
		if len(kept) == 0 && least == 0 && f.Optional && !knobRequiredByAPI(f) && !s.arm[f.API] {
			continue // an optional list without items leaves instead
		}
		for _, pad := range combinations(others, max(0, least-len(kept)), most, !unique) {
			items := toAny(append(slices.Clone(kept), pad...))
			list = append(list, s.candidate(items, 3*(removed+len(pad))+s.zeroItems(f, items)))
			if len(list) >= most {
				return list
			}
		}
	}
	// Every list of the least size, which can hold values that the proposal does not: a list with
	// more items than it needs only adds rules.
	var all []string
	for _, value := range s.enumValues(f) {
		all = append(all, value.(string))
	}
	seen := map[string]bool{valueText(proposed): true}
	for _, c := range list {
		seen[c.text] = true
	}
	for _, items := range combinations(all, max(least, 1), most, !unique) {
		c := s.candidate(toAny(items), 3*(len(literalStrings(proposed))+len(items))+s.zeroItems(f, toAny(items)))
		if !seen[c.text] {
			seen[c.text] = true
			list = append(list, c)
		}
		if len(list) >= most {
			break
		}
	}
	return list
}

// subsets lists the sublists of items, the largest first. A list longer than limit gives itself and
// each item alone.
func subsets(items []string, limit int) [][]string {
	if len(items) > limit {
		out := [][]string{items}
		for _, item := range items {
			out = append(out, []string{item})
		}
		return append(out, []string{})
	}
	var out [][]string
	for mask := (1 << len(items)) - 1; mask >= 0; mask-- {
		var sub []string
		for i, item := range items {
			if mask&(1<<i) != 0 {
				sub = append(sub, item)
			}
		}
		out = append(out, sub)
	}
	slices.SortStableFunc(out, func(a, b []string) int { return cmp.Compare(len(b), len(a)) })
	return out
}

// combinations lists up to most choices of n values, in order. With repeat, a value can be chosen
// more than once.
func combinations(values []string, n, most int, repeat bool) [][]string {
	if n == 0 {
		return [][]string{nil}
	}
	var out [][]string
	var walk func(start int, chosen []string)
	walk = func(start int, chosen []string) {
		if len(out) >= most {
			return
		}
		if len(chosen) == n {
			out = append(out, slices.Clone(chosen))
			return
		}
		for i := start; i < len(values); i++ {
			next := i + 1
			if repeat {
				next = i
			}
			walk(next, append(chosen, values[i]))
		}
	}
	walk(0, nil)
	return out
}

func toAny(names []string) []any {
	out := make([]any, len(names))
	for i, name := range names {
		out[i] = name
	}
	return out
}

// solve returns the cheapest candidate of each involved field that keeps every rule, or nil.
func (s *knobSearch) solve(fields []*crField, rules []knobConstraint) (map[*crField]*knobCandidate, error) {
	position := map[*crField]int{}
	for i, f := range fields {
		position[f] = i
	}
	// A rule is checked when the search has given a candidate to the last of its fields.
	at := make([][]knobConstraint, len(fields))
	for _, r := range rules {
		last := 0
		for _, f := range r.fields {
			last = max(last, position[f])
		}
		at[last] = append(at[last], r)
	}
	domains := make([][]*knobCandidate, len(fields))
	for i, f := range fields {
		domains[i] = s.candidates(f)
	}
	cur := map[*crField]*knobCandidate{}
	var best map[*crField]*knobCandidate
	bestCost, steps := math.MaxInt, 0
	var buildErr error
	var walk func(i, cost int)
	walk = func(i, cost int) {
		if i == len(fields) {
			best, bestCost = cloneChoice(cur), cost
			return
		}
		for _, c := range domains[i] {
			if cost+c.cost >= bestCost || steps >= maxKnobSearch {
				return // the candidates are in cost order
			}
			steps++
			c.ensure()
			if c.err != nil {
				buildErr = c.err
				continue
			}
			if c.build != nil && c.value == nil {
				continue // the build made nothing
			}
			cur[fields[i]] = c
			if !slices.ContainsFunc(at[i], func(r knobConstraint) bool { return !r.ok(cur) }) {
				walk(i+1, cost+c.cost)
			}
		}
		delete(cur, fields[i])
	}
	walk(0, 0)
	if best == nil && buildErr != nil {
		return nil, buildErr
	}
	return best, nil
}

func cloneChoice(cur map[*crField]*knobCandidate) map[*crField]*knobCandidate {
	out := make(map[*crField]*knobCandidate, len(cur))
	for f, c := range cur {
		out[f] = c
	}
	return out
}

// broken names the first rule that the proposal breaks.
func (s *knobSearch) broken(fields []*crField, rules []knobConstraint) *crField {
	cur := map[*crField]*knobCandidate{}
	for _, f := range fields {
		cur[f] = s.candidate(s.out.get(f.JSON), 0)
	}
	for _, r := range rules {
		if !r.ok(cur) {
			return r.field
		}
	}
	return nil
}

// apply writes the chosen candidates into the object and moves the coverage: a value that leaves
// gives back what it counted, and a new value counts what it sends.
func (s *knobSearch) apply(chosen map[*crField]*knobCandidate) {
	for _, f := range s.t.Fields {
		c, ok := chosen[f]
		old := s.out.get(f.JSON)
		if !ok || c.text == valueText(old) && (c.value == nil) == (old == nil) {
			continue
		}
		armKey := coverageKey{"arm", "", f.API}
		if s.v.cov != nil {
			armKey.component = s.v.cov.owner[s.t]
		}
		if s.v.record && old != nil {
			for _, key := range s.v.cov.literalKeys(f, plainJSON(old)) {
				s.v.cov.unsend(key)
			}
			if s.arm[f.API] {
				s.v.cov.unsend(armKey)
			}
		}
		if c.value == nil {
			s.out.delete(f.JSON)
			continue
		}
		s.out.set(f.JSON, c.value)
		if s.v.record {
			s.v.cov.literal(f, c.value)
			if s.arm[f.API] {
				s.v.cov.mark(armKey)
			}
		}
	}
}

// settle runs the search on the object. It fails when no object keeps the rules.
func (s *knobSearch) settle() error {
	fields := s.involved()
	if len(fields) == 0 {
		return nil
	}
	rules := append(slices.Clone(s.rules), s.armRules(fields)...)
	chosen, err := s.solve(fields, rules)
	if err != nil {
		return err
	}
	if chosen == nil {
		f := s.broken(fields, rules)
		if f == nil {
			f = fields[0]
		}
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + s.prefix + f.JSON,
			msg: fmt.Sprintf("the x-coralogix-iac knobs of the object cannot all hold in one spec with the values that the generator can choose: set the values in %s", e2eFileName)}
	}
	s.apply(chosen)
	return nil
}

// keeps says that the object keeps every rule as it is.
func (s *knobSearch) keeps() bool {
	fields := s.involved()
	return s.broken(fields, append(slices.Clone(s.rules), s.armRules(fields)...)) == nil
}
