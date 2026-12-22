package generator

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// Issue codes of the coverage of the e2e tests.
const (
	codeE2ECoverageMissing = "E2E_COVERAGE_MISSING"
	codeE2ESkipUnused      = "E2E_SKIP_UNUSED"
)

const (
	// A step makes copies of the spec until a copy adds no new value or arm.
	maxCopiesPerStep = 10
	// A list takes items while each item adds coverage.
	maxItemsPerList = 12
	// A step takes at most this many extra list items over all its lists.
	maxExtraItemsPerStep = 20
	// The sweep stops with an error after this many steps.
	maxSweepSteps = 100
	// An uncovered oneOf arm always wins over an arm with only uncovered values below it.
	uncoveredArmWeight = 1000
)

// coverageKey names one thing that a test must send: an accepted enum value, a oneOf arm, or a side of
// a conflictsWith knob. The component is the contract component that holds it, so a component at two
// CR paths counts once.
type coverageKey struct {
	kind      string // "enum", "arm", or "conflict"
	component string
	name      string // the API value of an enum, or the API property of an arm or of a side of a conflict
}

// coverage is the set of enum values and oneOf arms of the spec tree, and the part that tests send.
// It reads the same crType tree that renders the types and the CRD.
type coverage struct {
	universe []coverageKey
	label    map[coverageKey]string
	covered  map[coverageKey]bool
	skipped  map[coverageKey]bool
	// fileSkipped holds the skips of e2e.yaml (skipValues, skipChoices). The live tests never send
	// them; the offline coverage test does (offlineSweep).
	fileSkipped map[coverageKey]bool
	// untestable holds the reason of each value that the untestable knob of the contract skips.
	untestable map[coverageKey]string
	// omitted holds the CR paths of the optional fields with no testable value: no spec sets them. The
	// value says that the offline sweep still does (omits).
	omitted map[string]bool
	// offline is true during the offline sweep.
	offline bool
	// whenNamed holds the keys that a when entry of e2e.yaml names.
	whenNamed map[coverageKey]bool
	owner     map[*crType]string // the contract component of each struct
	whens     []*whenEntry
	// gates holds the onlyWithChoices lines of e2e.yaml.
	gates []*choiceGate
	// spent holds the when entries, by index, whose copy added nothing in the running sweep: the
	// open values that they count cannot be sent, so the planner passes them over.
	spent       map[int]bool
	coupled     map[string]bool // the CR paths that a when entry matches
	coupledKeys map[coverageKey]bool
	// live holds the keys that a test can reach: the ones that are not only below a skipped arm.
	live map[coverageKey]bool
	// sent collects the keys that the spec in the making sends. It is nil when no spec is collected.
	sent map[coverageKey]bool
	// extra counts the list items that the current step added beyond the first.
	extra int
	// crOnly holds the arms that are released CR groups. A request has no key of such an arm: the
	// fields below it are the arms and values that a request holds.
	crOnly map[coverageKey]bool
	// pinned says that e2e.yaml sets or omits the field at a CR path in every spec. A side of a
	// conflict that such a field holds back is not counted: no spec can send it.
	pinned func(path string) bool
}

func newCoverage(d *kindData, file *e2eFile) (*coverage, error) {
	c := &coverage{coupled: map[string]bool{}, coupledKeys: map[coverageKey]bool{}, label: map[coverageKey]string{}, covered: map[coverageKey]bool{}, skipped: map[coverageKey]bool{}, fileSkipped: map[coverageKey]bool{}, owner: map[*crType]string{}, crOnly: map[coverageKey]bool{}}
	c.pinned = pinnedByFile(file)
	c.walk(d.Spec, d.Kind, "", map[*crType]bool{})
	if err := c.readSkips(file); err != nil {
		return nil, err
	}
	c.live = map[coverageKey]bool{}
	c.markLive(d.Spec, map[*crType]bool{})
	if err := c.parseWhen(d.Spec, file.When); err != nil {
		return nil, err
	}
	if err := c.readUntestable(d.Spec, file); err != nil {
		return nil, err
	}
	c.markCoupledKeys(d.Spec)
	// when entries are rules for the values and arms that they name. Each other value or arm of a
	// field that an entry matches gets an entry of its own that sets nothing, so a new contract value
	// or arm needs no new line: the sweep sends it with the base values.
	c.whens = append(c.aloneEntries(d.Spec), c.whens...)
	return c, nil
}

