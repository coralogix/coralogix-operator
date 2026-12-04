package generator

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// The test knobs of the API contract (x-coralogix-iac) are facts that the API author states for the
// generated tests: a value that the API accepts, a field that a create needs, fields that the API
// refuses together, and what a value of an enum needs. The Terraform generator reads the same knobs.
// A line of e2e.yaml states the same kind of fact and wins: a knob fills only what the file leaves
// open, so a released test keeps its values.

// knobExample returns the create example of a field (examples[0]) in the CR spelling. It skips an
// enum, whose values the sweep sets, and a field whose CR form differs from the API form.
func knobExample(f *crField) (any, bool) {
	if f.iac == nil || len(f.iac.Examples) == 0 || f.enum != nil || !plainForm(f) {
		return nil, false
	}
	return crValue(f, f.typ, f.iac.Examples[0])
}

// plainForm says that the CR holds the field as the API does: not a reference, a joined string, a
// digit string, a fold, or a Secret.
func plainForm(f *crField) bool {
	return f.ref == "" && f.joinedBy == "" && !f.numericString && f.fold == nil && f.secret == nil && f.secretOf == nil && !f.synthetic
}

// crValue turns a value as the API writes it into the CR spelling: an enum value becomes its CR name,
// and an object key the CR name of its field. It returns false for a value that does not fit the
// field, so the caller can report the knob.
func crValue(f *crField, t *model.Type, api any) (any, bool) {
	if t == nil {
		return nil, false
	}
	switch t.Kind {
	case model.Enum:
		s, ok := api.(string)
		if !ok || f.enum == nil {
			return nil, false
		}
		i := slices.IndexFunc(f.enum.Values, func(v enumValue) bool { return v.API == s })
		if i < 0 {
			return nil, false
		}
		return f.enum.Values[i].Name, true
	case model.List, model.Set:
		items, ok := api.([]any)
		if !ok {
			return nil, false
		}
		out := make([]any, 0, len(items))
		for _, item := range items {
			v, ok := crValue(f, t.Elem, item)
			if !ok {
				return nil, false
			}
			out = append(out, v)
		}
		return out, true
	case model.Map:
		entries, ok := api.(map[string]any)
		if !ok {
			return nil, false
		}
		out := &omap{}
		for _, key := range sortedKeys(entries) {
			v, ok := crValue(f, t.Elem, entries[key])
			if !ok {
				return nil, false
			}
			out.set(key, v)
		}
		return out, true
	case model.Object, model.OneOf:
		return crObject(f.object, api)
	case model.Integer:
		if f.intNames != nil {
			// The CR names each integer: find the name of the number.
			i := slices.IndexFunc(f.intNames.Values, func(v enumValue) bool { return v.API == fmt.Sprint(api) })
			if i < 0 {
				return nil, false
			}
			return f.intNames.Values[i].Name, true
		}
		return parseInteger(api) // an integer field cannot hold a fraction
	case model.Number:
		// The CR holds a number as a resource.Quantity: the spelling that the CRD admits.
		return numberCR(api)
	case model.String, model.Bool:
	}
	switch api.(type) {
	case string, bool, int, int64, uint64, float64:
		return api, true
	}
	return nil, false
}

// parseNumber reads a number that the contract writes as a JSON number or as a decimal string.
func parseNumber(value any) (float64, bool) {
	switch x := value.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint64:
		return float64(x), true
	case string:
		n, err := strconv.ParseFloat(x, 64)
		return n, err == nil
	}
	return 0, false
}

// parseInteger reads a whole number exactly. A float64 round trip would change an int64 above 2^53,
// so a whole number never goes through one.
func parseInteger(value any) (int64, bool) {
	switch x := value.(type) {
	case int:
		return int64(x), true
	case int64:
		return x, true
	case uint64:
		return int64(x), x <= math.MaxInt64
	case float64:
		return int64(x), x == math.Trunc(x) && math.Abs(x) <= 1<<53 // exact only up to 2^53
	case json.Number:
		n, err := x.Int64()
		return n, err == nil
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		return n, err == nil
	}
	return 0, false
}

// numberCR is the CR value of a number: a whole number as an exact int64, and any other number in the
// spelling that a resource.Quantity admits.
func numberCR(value any) (any, bool) {
	if n, ok := parseInteger(value); ok {
		return n, true
	}
	n, ok := parseNumber(value)
	if !ok {
		return nil, false
	}
	return quantityValue(n), true
}

