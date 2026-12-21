package generator

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"go.yaml.in/yaml/v4"
)

func enumField(api, schema string, values ...string) *crField {
	m := &enumMap{schema: schema}
	for _, v := range values {
		m.Values = append(m.Values, enumValue{API: strings.ToUpper(v), Name: v})
	}
	return &crField{API: api, JSON: api, GoName: goName(api), Optional: true, enum: m,
		typ: &model.Type{Kind: model.Enum, Schema: schema, EnumZero: "ZERO"}}
}

func enumListField(api, schema string, values ...string) *crField {
	f := enumField(api, schema, values...)
	f.typ = &model.Type{Kind: model.List, Elem: f.typ}
	return f
}

func objectField(api string, kind model.Kind, t *crType) *crField {
	return &crField{API: api, JSON: api, GoName: goName(api), Optional: true, object: t, typ: &model.Type{Kind: kind}}
}

func listOf(f *crField) *crField {
	f.typ = &model.Type{Kind: model.List, Elem: f.typ}
	return f
}

// coverageSpec is a spec with an enum, a list of enums, a oneOf whose arms hold enums, and a list of
// objects that hold a oneOf.
func coverageSpec() *kindData {
	logs := &crType{schema: "LogsQuery", Fields: []*crField{enumField("severity", "Severity", "d", "e")}}
	spans := &crType{schema: "SpansQuery", Fields: []*crField{enumField("agg", "Agg", "p", "q", "r")}}
	query := &crType{schema: "Query", Fields: []*crField{objectField("logs", model.Object, logs), objectField("spans", model.Object, spans)}}
	query.groups = []model.OneOfGroup{{Arms: []string{"logs", "spans"}}}
	armA := &crType{schema: "RuleA", Fields: []*crField{enumField("kind", "KindA", "k1", "k2")}}
	armB := &crType{schema: "RuleB", Fields: []*crField{enumField("level", "Level", "l1")}}
	rule := &crType{schema: "Rule", Fields: []*crField{objectField("a", model.Object, armA), objectField("b", model.Object, armB)}}
	rule.groups = []model.OneOfGroup{{Arms: []string{"a", "b"}}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{
		enumField("mode", "Mode", "a", "b", "c"),
		enumListField("tags", "Tag", "x", "y", "z"),
		objectField("query", model.OneOf, query),
		listOf(objectField("rules", model.Object, rule)),
	}}
	return &kindData{Kind: "Thing", Spec: spec}
}

func specsOf(t *testing.T, d *kindData, file *e2eFile) ([][]sweepCopy, *sampleValues, error) {
	t.Helper()
	v := &sampleValues{file: file, used: map[string]bool{}}
	_, _, steps, err := v.specs(d)
	return steps, v, err
}