// markLive records the keys that the sweep can reach. It does not enter a skipped arm, so a skip of
// an arm needs no second skip for the values below it.
func (c *coverage) markLive(t *crType, seen map[*crType]bool) {
	if seen[t] {
		return
	}
	seen[t] = true
	component := c.owner[t]
	cut := map[string]bool{}
	for _, g := range t.groups {
		for _, arm := range g.Arms {
			c.live[coverageKey{"arm", component, arm}] = true
			cut[arm] = c.skipped[coverageKey{"arm", component, arm}]
		}
	}
	for _, f := range t.Fields {
		if f.synthetic || cut[f.API] {
			continue
		}
		if key := conflictKey(component, f); c.label[key] != "" {
			c.live[key] = true
		}
		if f.enum != nil {
			for _, v := range f.enum.Values {
				c.live[coverageKey{"enum", f.enum.schema, v.API}] = true
			}
		}
		if f.object != nil {
			c.markLive(f.object, seen)
		}
	}
}

// walk lists the enum values and the oneOf arms below a struct. A struct that two CR paths share is visited once.
func (c *coverage) walk(t *crType, parentComponent, path string, seen map[*crType]bool) {
	if seen[t] {
		return
	}
	seen[t] = true
	component := t.schema
	if component == "" {
		component = parentComponent // the spec, or the struct of a released group
	}
	c.owner[t] = component
	for _, g := range t.groups {
		for _, arm := range g.Arms {
			key := coverageKey{"arm", component, arm}
			c.add(key, fmt.Sprintf("the oneOf arm %s of %s (component %s)", arm, pathLabel(path), component))
			if i := slices.IndexFunc(t.Fields, func(f *crField) bool { return f.API == arm }); i >= 0 && t.Fields[i].group {
				c.crOnly[key] = true
			}
		}
	}
	for _, f := range conflictSides(t, path, c.pinned) {
		c.add(conflictKey(component, f), fmt.Sprintf("the side %s of a conflictsWith knob (component %s)", path+f.JSON, component))
	}
	for _, f := range t.Fields {
		if f.synthetic {
			continue
		}
		child := path + f.JSON
		if f.enum != nil {
			for _, v := range f.enum.Values {
				if v.API == enumZero(f) {
					continue
				}
				c.add(coverageKey{"enum", f.enum.schema, v.API}, fmt.Sprintf("the value %s of %s (component %s)", v.API, child, f.enum.schema))
			}
		}
		if f.object != nil {
			c.walk(f.object, component, child+".", seen)
		}
	}
}

func (c *coverage) add(key coverageKey, label string) {
	if _, ok := c.label[key]; ok {
		return
	}
	c.universe = append(c.universe, key)
	c.label[key] = label
}

func enumZero(f *crField) string {
	if f.typ == nil {
		return ""
	}
	if f.typ.Kind == model.Enum {
		return f.typ.EnumZero
	}
	if f.typ.Elem != nil {
		return f.typ.Elem.EnumZero
	}
	return ""
}

func armJSON(t *crType, api string) string {
	for _, f := range t.Fields {
		if f.API == api {
			return f.JSON
		}
	}
	return api
}

func pathLabel(path string) string {
	if path == "" {
		return "the spec"
	}
	return strings.TrimSuffix(path, ".")
}

// readSkips marks the skipValues and skipChoices of e2e.yaml. A skip names a thing that the tree has.
func (c *coverage) readSkips(file *e2eFile) error {
	for _, component := range sortedKeys(file.SkipValues) {
		for _, value := range file.SkipValues[component].Values {
			key := coverageKey{"enum", component, value}
			if _, ok := c.label[key]; !ok {
				return &shapeError{code: codeE2ESkipUnused, path: e2eFileName + ":skipValues." + component, msg: fmt.Sprintf("the spec has no enum %s with the accepted value %s", component, value)}
			}
			c.skipped[key] = true
			c.fileSkipped[key] = true
		}
	}
	for _, component := range sortedKeys(file.SkipChoices) {
		for _, arm := range file.SkipChoices[component].Choices {
			key := coverageKey{"arm", component, arm}
			if _, ok := c.label[key]; !ok {
				return &shapeError{code: codeE2ESkipUnused, path: e2eFileName + ":skipChoices." + component, msg: fmt.Sprintf("the spec has no oneOf in %s with the arm %s", component, arm)}
			}
			c.skipped[key] = true
			c.fileSkipped[key] = true
		}
	}
	return nil
}