// ruleText is the text that a knob rule compares: a number in the Quantity spelling, so 0.5 and
// "0.5" are the same value.
func ruleText(f *crField, value any) string {
	if f.typ != nil && f.typ.Kind == model.Number {
		if n, ok := numberCR(value); ok {
			return valueText(n)
		}
	}
	return valueText(value)
}

// crObject turns an API object into the CR object of the struct t.
func crObject(t *crType, api any) (any, bool) {
	fields, ok := api.(map[string]any)
	if !ok || t == nil {
		return nil, false
	}
	out := &omap{}
	for _, f := range t.Fields {
		value, set := fields[f.API]
		if !set {
			continue
		}
		if !plainForm(f) {
			return nil, false
		}
		v, ok := crValue(f, f.typ, value)
		if !ok {
			return nil, false
		}
		out.set(f.JSON, v)
	}
	if len(out.keys) != len(fields) {
		return nil, false // a key that names no field of the struct
	}
	return out, true
}

// conflictKey is the coverage key that a spec sends the field of a conflicts_with knob.
func conflictKey(component string, f *crField) coverageKey {
	return coverageKey{"conflict", component, f.API}
}

// addConflictKeys adds a coverage key for each side of a conflict of the struct (fieldsConflict), so the
// sweep sends each side once. A pair where a side cannot leave the spec (the CR or the API requires
// it) has no keys: the spec always keeps that side, and the other side cannot be sent.
func (c *coverage) addConflictKeys(t *crType, component, path string) {
	shape := func(f *crField) bool { return f.Optional && !knobRequiredByAPI(f) }
	for i, f := range t.Fields {
		for _, other := range t.Fields[i+1:] {
			if !fieldsConflict(t, f, other) || !shape(f) || !shape(other) {
				continue
			}
			for _, side := range []*crField{f, other} {
				c.add(conflictKey(component, side), fmt.Sprintf("the field %s%s, which the API refuses next to %s (component %s)", path, side.JSON, map[bool]string{true: other.JSON, false: f.JSON}[side == f], component))
			}
		}
	}
}

// fieldsConflict says that the API refuses the two fields together: a conflicts_with knob names one
// of them on the other, or their requires knobs need different values of one sibling. Two arms of
// one oneOf never meet, so their requires entries do not make a conflict.
func fieldsConflict(t *crType, f, other *crField) bool {
	if f.iac != nil && slices.Contains(f.iac.ConflictsWith, other.API) || other.iac != nil && slices.Contains(other.iac.ConflictsWith, f.API) {
		return true
	}
	if f.iac == nil || other.iac == nil || sameOneOf(t, f, other) {
		return false
	}
	for _, r := range f.iac.Requires {
		for _, o := range other.iac.Requires {
			if r.Field == o.Field && statesValue(r) && statesValue(o) && !slices.ContainsFunc(allowedValues(r), func(want any) bool {
				return slices.ContainsFunc(allowedValues(o), func(got any) bool { return reflect.DeepEqual(want, got) })
			}) {
				return true
			}
		}
	}
	return false
}

// sameOneOf says that the two fields are arms of one oneOf group of the struct.
func sameOneOf(t *crType, f, other *crField) bool {
	return slices.ContainsFunc(t.groups, func(g model.OneOfGroup) bool {
		return slices.Contains(g.Arms, f.API) && slices.Contains(g.Arms, other.API)
	})
}

// allowedValues lists the values of the sibling that a requires entry allows, or nil for any value.
func allowedValues(r model.IaCRequires) []any {
	if r.HasEquals {
		return []any{r.Equals}
	}
	return r.EqualsAny
}

// knobRequiredByAPI says that the API refuses a create without the field, so the minimal spec sets it.
func knobRequiredByAPI(f *crField) bool { return f.iac != nil && f.iac.RequiredByAPI }

// knobUntestable lists the enum values that a value_requires knob marks untestable, as coverage keys.
func knobUntestable(f *crField) []coverageKey {
	if f.iac == nil || f.enum == nil {
		return nil
	}
	var keys []coverageKey
	for _, e := range f.iac.ValueRequires {
		if e.Untestable != "" {
			keys = append(keys, coverageKey{"enum", f.enum.schema, e.Value})
		}
	}
	return keys
}