func stepsJSON(t *testing.T, steps [][]sweepCopy) string {
	t.Helper()
	var specs [][]*omap
	for _, step := range steps {
		var copies []*omap
		for _, c := range step {
			copies = append(copies, c.spec)
		}
		specs = append(specs, copies)
	}
	data, err := json.Marshal(specs)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func wantShapeCode(t *testing.T, err error, code string) {
	t.Helper()
	_ = shapeOf(t, err, code)
}

func shapeOf(t *testing.T, err error, code string) *shapeError {
	t.Helper()
	var shape *shapeError
	if !errors.As(err, &shape) || shape.code != code {
		t.Fatalf("want %s, got %v", code, err)
	}
	return shape
}

func TestSweepReachesEveryValueAndArm(t *testing.T) {
	t.Parallel()
	steps, v, err := specsOf(t, coverageSpec(), &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	if missing := v.cov.missing(); len(missing) != 0 {
		t.Fatalf("the sweep left %v", missing)
	}
	all := stepsJSON(t, steps)
	// An enum list gets every open value in one list.
	if !strings.Contains(all, `"tags":["y","z"]`) && !strings.Contains(all, `"tags":["x","y","z"]`) {
		t.Errorf("enum list items must go into one list: %s", all)
	}
	// A list of objects takes items while each item adds coverage.
	if !strings.Contains(all, `"rules":[{"b"`) && !strings.Contains(all, `"rules":[{"a"`) {
		t.Errorf("rules missing: %s", all)
	}
	for _, want := range []string{`"spans"`, `"logs"`, `"agg":"r"`, `"level":"l1"`} {
		if !strings.Contains(all, want) && want != `"logs"` {
			t.Errorf("no step sends %s: %s", want, all)
		}
	}
}

func TestSweepArmsDoNotStarve(t *testing.T) {
	t.Parallel()
	// Step 0 sets the first arm (logs). The arm with more open values must not wait behind it.
	steps, v, err := specsOf(t, coverageSpec(), &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	if !v.cov.covered[coverageKey{"arm", "Query", "spans"}] || !v.cov.covered[coverageKey{"arm", "Query", "logs"}] {
		t.Fatal("an arm was not covered")
	}
	if len(steps) > 3 {
		t.Errorf("the sweep needs %d steps for 3 enum values under one arm: %s", len(steps), stepsJSON(t, steps))
	}
}

func TestSweepUsesCopiesForARootOneOf(t *testing.T) {
	t.Parallel()
	d := coverageSpec()
	armA := &crType{schema: "RootA", Fields: []*crField{enumField("kind", "RootKindA", "k1")}}
	armB := &crType{schema: "RootB", Fields: []*crField{enumField("kind", "RootKindB", "k2")}}
	d.Spec = &crType{Name: "ThingSpec", Fields: []*crField{objectField("a", model.Object, armA), objectField("b", model.Object, armB)}}
	d.Spec.groups = []model.OneOfGroup{{Arms: []string{"a", "b"}}}
	steps, _, err := specsOf(t, d, &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 1 || len(steps[0]) != 1 {
		t.Fatalf("step 0 sets arm a; one copy with arm b covers the rest: %s", stepsJSON(t, steps))
	}
	if !strings.Contains(stepsJSON(t, steps), `"b"`) {
		t.Errorf("the copy must set arm b: %s", stepsJSON(t, steps))
	}
}

func TestFixedValueCoversOnlyWhatItSends(t *testing.T) {
	t.Parallel()
	file := &e2eFile{Values: map[string]any{"query": map[string]any{"spans": map[string]any{"agg": "p"}}, "mode": "a"}}
	_, _, err := specsOf(t, coverageSpec(), file)
	shape := shapeOf(t, err, codeE2ECoverageMissing)
	for _, want := range []string{
		"the oneOf arm logs of query (component Query)",
		"the value Q of query.spans.agg (component Agg)",
		"the value R of query.spans.agg (component Agg)",
		"the value B of mode (component Mode)",
		"the value C of mode (component Mode)",
	} {
		if !strings.Contains(shape.msg, want) {
			t.Errorf("the guard must name %q:\n%s", want, shape.msg)
		}
	}
	for _, covered := range []string{"the oneOf arm spans of query", "the value P of query.spans.agg", "the value A of mode"} {
		if strings.Contains(shape.msg, covered) {
			t.Errorf("the fixed value sends %q: the guard must not name it:\n%s", covered, shape.msg)
		}
	}
}

func TestGuardCountsEnumListItems(t *testing.T) {
	t.Parallel()
	file := &e2eFile{Values: map[string]any{"tags": []any{"x"}}}
	_, _, err := specsOf(t, coverageSpec(), file)
	shape := shapeOf(t, err, codeE2ECoverageMissing)
	if !strings.Contains(shape.msg, "the value Y of tags (component Tag)") || strings.Contains(shape.msg, "the value X of tags") {
		t.Errorf("the guard must name the open list items only:\n%s", shape.msg)
	}
}

func TestSkipsRemoveValuesAndArmsFromTheGuardAndTheSweep(t *testing.T) {
	t.Parallel()
	file := &e2eFile{
		SkipValues:  map[string]e2eSkipValues{"Mode": {Values: []string{"B"}, Reason: "the API rejects it"}},
		SkipChoices: map[string]e2eSkipChoices{"Query": {Choices: []string{"spans"}, Reason: "the team has no span data"}},
	}
	steps, v, err := specsOf(t, coverageSpec(), file)
	if err != nil {
		t.Fatal(err)
	}
	all := stepsJSON(t, steps)
	if strings.Contains(all, `"spans"`) || strings.Contains(all, `"mode":"b"`) {
		t.Errorf("a skipped value or arm must not be sent: %s", all)
	}
	if v.cov.covered[coverageKey{"enum", "Mode", "B"}] {
		t.Error("a skip must not count as covered")
	}
	if !strings.Contains(all, `"mode":"c"`) {
		t.Errorf("the other values must still be sent: %s", all)
	}
}

func TestSkipThatNamesNothingIsUnused(t *testing.T) {
	t.Parallel()
	for name, file := range map[string]*e2eFile{
		"enum component": {SkipValues: map[string]e2eSkipValues{"Nope": {Values: []string{"A"}, Reason: "r"}}},
		"enum value":     {SkipValues: map[string]e2eSkipValues{"Mode": {Values: []string{"NOPE"}, Reason: "r"}}},
		"zero value":     {SkipValues: map[string]e2eSkipValues{"Mode": {Values: []string{"ZERO"}, Reason: "r"}}},
		"group":          {SkipChoices: map[string]e2eSkipChoices{"Nope": {Choices: []string{"a"}, Reason: "r"}}},
		"arm":            {SkipChoices: map[string]e2eSkipChoices{"Query": {Choices: []string{"nope"}, Reason: "r"}}},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := specsOf(t, coverageSpec(), file)
			wantShapeCode(t, err, codeE2ESkipUnused)
		})
	}
}

func TestSkipNeedsAReasonAndAValue(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{
		"no reason":  "skipValues:\n  Mode: {values: [A]}\n",
		"no values":  "skipValues:\n  Mode: {reason: r}\n",
		"no choices": "skipChoices:\n  Query: {reason: r}\n",
		"no reason2": "skipChoices:\n  Query: {choices: [spans]}\n",
		"blank":      "skipValues:\n  Mode: {values: [A], reason: ' '}\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), e2eFileName)
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := readE2E(path)
			wantShapeCode(t, err, codeE2EInvalid)
		})
	}
	var file e2eFile
	if err := yaml.Unmarshal([]byte("skipValues:\n  Mode: {values: [A], reason: ok}\n"), &file); err != nil || file.SkipValues["Mode"].Reason != "ok" {
		t.Fatalf("the skip keys must decode: %v", err)
	}
}