// offlineSweep builds the specs that only the offline coverage test checks: copies that send the
// values and arms that e2e.yaml skips, and the values below a skipped arm. A skip says that the live
// API cannot take the value in the test account; CRD admission and the Create request need no
// account, so the offline test still checks them. The values that the untestable knob of the
// contract skips stay skipped. It returns the copies, and the labels of the skipped values that no
// copy could send, such as a coupled value without a when entry. It gives back the state of the
// coverage when it ends, so the checks of the live specs read the skips as before.
func (c *coverage) offlineSweep(v *sampleValues, d *kindData) ([]sweepCopy, []string, error) {
	if len(c.fileSkipped) == 0 {
		return nil, nil, nil
	}
	skipped, live, covered := maps.Clone(c.skipped), c.live, maps.Clone(c.covered)
	defer func() { c.skipped, c.live, c.covered = skipped, live, covered }()
	for key := range c.fileSkipped {
		delete(c.skipped, key)
	}
	c.live = map[coverageKey]bool{}
	c.markLive(d.Spec, map[*crType]bool{})
	v.record, v.sweeping, c.offline = true, true, true
	steps, err := c.sweep(v, d)
	v.record, v.sweeping, c.offline = false, false, false
	if err != nil {
		return nil, nil, err
	}
	var copies []sweepCopy
	for _, step := range steps {
		copies = append(copies, step...)
	}
	return copies, c.missing(), nil
}

// mark records that a test sends the key.
func (c *coverage) mark(key coverageKey) {
	c.covered[key] = true
	if c.sent != nil {
		c.sent[key] = true
	}
}

// startSpec begins to collect the keys that one spec sends.
func (c *coverage) startSpec() { c.sent = map[coverageKey]bool{} }

// snapshotSent copies the keys that the spec in the making has sent, for a trial that can be dropped.
func (c *coverage) snapshotSent() map[coverageKey]bool {
	if c.sent == nil {
		return nil
	}
	return maps.Clone(c.sent)
}

// restoreSent drops what a dropped trial recorded.
func (c *coverage) restoreSent(snapshot map[coverageKey]bool) {
	if c.sent != nil {
		c.sent = snapshot
	}
}

// coverageSnapshot is what a dropped trial must give back: the covered keys and the sent keys.
type coverageSnapshot struct {
	covered, sent map[coverageKey]bool
}

// snapshot copies the covered keys and the sent keys, for an item that can be dropped after it was made.
func (c *coverage) snapshot() coverageSnapshot {
	return coverageSnapshot{covered: maps.Clone(c.covered), sent: c.snapshotSent()}
}

// restore gives back what a dropped item recorded.
func (c *coverage) restore(s coverageSnapshot) {
	c.covered = s.covered
	c.restoreSent(s.sent)
}

// finishSpec returns the keys that the spec sent, in contract order.
func (c *coverage) finishSpec() []coverageKey {
	var keys []coverageKey
	for _, key := range c.universe {
		if c.sent[key] {
			keys = append(keys, key)
		}
	}
	c.sent = nil
	return keys
}

// literal records what a fixed value of e2e.yaml really sends. A fixed value never exempts the
// other values below it: the guard still names them.
func (c *coverage) literal(f *crField, value any) {
	for _, key := range c.literalKeys(f, value) {
		c.mark(key)
	}
}

// literalKeys lists the enum values and the oneOf arms that a literal value sends.
func (c *coverage) literalKeys(f *crField, value any) []coverageKey {
	var keys []coverageKey
	if f.enum != nil {
		for _, name := range literalStrings(value) {
			for _, v := range f.enum.Values {
				if v.Name == name {
					keys = append(keys, coverageKey{"enum", f.enum.schema, v.sent()})
				}
			}
		}
		return keys
	}
	if f.object == nil {
		return nil
	}
	switch x := value.(type) {
	case []any:
		for _, item := range x {
			keys = append(keys, c.literalObjectKeys(f.object, item)...)
		}
	case map[string]any:
		if f.typ != nil && f.typ.Kind == model.Map {
			for _, item := range x {
				keys = append(keys, c.literalObjectKeys(f.object, item)...)
			}
			return keys
		}
		keys = append(keys, c.literalObjectKeys(f.object, x)...)
	}
	return keys
}