// skipUntestable marks the enum values that a knob marks untestable as skipped, unless a when entry
// of e2e.yaml gives the value a config: the file wins over the knob.
func (c *coverage) skipUntestable(root *crType) {
	named := c.whenNamed()
	var walk func(t *crType, seen map[*crType]bool)
	walk = func(t *crType, seen map[*crType]bool) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		for _, f := range t.Fields {
			for _, key := range knobUntestable(f) {
				if !named[key] {
					c.skipped[key] = true
				}
			}
			walk(f.object, seen)
		}
	}
	walk(root, map[*crType]bool{})
}

// whenNamed returns the enum values and arms that a when entry gives a config.
func (c *coverage) whenNamed() map[coverageKey]bool {
	named := map[coverageKey]bool{}
	for _, entry := range c.whens {
		for _, choice := range entry.choices {
			for _, option := range choice.options {
				named[option.key] = true
			}
		}
	}
	return named
}

// applyKnobRules changes the object that object() made so that it keeps the rules of the knobs
// (requires, value_requires, conflicts_with, one arm of each oneOf), with the cheapest changes. See
// knobsearch.go for the search and what each change costs. A field that e2e.yaml or a when entry
// sets is never changed. It fails when no object keeps the rules.
func (v *sampleValues) applyKnobRules(t *crType, prefix string, out *omap, full bool) error {
	if v.record && v.cov != nil {
		// e2e.yaml sets one side of a conflict, so no spec sends the other side.
		for i, f := range t.Fields {
			for _, other := range t.Fields[i+1:] {
				if out.get(f.JSON) != nil && out.get(other.JSON) != nil && fieldsConflict(t, f, other) &&
					(v.fileTouches(prefix+f.JSON) || v.fileTouches(prefix+other.JSON)) {
					v.cov.skipped[conflictKey(v.cov.owner[t], f)] = true
					v.cov.skipped[conflictKey(v.cov.owner[t], other)] = true
				}
			}
		}
	}
	if err := newKnobSearch(v, t, prefix, out, full).settle(); err != nil {
		return err
	}
	if v.record {
		for _, f := range t.Fields {
			if key := conflictKey(v.cov.owner[t], f); v.cov.label[key] != "" && out.get(f.JSON) != nil {
				v.cov.mark(key)
			}
		}
	}
	return nil
}

// checkLiteral fails when a value that a knob states (an example, or a value that a requires knob
// names) is one that the CRD or the API refuses: it breaks a limit of the contract, or, in an object, a
// knob rule, a oneOf, or a field that the object needs. The spec sends the value as it is, so no rule
// fixes it. In a list or a map of objects, each item is an object of its own.
func (v *sampleValues) checkLiteral(f *crField, path string, value any) error {
	if value == nil {
		return nil
	}
	if problem := limitProblem(f, f.typ, value); problem != "" {
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
			msg: "the x-coralogix-iac value of the field " + problem + ": fix the knob, or set the value in " + e2eFileName}
	}
	for _, object := range entryObjects(f, value) {
		if err := v.checkLiteralObject(f.object, path, object); err != nil {
			return err
		}
	}
	return nil
}