func TestOmittedFieldIsNotAnExemption(t *testing.T) {
	t.Parallel()
	file := &e2eFile{Omit: []string{"mode"}}
	_, _, err := specsOf(t, coverageSpec(), file)
	shape := shapeOf(t, err, codeE2ECoverageMissing)
	if !strings.Contains(shape.msg, "the value A of mode (component Mode)") {
		t.Errorf("an omitted field must not hide its values:\n%s", shape.msg)
	}
}

// The offline conversion check needs to know what each spec sends: the sweep records the keys of every copy.
func TestEachSpecRecordsWhatItSends(t *testing.T) {
	t.Parallel()
	steps, v, err := specsOf(t, coverageSpec(), &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(v.fullKeys, coverageKey{"enum", "Mode", "A"}) || !slices.Contains(v.fullKeys, coverageKey{"arm", "Query", "logs"}) {
		t.Errorf("the full spec sends the first value and the first arm: %v", v.fullKeys)
	}
	seen := map[coverageKey]bool{}
	for _, key := range v.fullKeys {
		seen[key] = true
	}
	for _, step := range steps {
		for _, c := range step {
			if len(c.keys) == 0 {
				t.Errorf("a copy must add coverage: %s", c.spec.json())
			}
			for _, key := range c.keys {
				seen[key] = true
			}
		}
	}
	for _, key := range v.cov.universe {
		if !seen[key] {
			t.Errorf("no spec records %v", key)
		}
	}
	if got := v.cov.expectations([]coverageKey{{"enum", "Mode", "A"}, {"arm", "Query", "logs"}}); !slices.Equal(got, []string{`"\"A\""`, `"\"logs\":"`}) {
		t.Errorf("expectations = %v", got)
	}
}

// An arm counts only when its field is in the spec. An omit can drop a selected arm, and the
// guard must then name it.
func TestOmittedArmIsNotCovered(t *testing.T) {
	t.Parallel()
	armA := &crType{schema: "ArmA"}
	armB := &crType{schema: "ArmB"}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{
		objectField("a", model.Object, armA), objectField("b", model.Object, armB),
	}}}
	d.Spec.groups = []model.OneOfGroup{{Arms: []string{"a", "b"}, AllowNone: true}}
	_, _, err := specsOf(t, d, &e2eFile{Omit: []string{"a", "b"}})
	shape := shapeOf(t, err, codeE2ECoverageMissing)
	for _, want := range []string{"the oneOf arm a of the spec", "the oneOf arm b of the spec"} {
		if !strings.Contains(shape.msg, want) {
			t.Errorf("the guard must name %q:\n%s", want, shape.msg)
		}
	}
	// Without the omit, the same spec is fully covered.
	if _, _, err := specsOf(t, d, &e2eFile{}); err != nil {
		t.Fatalf("an emitted arm must count: %v", err)
	}
}