func (c *coverage) literalObjectKeys(t *crType, value any) []coverageKey {
	object, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	var keys []coverageKey
	component := c.owner[t]
	for _, g := range t.groups {
		for _, arm := range g.Arms {
			if _, set := object[armJSON(t, arm)]; set {
				keys = append(keys, coverageKey{"arm", component, arm})
			}
		}
	}
	for _, f := range t.Fields {
		if child, ok := object[f.JSON]; ok {
			if key := conflictKey(component, f); c.label[key] != "" {
				keys = append(keys, key)
			}
			keys = append(keys, c.literalKeys(f, child)...)
		}
	}
	return keys
}

func literalStrings(value any) []string {
	switch x := value.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, item := range x {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// open reports whether a test can still send the key: it is not covered and not skipped.
func (c *coverage) open(key coverageKey) bool {
	return !c.covered[key] && !c.skipped[key]
}

// openBelow counts the open keys of a field: its enum values and everything below it.
func (c *coverage) openBelow(f *crField, seen map[*crType]bool) int {
	n := 0
	if f.enum != nil {
		for _, v := range f.enum.Values {
			if v.API != enumZero(f) && c.open(coverageKey{"enum", f.enum.schema, v.sent()}) {
				n++
			}
		}
	}
	if f.object != nil {
		n += c.openInStruct(f.object, seen)
	}
	return n
}

func (c *coverage) openInStruct(t *crType, seen map[*crType]bool) int {
	if seen[t] {
		return 0
	}
	seen[t] = true
	n := 0
	cut := map[string]bool{} // skipped arms: no test can send what is below them
	for _, g := range t.groups {
		for _, arm := range g.Arms {
			key := coverageKey{"arm", c.owner[t], arm}
			cut[arm] = c.skipped[key]
			if c.open(key) {
				n++
			}
		}
	}
	for _, f := range t.Fields {
		if f.synthetic || cut[f.API] {
			continue
		}
		if key := conflictKey(c.owner[t], f); c.label[key] != "" && c.open(key) {
			n++
		}
		n += c.openBelow(f, seen)
	}
	return n
}

// pickArm returns the API property of the arm that a copy sets. An open arm always wins. Then the
// arm with the most open values below it wins, so no branch starves. A tie takes the first arm.
func (c *coverage) pickArm(t *crType, g model.OneOfGroup, allowed func(arm string) bool) string {
	best, bestScore := "", -1
	for _, arm := range g.Arms {
		key := coverageKey{"arm", c.owner[t], arm}
		if c.skipped[key] || (allowed != nil && !allowed(arm)) {
			continue
		}
		score := 0
		if !c.covered[key] {
			score = uncoveredArmWeight
		}
		if i := slices.IndexFunc(t.Fields, func(f *crField) bool { return f.API == arm }); i >= 0 {
			score += c.openBelow(t.Fields[i], map[*crType]bool{})
		}
		score += c.gateOpen(key)
		if score > bestScore {
			best, bestScore = arm, score
		}
	}
	return best
}

// missing lists what no test sends, in contract order.
func (c *coverage) missing() []string {
	var out []string
	for _, key := range c.universe {
		if c.live[key] && !c.covered[key] && !c.skipped[key] {
			out = append(out, c.label[key])
		}
	}
	return out
}

// guard fails when an accepted value or arm is neither sent nor skipped.
func (c *coverage) guard() error {
	missing := c.missing()
	if len(missing) == 0 {
		return nil
	}
	return &shapeError{code: codeE2ECoverageMissing, path: e2eFileName,
		msg: fmt.Sprintf("no test sends %d accepted values or arms.\nFor each, add a when entry, or add it to skipValues or skipChoices with a reason:\n  %s", len(missing), strings.Join(missing, "\n  "))}
}

// sweepCopy is one spec of a step, with the enum values and the oneOf arms that it sends.
type sweepCopy struct {
	spec *omap
	keys []coverageKey
	// lines are the CR paths that the when entries of the copy set or match, the entries of list
	// items included. The final check reads them as lines of e2e.yaml for this copy only.
	lines []string
}

// sweep builds the extra steps. Step 0, the full spec, has already been recorded. Each step makes
// copies of the spec until a copy adds nothing. The sweep stops at the first step that adds nothing.
func (c *coverage) sweep(v *sampleValues, d *kindData) ([][]sweepCopy, error) {
	copiesPerStep, stepLimit := maxCopiesPerStep, maxSweepSteps
	if v.file != nil && v.file.ClearActive != nil {
		// The API keeps one resource per team: a step creates all its copies at once, so a second
		// copy could not exist. Each copy gets a step, and the step limit grows to match.
		copiesPerStep, stepLimit = 1, maxSweepSteps*maxCopiesPerStep
	}
	var steps [][]sweepCopy
	c.spent = map[int]bool{}
	defer func() { c.spent = nil }()
	for len(c.missing()) != 0 {
		if len(steps) == stepLimit {
			return nil, &shapeError{code: codeE2ECoverageMissing, path: e2eFileName, msg: fmt.Sprintf("the sweep did not finish in %d steps", stepLimit)}
		}
		c.extra = 0
		var step []sweepCopy
		spent := false
		for len(step) < copiesPerStep {
			before := len(c.covered)
			global, items, used := c.planCopy()
			trial, extra := c.snapshot(), c.extra
			spec, keys, lines, err := v.sweepCopy(d, global, items)
			if err != nil {
				return nil, err
			}
			// A copy whose own values match a when entry that it did not plan, such as the default arm
			// of a coupled field, takes the data of that entry, as the full spec does. A field that an
			// onlyWithChoices line allows only with arms that the copy does not take is left out. Both
			// read the finished copy, so the copy is made again, without what the first one recorded.
			for range 3 {
				matched, closed := c.matchedEntries(spec), closedGates(c.gates, spec)
				merge := !global.conflicts(matched) && !global.holds(matched)
				if !merge && len(closed) == 0 {
					break
				}
				c.restore(trial)
				c.extra = extra
				if merge {
					global.merge(matched)
				}
				for path := range closed {
					v.gatedOut[path] = true
				}
				if spec, keys, lines, err = v.sweepCopy(d, global, items); err != nil {
					return nil, err
				}
			}
			v.gatedOut = map[string]bool{}
			if len(c.covered) == before {
				for index := range used {
					c.spent[index] = true
				}
				spent = len(used) != 0
				break
			}
			step = append(step, sweepCopy{spec: spec, keys: keys, lines: lines})
		}
		if len(step) == 0 {
			if spent {
				continue // the entries of the copy are passed over now: plan the step again
			}
			break // the rest cannot be sent: the guard names it
		}
		steps = append(steps, step)
	}
	return steps, nil
}

// sweepCopy builds one copy of the spec with the planned overlays.
func (v *sampleValues) sweepCopy(d *kindData, global *overlay, items map[string][]*overlay) (*omap, []coverageKey, []string, error) {
	v.layers, v.items, v.virtual, v.applied = []*overlay{global}, items, nil, []*overlay{global}
	v.cov.startSpec()
	spec, err := v.object(d.Spec, "", true)
	keys := v.cov.finishSpec()
	lines := overlayPaths(v.applied)
	v.layers, v.items, v.applied = nil, nil, nil
	return spec, keys, lines, err
}

// overlayPaths lists the paths that the overlays set or match: values and arms.
func overlayPaths(overlays []*overlay) []string {
	var out []string
	for _, o := range overlays {
		out = append(out, sortedKeys(o.values)...)
		out = append(out, sortedKeys(o.arms)...)
	}
	return out
}

// expectations returns the Go string literals that a Create request must hold for the keys: the
// API value of an enum as a JSON string, and the API property of an arm as a JSON key.
func (c *coverage) expectations(keys []coverageKey) []string {
	var out []string
	for _, key := range keys {
		if c.crOnly[key] || key.kind == "conflict" {
			continue // a group of the CR, or a side of a conflict: the request holds the fields below it
		}
		if key.kind == "arm" {
			out = append(out, strconv.Quote(`"`+key.name+`":`))
		} else {
			out = append(out, strconv.Quote(`"`+key.name+`"`))
		}
	}
	return out
}