// limitProblem says how a value breaks a limit of its contract type: a length, a pattern, a bound, an
// item count, a repeated item of a set or of a list-map key, or a date-time that does not parse. It
// returns "" when the value keeps every limit. Objects are checked by checkLiteralObject.
func limitProblem(f *crField, t *model.Type, value any) string {
	if t == nil || value == nil {
		return ""
	}
	switch t.Kind {
	case model.String:
		s, _ := value.(string)
		n := int64(utf8.RuneCountInString(s))
		switch {
		case t.MinLength != nil && n < *t.MinLength:
			return fmt.Sprintf("%q is shorter than %d", s, *t.MinLength)
		case t.MaxLength != nil && n > *t.MaxLength:
			return fmt.Sprintf("%q is longer than %d", s, *t.MaxLength)
		case t.Format == "date-time":
			if _, err := time.Parse(time.RFC3339, s); err != nil {
				return fmt.Sprintf("%q is not an RFC 3339 date-time", s)
			}
		case t.Pattern != "":
			if re, err := regexp.Compile(t.Pattern); err == nil && !re.MatchString(s) {
				return fmt.Sprintf("%q does not match the pattern %s", s, t.Pattern)
			}
		}
	case model.Integer, model.Number:
		n, ok := parseNumber(value)
		switch {
		case !ok && f.intNames == nil:
			return fmt.Sprintf("%v is not a number", value)
		case ok && t.Minimum != nil && n < *t.Minimum:
			return fmt.Sprintf("%v is below the minimum %v", value, *t.Minimum)
		case ok && t.Maximum != nil && n > *t.Maximum:
			return fmt.Sprintf("%v is above the maximum %v", value, *t.Maximum)
		}
	case model.List, model.Set:
		items, _ := value.([]any)
		if problem := countProblem(t, len(items), "items"); problem != "" {
			return problem
		}
		seen, keys := map[string]bool{}, map[string]bool{}
		names := listMapKeys(f)
		for _, item := range items {
			text := valueText(item)
			if (t.Kind == model.Set || slices.Contains(f.Markers, "+listType=set")) && seen[text] {
				return "repeats the item " + text + " of a set"
			}
			seen[text] = true
			if object, ok := item.(*omap); ok && len(names) != 0 {
				var key []any
				for _, name := range names {
					key = append(key, object.get(name))
				}
				if text := valueText(key); keys[text] {
					return "repeats the list-map key " + strings.Join(names, ", ") + " " + text
				}
				keys[valueText(key)] = true
			}
			if problem := limitProblem(f, t.Elem, item); problem != "" {
				return problem
			}
		}
	case model.Map:
		entries, _ := value.(*omap)
		if entries == nil {
			return "is not a map"
		}
		if problem := countProblem(t, len(entries.keys), "entries"); problem != "" {
			return problem
		}
		for _, k := range entries.keys {
			if problem := limitProblem(f, t.Elem, entries.get(k)); problem != "" {
				return problem
			}
		}
	case model.Bool, model.Enum, model.Object, model.OneOf:
	}
	return ""
}

func countProblem(t *model.Type, n int, what string) string {
	switch {
	case t.MinItems != nil && int64(n) < *t.MinItems:
		return fmt.Sprintf("has %d %s, below the minimum %d", n, what, *t.MinItems)
	case t.MaxItems != nil && int64(n) > *t.MaxItems:
		return fmt.Sprintf("has %d %s, above the maximum %d", n, what, *t.MaxItems)
	}
	return ""
}

// entryObjects lists the objects of an object field's value: the value itself, each list item, or each
// map entry. A list item and a map entry have the path of the field, as the sample values give them.
func entryObjects(f *crField, value any) []*omap {
	if f.object == nil || f.typ == nil {
		return nil
	}
	var objects []*omap
	add := func(item any) {
		if object, ok := item.(*omap); ok {
			objects = append(objects, object)
		}
	}
	switch f.typ.Kind {
	case model.Object, model.OneOf:
		add(value)
	case model.List, model.Set:
		items, _ := value.([]any)
		for _, item := range items {
			add(item)
		}
	case model.Map:
		if entries, ok := value.(*omap); ok {
			for _, key := range entries.keys {
				add(entries.get(key))
			}
		}
	case model.String, model.Bool, model.Integer, model.Number, model.Enum:
	}
	return objects
}

func (v *sampleValues) checkLiteralObject(t *crType, path string, object *omap) error {
	arm := map[string]bool{}
	for _, g := range t.groups {
		set := 0
		for _, a := range g.Arms {
			arm[a] = true
			if i := slices.IndexFunc(t.Fields, func(f *crField) bool { return f.API == a }); i >= 0 && object.get(t.Fields[i].JSON) != nil {
				set++
			}
		}
		// The CRD admits exactly one arm, or at most one when the group allows none (groupRules).
		if set > 1 || (set == 0 && !g.AllowNone) {
			return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
				msg: fmt.Sprintf("the x-coralogix-iac value of the field sets %d arms of the oneOf %s: fix the knob, or set the value in %s", set, strings.Join(g.Arms, ", "), e2eFileName)}
		}
	}
	for _, child := range t.Fields {
		if object.get(child.JSON) == nil && !arm[child.API] && (!child.Optional || knobRequiredByAPI(child)) {
			return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
				msg: "the x-coralogix-iac value of the field leaves out " + child.JSON + ", which the object needs: fix the knob, or set the value in " + e2eFileName}
		}
		if err := v.checkLiteral(child, path+"."+child.JSON, object.get(child.JSON)); err != nil {
			return err
		}
	}
	if !newKnobSearch(v, t, path+".", object, false).keeps() {
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
			msg: "the x-coralogix-iac value of the field breaks a knob rule of the object: fix the knob, or set the value in " + e2eFileName}
	}
	return nil
}

// statesValue says that a requires entry needs a value of the sibling, not only the sibling.
func statesValue(r model.IaCRequires) bool { return r.HasEquals || len(r.EqualsAny) != 0 }