// The values below a skipped arm can never be sent. They must not count when the sweep ranks arms,
// or an arm that holds them wins every time and starves the reachable arms.
func TestSkippedSubtreeDoesNotStarveReachableArms(t *testing.T) {
	t.Parallel()
	deep := &crType{schema: "Deep", Fields: []*crField{enumField("level", "Level", "l1", "l2", "l3", "l4", "l5", "l6")}}
	inner := &crType{schema: "Inner", Fields: []*crField{objectField("deep", model.Object, deep), objectField("shallow", model.Object, &crType{schema: "Shallow"})}}
	inner.groups = []model.OneOfGroup{{Arms: []string{"deep", "shallow"}}}
	left := &crType{schema: "Left", Fields: []*crField{objectField("inner", model.OneOf, inner)}}
	right := &crType{schema: "Right", Fields: []*crField{enumField("agg", "RightAgg", "p", "q", "r")}}
	root := &crType{schema: "Root", Fields: []*crField{objectField("left", model.Object, left), objectField("right", model.Object, right)}}
	root.groups = []model.OneOfGroup{{Arms: []string{"left", "right"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{objectField("root", model.OneOf, root)}}}
	file := &e2eFile{SkipChoices: map[string]e2eSkipChoices{"Inner": {Choices: []string{"deep"}, Reason: "no data"}}}
	_, v, err := specsOf(t, d, file)
	if err != nil {
		t.Fatalf("the values of the reachable arm must all be sent: %v", err)
	}
	if missing := v.cov.missing(); len(missing) != 0 {
		t.Fatalf("left %v", missing)
	}
}

// An allow-none group whose arms are all skipped stays empty. The skip says that no test may send
// the arms, so the fallback of a required group must not apply.
func TestAllowNoneGroupStaysEmptyWhenEveryArmIsSkipped(t *testing.T) {
	t.Parallel()
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{
		objectField("a", model.Object, &crType{schema: "ArmA"}), objectField("b", model.Object, &crType{schema: "ArmB"}),
	}}}
	d.Spec.groups = []model.OneOfGroup{{Arms: []string{"a", "b"}, AllowNone: true}}
	file := &e2eFile{SkipChoices: map[string]e2eSkipChoices{"Thing": {Choices: []string{"a", "b"}, Reason: "no arm passes the API"}}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	full, _, steps, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	if got := full.json(); strings.Contains(got, `"a"`) || strings.Contains(got, `"b"`) {
		t.Errorf("the full spec must send no skipped arm: %s", got)
	}
	if len(steps) != 0 {
		t.Errorf("no copy has anything to add: %s", stepsJSON(t, steps))
	}
	// A group that needs an arm still gets one.
	d.Spec.groups = []model.OneOfGroup{{Arms: []string{"a", "b"}}}
	v = &sampleValues{file: file, used: map[string]bool{}}
	full, _, _, err = v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(full.json(), `"a"`) {
		t.Errorf("a required group needs an arm: %s", full.json())
	}
}

// An alias maps a CR spelling to another business value. The conversion sends the target, so the
// sweep counts the target and the offline test expects it.
func TestAliasCountsTheValueThatIsSent(t *testing.T) {
	t.Parallel()
	priority := enumField("priority", "Priority", "low", "pager")
	priority.enum.Values[0].Send = "PAGER" // low is aliased to pager
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{priority}}}

	_, _, err := specsOf(t, d, &e2eFile{})
	shape := shapeOf(t, err, codeE2ECoverageMissing)
	if !strings.Contains(shape.msg, "the value LOW of priority") {
		t.Errorf("no spelling sends LOW, so the guard must name it:\n%s", shape.msg)
	}

	file := &e2eFile{SkipValues: map[string]e2eSkipValues{"Priority": {Values: []string{"LOW"}, Reason: "the alias sends PAGER"}}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	if _, _, _, err := v.specs(d); err != nil {
		t.Fatalf("a skip of the aliased value must pass: %v", err)
	}
	if !slices.Contains(v.fullKeys, coverageKey{"enum", "Priority", "PAGER"}) || slices.Contains(v.fullKeys, coverageKey{"enum", "Priority", "LOW"}) {
		t.Errorf("the full spec sends PAGER, not LOW: %v", v.fullKeys)
	}
}