// valueRequiresNamed returns the value_requires entry of the enum value with the CR name, or nil.
func valueRequiresNamed(f *crField, name string) *model.IaCValueRequires {
	if f.iac == nil || f.enum == nil {
		return nil
	}
	value := enumValueNamed(f.enum, name)
	if value == nil {
		return nil
	}
	for i, e := range f.iac.ValueRequires {
		if e.Value == value.API {
			return &f.iac.ValueRequires[i]
		}
	}
	return nil
}

// inConflict says that a conflicts_with knob of the struct names the field, on either side.
func inConflict(t *crType, f *crField) bool {
	return slices.ContainsFunc(t.Fields, func(other *crField) bool { return other != f && fieldsConflict(t, f, other) })
}

// openConflicts says that a struct at or below t has a conflict key that no spec has sent yet.
func (c *coverage) openConflicts(t *crType, seen map[*crType]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	for _, f := range t.Fields {
		if c.open(conflictKey(c.owner[t], f)) || c.openConflicts(f.object, seen) {
			return true
		}
	}
	return false
}

// sendsNew says that the field with the value sends a key that no spec before this one
// has sent: its conflict key, its arm key, or an enum value or arm of its value.
func (v *sampleValues) sendsNew(t *crType, f *crField, value any) bool {
	// A key that a test needs and no spec before this one sent. The spec in the making has marked its
	// own keys already, so covered cannot tell. A zero value has no key, and a key that is only below a
	// skipped arm is not live.
	unsent := func(key coverageKey) bool {
		return v.cov.live[key] && !v.cov.before[key] && !v.cov.skipped[key]
	}
	if unsent(conflictKey(v.cov.owner[t], f)) {
		return true // only a side of a conflict has a conflict key
	}
	if sameOneOf(t, f, f) && unsent(coverageKey{"arm", v.cov.owner[t], f.API}) {
		return true // the arm itself: its key belongs to the object
	}
	return slices.ContainsFunc(v.cov.literalKeys(f, plainJSON(value)), unsent)
}

// fileTouches says that e2e.yaml, or a when entry in force, sets the path or a path below it.
// A part of a knob example is not a value of the file: a knob rule can change it.
func (v *sampleValues) fileTouches(path string) bool {
	if (v.hasValue(path) && !v.exampleParts[path]) || v.armForcedBelow(path) {
		return true
	}
	below := func(p string) bool { return strings.HasPrefix(p, path+".") }
	for p := range v.file.Values {
		if below(p) {
			return true
		}
	}
	for p := range v.virtual {
		if below(p) && !v.exampleParts[p] {
			return true
		}
	}
	for _, layer := range v.layers {
		for p := range layer.values {
			if below(p) {
				return true
			}
		}
	}
	return false
}

// plainJSON turns a spec value, which can hold ordered objects, into plain maps and lists, the form
// that literalKeys reads.
func plainJSON(value any) any {
	decoder := json.NewDecoder(strings.NewReader(specJSON(value)))
	decoder.UseNumber() // a float64 would change a whole number above 2^53
	var out any
	if err := decoder.Decode(&out); err != nil {
		return value
	}
	return exactNumbers(out)
}

// exactNumbers turns each json.Number of a decoded value into an int64 when it is a whole number that
// fits, and into a float64 otherwise.
func exactNumbers(value any) any {
	switch x := value.(type) {
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n
		}
		n, _ := x.Float64()
		return n
	case []any:
		for i := range x {
			x[i] = exactNumbers(x[i])
		}
	case map[string]any:
		for k, v := range x {
			x[k] = exactNumbers(v)
		}
	}
	return value
}

// specJSON is the JSON text of a spec value, in the field order of the spec.
func specJSON(value any) string {
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(b)
}

// valueText is the text to compare two spec values by. Object keys are sorted at every depth: an omap
// keeps the field order of the contract and a map from e2e.yaml does not, and the same object must
// give the same text. Numbers keep their text.
func valueText(value any) string {
	text := specJSON(value)
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var plain any
	if err := decoder.Decode(&plain); err != nil {
		return text
	}
	if sorted, err := json.Marshal(plain); err == nil {
		return string(sorted)
	}
	return text
}

func enumValueNamed(m *enumMap, name string) *enumValue {
	for i := range m.Values {
		if m.Values[i].Name == name {
			return &m.Values[i]
		}
	}
	return nil
}