// A trial list item that adds nothing is dropped. It must not leave its keys behind: the offline
// test expects every recorded key in the Create request, and a dropped item is not in it.
func TestDroppedTrialItemLeavesNoKeysBehind(t *testing.T) {
	t.Parallel()
	choice := &crType{schema: "Choice", Fields: []*crField{objectField("a", model.Object, &crType{schema: "ChoiceA"}), objectField("b", model.Object, &crType{schema: "ChoiceB"})}}
	choice.groups = []model.OneOfGroup{{Arms: []string{"a", "b"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{listOf(objectField("choices", model.Object, choice))}}}
	steps, _, err := specsOf(t, d, &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) == 0 {
		t.Fatal("arm b needs a copy")
	}
	for _, step := range steps {
		for _, c := range step {
			spec := c.spec.json()
			for _, key := range c.keys {
				if key.kind == "arm" && !strings.Contains(spec, `"`+key.name+`"`) {
					t.Errorf("the copy records %s as sent, but its spec has no such arm: %s", key.name, spec)
				}
			}
		}
	}
}

// A value or an arm that e2e.yaml skips stays out of the live tests, and an offline copy of the
// coverage test still sends it: CRD admission and the Create request need no account.
func TestOfflineCoverageSendsWhatE2ESkips(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	coverage := readGenerated(t, root, controllerDir+"/thing_coverage_test.go")
	offline := coverage[strings.Index(coverage, `name: "offline copy 1"`):]
	for _, want := range []string{`"priority": "pagerDutyIncidents"`, `"queue": {`, `"\"THING_PRIORITY_PAGER_DUTY_INCIDENTS\"",`, `"\"queue\":",`} {
		if !strings.Contains(offline, want) {
			t.Errorf("the offline copy has no %s", want)
		}
	}
	live := readGenerated(t, root, "tests/e2e/thing_generated_test.go")
	for _, skipped := range []string{"pagerDutyIncidents", `"queue"`, "offline copy"} {
		if strings.Contains(live, skipped) {
			t.Errorf("the live test sends %s, which e2e.yaml skips", skipped)
		}
	}
}

// A when entry couples the field that holds a oneOf: the sweep picks its arms only through entries.
// An arm that e2e.yaml skips and that no entry names still reaches an offline copy, alone, so the
// offline test and the upgrade dry run, which reads the offline copies, check it.
func TestOfflineCoverageSendsASkippedArmOfACoupledField(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	path := filepath.Join(root, kindsDir, "thing", e2eFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	when := "when:\n  - match: {config: http}\n    set: {config.http.endpoint: https://example.com/hook}\n"
	if err := os.WriteFile(path, append(data, when...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	coverage := readGenerated(t, root, controllerDir+"/thing_coverage_test.go")
	i := strings.Index(coverage, `name: "offline copy 1"`)
	if i < 0 {
		t.Fatal("the coverage test has no offline copy")
	}
	if !strings.Contains(coverage[i:], `"queue": {`) {
		t.Error("no offline copy sends the skipped arm queue")
	}
	if strings.Contains(coverage, "the oneOf arm queue") {
		t.Error("the coverage test lists queue as a value that no offline copy can send")
	}
	if live := readGenerated(t, root, "tests/e2e/thing_generated_test.go"); strings.Contains(live, `"queue"`) {
		t.Error("the live test sends queue, which e2e.yaml skips")
	}
}

// The full spec and the sample take the data of the when entries that their own values match, as a
// sweep copy does. Here every spec that sends the arm http, the full spec included, sends quota 7.
func TestFullSpecTakesTheWhenDataThatItMatches(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	path := filepath.Join(root, kindsDir, "thing", e2eFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	when := "when:\n  - match: {config: http}\n    set: {quota: 7}\n"
	if err := os.WriteFile(path, append(data, when...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	sample := readGenerated(t, root, "config/samples/v1alpha1/generated/thing.yaml")
	if !strings.Contains(sample, "http:") || !strings.Contains(sample, "quota: 7") {
		t.Errorf("the sample sends http, so it must send quota 7:\n%s", sample)
	}
	for _, spec := range generatedSpecs(t, readGenerated(t, root, "tests/e2e/thing_generated_test.go")) {
		if config, ok := spec["config"].(map[string]any); ok && config["http"] != nil && spec["quota"] != nil && spec["quota"] != float64(7) {
			t.Errorf("a spec sends http without the data of its entry: %v", spec)
		}
	}
}

// generatedSpecs returns the JSON specs of a generated test file.
func generatedSpecs(t *testing.T, source string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, part := range strings.Split(source, "`")[1:] {
		if !strings.HasPrefix(part, "{") {
			continue
		}
		var spec map[string]any
		if json.Unmarshal([]byte(part), &spec) == nil {
			out = append(out, spec)
		}
	}
	return out
}

// A kind without a skip gets no offline copy.
func TestOfflineCoverageNeedsASkip(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	path := filepath.Join(root, kindsDir, "thing", e2eFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if err := os.WriteFile(path, []byte(text[:strings.Index(text, "# A skip leaves")]), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	if coverage := readGenerated(t, root, controllerDir+"/thing_coverage_test.go"); strings.Contains(coverage, "offline copy") {
		t.Error("a kind without a skip has an offline copy")
	}
}

// priorityPair is a spec with two fields of one enum component: from, which an e2e.yaml line fixes,
// and priority, which nothing fixes.
func priorityPair(values ...string) *kindData {
	spec := &crType{Name: "ThingSpec", Fields: []*crField{
		enumField("from", "Priority", values...),
		enumField("priority", "Priority", values...),
	}}
	return &kindData{Kind: "Thing", Spec: spec}
}

// A values line fixes one field of a shared enum. The other field of the enum is still swept, so every
// value is covered with no skip, and a value that the contract adds later is swept in the unfixed field
// with no new line in e2e.yaml.
func TestFixedFieldOfASharedEnumNeedsNoLineForNewValues(t *testing.T) {
	t.Parallel()
	file := func() *e2eFile { return &e2eFile{Values: map[string]any{"from": "p2"}} }
	for _, values := range [][]string{{"p1", "p2", "p3"}, {"p1", "p2", "p3", "p4_added_later"}} {
		steps, v, err := specsOf(t, priorityPair(values...), file())
		if err != nil {
			t.Fatalf("values %v: %v", values, err)
		}
		if missing := v.cov.missing(); len(missing) != 0 {
			t.Fatalf("values %v: the sweep left %v", values, missing)
		}
		all := stepsJSON(t, steps)
		for _, value := range values {
			if value == "p2" || value == values[0] { // p2 is fixed; the first value is in the full spec
				continue
			}
			if !strings.Contains(all, `"priority":"`+value+`"`) {
				t.Errorf("values %v: no step sends priority %s: %s", values, value, all)
			}
		}
		if strings.Contains(all, `"from":"p1"`) || strings.Contains(all, `"from":"p3"`) {
			t.Errorf("values %v: the fixed field must stay p2: %s", values, all)
		}
	}
}

// codesSpec is a list of items with an enum and a bounded integer that the API needs unique in the list.
func codesSpec(kinds ...string) *kindData {
	order := &crField{API: "order", JSON: "order", GoName: "Order", Optional: true, typ: &model.Type{Kind: model.Integer, Minimum: ptr(0.0), Maximum: ptr(100.0)}}
	item := &crType{schema: "Code", Fields: []*crField{enumField("kind", "Kind", kinds...), order}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{listOf(objectField("codes", model.Object, item))}}
	return &kindData{Kind: "Thing", Spec: spec}
}

// distinct on an integer field gives each item of the list another number. A value that the
// contract adds later is swept with no new line, because the numbers do not name the values.
func TestDistinctIntegerGivesEachItemAnotherNumber(t *testing.T) {
	t.Parallel()
	for _, kinds := range [][]string{{"a", "b", "c"}, {"a", "b", "c", "added_later", "added_too"}} {
		steps, v, err := specsOf(t, codesSpec(kinds...), &e2eFile{Distinct: []string{"codes.order"}})
		if err != nil {
			t.Fatalf("kinds %v: %v", kinds, err)
		}
		if missing := v.cov.missing(); len(missing) != 0 {
			t.Fatalf("kinds %v: the sweep left %v", kinds, missing)
		}
		for _, step := range steps {
			for _, c := range step {
				items, _ := c.spec.get("codes").([]any)
				seen := map[int64]bool{}
				for _, item := range items {
					n, ok := item.(*omap).get("order").(int64)
					if !ok || seen[n] {
						t.Fatalf("kinds %v: items %s do not hold distinct integer orders", kinds, specJSON(c.spec))
					}
					seen[n] = true
				}
			}
		}
	}
}

// Without the key the items repeat the number: the key is what makes them differ.
func TestIntegerWithoutDistinctRepeats(t *testing.T) {
	t.Parallel()
	steps, _, err := specsOf(t, codesSpec("a", "b", "c"), &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	if all := stepsJSON(t, steps); strings.Contains(all, `"order":1`) {
		t.Errorf("no key, so no item may count up: %s", all)
	}
}

// distinct refuses a field that is neither an enum nor an integer.
func TestDistinctRefusesAString(t *testing.T) {
	t.Parallel()
	text := &crField{API: "text", JSON: "text", GoName: "Text", Optional: true, typ: &model.Type{Kind: model.String}}
	item := &crType{schema: "Code", Fields: []*crField{text}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{listOf(objectField("codes", model.Object, item))}}}
	_, _, err := specsOf(t, d, &e2eFile{Distinct: []string{"codes.text"}})
	wantShapeCode(t, err, codeE2EDistinctInvalid)
}

// rootEnumSpec is a kind whose only field is an enum with the given values.
func rootEnumSpec(values ...string) *kindData {
	spec := &crType{Name: "ThingSpec", Fields: []*crField{enumField("mode", "Mode", values...)}}
	return &kindData{Kind: "Thing", Spec: spec}
}

// enumValuesOf lists the API values of the enum of the fixture, so a test never holds its own list.
func enumValuesOf(d *kindData) []string {
	var out []string
	for _, v := range d.Spec.Fields[0].enum.Values {
		out = append(out, v.API)
	}
	return out
}

// An API that keeps one resource per team cannot hold two copies at once, and a step creates all
// its copies before it deletes any. A clearActive kind gets one copy per step and still covers
// every value.
func TestClearActiveKindGetsOneCopyPerStep(t *testing.T) {
	t.Parallel()
	d := rootEnumSpec("a", "b", "c", "d")
	file := &e2eFile{ClearActive: &clearActive{Operation: "GetActiveThing", ID: "Thing.Id", Name: "Thing.Name"}}
	steps, v, err := specsOf(t, d, file)
	var shape *shapeError
	if errors.As(err, &shape) && shape.path == e2eFileName+":clearActive" {
		err = nil // the fixture has no SDK operation; the sweep has run by then
	}
	if err != nil {
		t.Fatal(err)
	}
	for i, step := range steps {
		if len(step) != 1 {
			t.Errorf("step %d has %d copies, want 1: %s", i, len(step), stepsJSON(t, steps))
		}
	}
	if missing := v.cov.missing(); len(missing) != 0 {
		t.Fatalf("the sweep left %v", missing)
	}
	if want := len(enumValuesOf(d)) - 1; len(steps) != want { // step 0 sends the first value
		t.Fatalf("want %d steps: %s", want, stepsJSON(t, steps))
	}
}

// Without clearActive a step still packs several copies.
func TestKindWithoutClearActivePacksCopiesIntoOneStep(t *testing.T) {
	t.Parallel()
	d := rootEnumSpec("a", "b", "c", "d")
	steps, v, err := specsOf(t, d, &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	if missing := v.cov.missing(); len(missing) != 0 {
		t.Fatalf("the sweep left %v", missing)
	}
	want := len(enumValuesOf(d)) - 1 // step 0 sends the first value
	if len(steps) != 1 || len(steps[0]) != want {
		t.Fatalf("want 1 step with %d copies: %s", want, stepsJSON(t, steps))
	}
}
