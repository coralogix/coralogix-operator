package generator

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// The manifest of a kind says how each field of the API shows in a custom resource. A tool that
// renders configuration from API data reads it, so it never derives a CR name or an enum spelling on
// its own. The generator writes it from the structures that render the CRD types and the
// conversions (kindData, crField, enumMap), so the three cannot disagree.
//
// The conversion goes from the CR to the API only. A manifest holds the inverse: for each field of
// the API, where the CR holds it and in what shape.

// manifestsDir holds the manifests. The generator owns every .json file in it: a JSON file has no
// room for the generator header.
const manifestsDir = "manifests"

// manifestPath is the path of the manifest of a kind, relative to the operator root.
func manifestPath(kind string) string { return manifestsDir + "/" + kind + ".json" }

// noManifest says that the format cannot hold the shape of a kind. The kind gets no manifest. It
// is not a generator error: the kind is as complete as before.
type noManifest struct {
	path, reason string
}

func (e *noManifest) Error() string { return e.path + ": " + e.reason }

func cannotShow(path, format string, args ...any) error {
	return &noManifest{path: path, reason: fmt.Sprintf(format, args...)}
}

// manifestBuilder walks the model of the resource and the CR types in parallel.
type manifestBuilder struct {
	r       *model.Resource
	file    *overrides.File
	entries []manifest.Field
	// idName is the API field that holds the id of the resource.
	idName string
	// dropped are the dropItemWhen lines that the walk applied.
	dropped map[overrides.Line]bool
	// absent are the absentWhenSet lines that the walk applied, and the entry of each.
	absent map[overrides.Line]int
}

// buildManifest returns the manifest of a kind. A *noManifest error says that the format cannot
// hold the kind. Any other error is a defect of the generator or of an override line.
func buildManifest(r *model.Resource, d *kindData, file *overrides.File) (*manifest.Manifest, error) {
	if file != nil && file.Manifest != nil {
		return nil, cannotShow("manifest.skip", "%s", strings.TrimSpace(file.Manifest.Skip))
	}
	if err := checkKindShape(d, file); err != nil {
		return nil, err
	}
	b := &manifestBuilder{r: r, file: file, idName: r.IDField, dropped: map[overrides.Line]bool{}, absent: map[overrides.Line]int{}}
	if b.idName == "" && r.Singleton {
		// A singleton has no id parameter, and the API names its id "id".
		b.idName = "id"
	}
	if err := b.checkSpecFields(d.Spec); err != nil {
		return nil, err
	}
	arms := armSet(r.Groups)
	have := make([]string, 0, len(r.Fields))
	for _, f := range r.Fields {
		have = append(have, f.Name)
		if err := b.resourceField(f, d.Spec, arms[f.Name]); err != nil {
			return nil, err
		}
	}
	b.skipped(r.Name, "", have)
	for _, line := range file.Lines() {
		if file.Field(line.Component, line.Field).DropItemWhen != nil && !b.dropped[line] {
			return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":" + line.String() + ".dropItemWhen",
				msg: "the field is not a field of the API that the CR leaves out, inside a list item or a map value"}
		}
	}
	if err := b.checkAbsentWhenSet(); err != nil {
		return nil, err
	}
	m := &manifest.Manifest{
		FormatVersion: manifest.FormatVersion,
		Component:     r.Name,
		Target:        manifest.Target{Type: manifest.TargetObject, APIVersion: "coralogix.com/" + d.APIVersion(), Kind: d.Kind},
		Fields:        b.entries,
	}
	if r.Policy.Overwrite {
		// The contract does not say that one write replaces every item, which operations it is,
		// or how a request item is wrapped and named. A renderer needs them to build the model
		// of the resource, so the manifest carries them. A resource that the contract alone
		// describes has no block: its manifest stays readable by a reader of format version 1.
		m.API = manifest.APIOf(r.Policy)
	}
	// A manifest has the lowest format version that holds it, so one that needs no new fact stays
	// readable by a reader of version 1, byte for byte.
	m.FormatVersion = manifest.RequiredVersion(m)
	return m, nil
}

// renderManifest returns the file of the manifest of a kind. When the format cannot hold the
// kind, it returns no file and the reason. A manifest that does not match the model of the resource
// is an error: the generator never writes a wrong manifest.
func renderManifest(v *validated, d *kindData) (data []byte, reason string, err error) {
	m, err := buildManifest(v.resource, d, v.file)
	var skip *noManifest
	if errors.As(err, &skip) {
		return nil, skip.Error(), nil
	}
	if err != nil {
		return nil, "", err
	}
	if report := manifest.Validate(m, v.resource); len(report) != 0 {
		return nil, "", &EligibilityError{Report: located(v.entry, report)}
	}
	data, err = manifest.Write(m)
	if err != nil {
		return nil, "", fmt.Errorf("write the manifest: %w", err)
	}
	return data, "", nil
}

// checkKindShape finds a kind whose CR the format cannot describe as a whole.
func checkKindShape(d *kindData, file *overrides.File) error {
	switch {
	case d.Content != nil:
		return cannotShow("content", "the CR holds the resource as JSON text, which a hook decodes")
	case file != nil && len(file.Spec) != 0:
		return cannotShow("spec", "the CR has fields of its own that a hook reads")
	case file != nil && hasFieldSource(file):
		return cannotShow("api.requestValues", "the CR holds a request value as a spec field")
	case d.IDWrapperField != "":
		return cannotShow("resource.id", "the API holds the id inside a wrapper object, and the format has no path into it")
	case file != nil && len(file.ResponseMapFields()) != 0:
		return cannotShow("responseMap", "the API answers a field as a map from a server id, while the model holds a list, and the format cannot state that change")
	}
	return nil
}

func hasFieldSource(file *overrides.File) bool {
	for _, values := range file.API.RequestValues {
		for _, value := range values {
			if value.Source == "field" {
				return true
			}
		}
	}
	return false
}

// checkSpecFields rejects a CR field that has no field of the API. The manifest would not say
// where it comes from, so a renderer would leave out something that the CR needs.
func (b *manifestBuilder) checkSpecFields(t *crType) error {
	for _, f := range t.Fields {
		if f.synthetic && f.API != "" && f.secretOf == nil {
			return cannotShow(f.JSON, "the CR field has no API field of its own")
		}
	}
	return nil
}

func armSet(groups []model.OneOfGroup) map[string]bool {
	arms := map[string]bool{}
	for _, g := range groups {
		for _, a := range g.Arms {
			arms[a] = true
		}
	}
	return arms
}

// crFieldOf returns the CR field that holds an API field, or nil. A field that has no API property
// of its own (a Secret reference, an ignored field) is never the answer.
func crFieldOf(t *crType, name string) *crField {
	if t == nil {
		return nil
	}
	for _, f := range t.Fields {
		if f.API == name && !f.synthetic && f.secretOf == nil && f.inlineParent == "" {
			return f
		}
	}
	return nil
}

// inlined reports whether the CR shows the fields of the API object name beside the fields of the
// object that holds it (an inline line).
func inlined(t *crType, name string) bool {
	return t != nil && slices.ContainsFunc(t.Fields, func(f *crField) bool { return f.inlineParent == name })
}

// inlineFieldOf returns the CR field that holds a field of the inlined object parent, or nil.
func inlineFieldOf(t *crType, parent, name string) *crField {
	for _, f := range t.Fields {
		if f.inlineParent == parent && f.API == name && !f.synthetic && f.secretOf == nil {
			return f
		}
	}
	return nil
}

// inlineObject adds the entries of an API object whose fields the CR shows beside the fields of its
// owner. The object has an entry of its own, which says that it has no place in the CR. Each field
// below it has its own entry, with the target path in the owner. The fields that the CR does not
// hold are omitted as in any other object.
func (b *manifestBuilder) inlineObject(apiPrefix, targetPrefix, name string, t *model.Type, owner *crType) error {
	path := joinAPIPath(apiPrefix, name)
	if t.Kind != model.Object || t.WrapperPath() != "" {
		return cannotShow(path, "the CR shows the fields of a %s beside its owner", t.Kind)
	}
	b.entries = append(b.entries, manifest.Field{Path: path, Inline: true})
	have := make([]string, 0, len(t.Fields))
	arms := armSet(t.Groups)
	for _, child := range t.Fields {
		have = append(have, child.Name)
		childPath := joinAPIPath(path, child.Name)
		cr := inlineFieldOf(owner, name, child.Name)
		if cr == nil {
			if err := b.omitChild(t, child, childPath); err != nil {
				return err
			}
			continue
		}
		at := len(b.entries)
		if err := b.shown(path, targetPrefix, child.Name, child.Type, cr, arms[child.Name], child.Negated); err != nil {
			return err
		}
		if err := b.absentWhenSet(t.Schema, path, child.Name, at); err != nil {
			return err
		}
	}
	b.skipped(t.Schema, path, have)
	return nil
}

// resourceField adds the entries of a top-level field of the resource.
func (b *manifestBuilder) resourceField(f *model.ResourceField, spec *crType, arm bool) error {
	if len(b.r.CreateFolds(f)) != 0 {
		return cannotShow(f.Name, "createAs folds this field into a flat CR field")
	}
	cr := crFieldOf(spec, f.Name)
	if cr == nil && inlined(spec, f.Name) {
		return b.inlineObject("", "", f.Name, f.Type, spec)
	}
	if cr == nil {
		reason, err := b.omission(b.r.Name, f.Name, f.Name, f.Behavior == model.Computed, b.file.Field(b.r.Name, f.Name))
		if err != nil {
			return err
		}
		b.entries = append(b.entries, manifest.Field{Path: f.Name, Omit: reason})
		return nil
	}
	at := len(b.entries)
	if err := b.shown("", "", f.Name, f.Type, cr, arm, false); err != nil {
		return err
	}
	return b.absentWhenSet(b.r.Name, "", f.Name, at)
}

// omission is the reason that the CR has no field for an API field, or an error when the format
// has no word for it.
func (b *manifestBuilder) omission(component, name, path string, computed bool, line overrides.Field) (string, error) {
	switch {
	case component == b.r.Name && name == b.idName:
		return manifest.OmitIdentity, nil
	case len(line.RequestValueBy) != 0:
		return manifest.OmitFixed, nil
	case line.SetByHook:
		return "", cannotShow(path, "a hook sets the field")
	case computed:
		return manifest.OmitComputed, nil
	case b.keptItemID(path):
		return manifest.OmitComputed, nil
	case b.groupHolds(component, name):
		return "", cannotShow(path, "the CR moves the field into a group")
	}
	return "", cannotShow(path, "the CR has no field for it, and the server does not own it")
}

// keptItemID reports whether the manifest path is the id of an item of a keepItemIDs list. The server
// makes that id, and Update echoes the stored one, so the CR never holds it: a renderer leaves it
// out, as it does for any other id that the server owns. The contract may let Update send the id (an
// optional string), which is why the model does not call it computed. The generator checked the list
// paths against the contract: lists of objects below the resource, with no rename or fold on the way,
// so the list path of the key is the manifest path of the list.
func (b *manifestBuilder) keptItemID(path string) bool {
	if b.file == nil || b.file.KeepItemIDs == nil {
		return false
	}
	for _, list := range b.file.KeepItemIDs.Lists {
		if path == list.List+"[]."+list.ID {
			return true
		}
	}
	return false
}

// groupHolds reports whether a groups line moves the field into a CR object of its own.
func (b *manifestBuilder) groupHolds(component, name string) bool {
	// A kind with no kinds/<kind> directory has no overrides file, and so no groups.
	if b.file == nil {
		return false
	}
	groups := b.file.Types[component].Groups
	if component == b.r.Name {
		groups = b.file.Groups
	}
	for _, g := range groups {
		if slices.Contains(g.Fields, name) {
			return true
		}
	}
	return false
}

// shown adds the entries of a field that the CR holds, and of the fields below it.
func (b *manifestBuilder) shown(apiPrefix, targetPrefix, name string, t *model.Type, cr *crField, arm, negated bool) error {
	path := joinAPIPath(apiPrefix, name)
	if wrapper := t.WrapperPath(); wrapper != "" {
		path += "." + wrapper
	}
	target := joinAPIPath(targetPrefix, cr.JSON)
	if err := checkShape(path, t, cr); err != nil {
		return err
	}
	if cr.refForm == refNamedBackendOnly {
		// The CR holds the id in backendRef.id, beside a name that a read never writes.
		target += ".backendRef.id"
	}
	entry, err := b.facts(path, target, t, cr, arm, negated)
	if err != nil {
		return err
	}
	b.entries = append(b.entries, entry)

	switch t.Kind {
	case model.Object, model.OneOf:
		return b.children(path, target, t, cr.object)
	case model.List, model.Set, model.Map:
		if t.Elem == nil || (t.Elem.Kind != model.Object && t.Elem.Kind != model.OneOf) {
			return nil
		}
		step := "[]"
		if t.Kind == model.Map {
			step = "{}"
		}
		return b.children(elemPath(path+step, t.Elem), target+step, t.Elem, cr.object)
	case model.String, model.Bool, model.Number, model.Integer, model.Enum:
		// A scalar has no field below it.
	}
	return nil
}

// elemPath is the path of an element of a collection. A wrapper object that the API holds around
// each element is part of the path.
func elemPath(path string, elem *model.Type) string {
	if wrapper := elem.WrapperPath(); wrapper != "" {
		path += "." + wrapper
	}
	return path
}

func joinAPIPath(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

// children adds the entries of the fields of an object or a oneOf value.
func (b *manifestBuilder) children(apiPrefix, targetPrefix string, t *model.Type, obj *crType) error {
	if obj == nil {
		return cannotShow(apiPrefix, "the CR has no type for the object")
	}
	if err := b.checkSpecFields(obj); err != nil {
		return err
	}
	arms := armSet(t.Groups)
	have := make([]string, 0, len(t.Fields))
	for _, f := range t.Fields {
		have = append(have, f.Name)
		path := joinAPIPath(apiPrefix, f.Name)
		cr := crFieldOf(obj, f.Name)
		if cr != nil {
			at := len(b.entries)
			if err := b.shown(apiPrefix, targetPrefix, f.Name, f.Type, cr, t.Kind == model.OneOf || arms[f.Name], f.Negated); err != nil {
				return err
			}
			if err := b.absentWhenSet(t.Schema, apiPrefix, f.Name, at); err != nil {
				return err
			}
			continue
		}
		if inlined(obj, f.Name) {
			if err := b.inlineObject(apiPrefix, targetPrefix, f.Name, f.Type, obj); err != nil {
				return err
			}
			continue
		}
		if err := b.omitChild(t, f, path); err != nil {
			return err
		}
	}
	b.skipped(t.Schema, apiPrefix, have)
	return nil
}

// absentWhenSet puts the absentWhenSet line of a field on its entry, which is entry at. The
// siblings are fields of the same object, so their paths share the prefix of the field.
func (b *manifestBuilder) absentWhenSet(component, apiPrefix, name string, at int) error {
	line := overrides.Line{Component: component, Field: name}
	siblings := b.file.Field(component, name).AbsentWhenSet
	if len(siblings) == 0 {
		return nil
	}
	paths := make([]string, 0, len(siblings))
	for _, s := range siblings {
		paths = append(paths, joinAPIPath(apiPrefix, s))
	}
	b.entries[at].AbsentWhenSet = paths
	b.absent[line] = at
	return nil
}

// checkAbsentWhenSet refuses an absentWhenSet line that the walk did not apply, and a sibling that
// is not a field that the CR shows in the same object. A renderer could not read such a rule.
func (b *manifestBuilder) checkAbsentWhenSet() error {
	shown := map[string]bool{}
	for _, e := range b.entries {
		if e.Target != "" {
			shown[e.Path] = true
		}
	}
	for _, line := range b.file.Lines() {
		names := b.file.Field(line.Component, line.Field).AbsentWhenSet
		if len(names) == 0 {
			continue
		}
		path := overrides.FileName + ":" + line.String() + ".absentWhenSet"
		at, ok := b.absent[line]
		if !ok {
			return &shapeError{code: codeOverrideUnused, path: path,
				msg: "the field is not a field that the CR shows"}
		}
		for i, p := range b.entries[at].AbsentWhenSet {
			if !shown[p] {
				return &shapeError{code: codeOverrideInvalid, path: path,
					msg: fmt.Sprintf("%q is not a field of the same object that the CR shows", names[i])}
			}
		}
	}
	return nil
}

// omitChild adds the entry of a field of an object that the CR does not hold.
func (b *manifestBuilder) omitChild(t *model.Type, f *model.Field, path string) error {
	line := b.file.Field(t.Schema, f.Name)
	if line.DropItemWhen != nil {
		if f.Behavior != model.Computed {
			return &shapeError{code: codeOverrideInvalid, path: overrides.FileName + ":" + overrides.Line{Component: t.Schema, Field: f.Name}.String() + ".dropItemWhen",
				msg: "the field is not read-only: the CR can set it, so a renderer cannot drop the item by it"}
		}
		value, err := json.Marshal(line.DropItemWhen)
		if err != nil {
			return fmt.Errorf("%s: write dropItemWhen: %w", path, err)
		}
		b.dropped[overrides.Line{Component: t.Schema, Field: f.Name}] = true
		b.entries = append(b.entries, manifest.Field{Path: path, Omit: manifest.OmitFilter, DropItemWhen: value})
		return nil
	}
	reason, err := b.omission(t.Schema, f.Name, path, f.Behavior == model.Computed, line)
	if err != nil {
		return err
	}
	b.entries = append(b.entries, manifest.Field{Path: path, Omit: reason})
	return nil
}

// skipped adds an entry for each field that a skip line of the policy removed from a component. The
// model has no such field, but the API still sends it, so the manifest says that it is not shown.
func (b *manifestBuilder) skipped(component, prefix string, have []string) {
	if component == "" {
		return
	}
	for _, key := range b.r.Policy.Skip {
		i := strings.LastIndexByte(key, '.')
		if i < 0 || key[:i] != component || slices.Contains(have, key[i+1:]) {
			continue
		}
		reason := manifest.OmitSkipped
		if component == b.r.Name && key[i+1:] == b.idName {
			reason = manifest.OmitIdentity
		}
		path := joinAPIPath(prefix, key[i+1:])
		if slices.ContainsFunc(b.entries, func(f manifest.Field) bool { return f.Path == path }) {
			continue
		}
		b.entries = append(b.entries, manifest.Field{Path: path, Omit: reason})
	}
}

// checkShape rejects the shapes of a CR field that the format has no key for.
func checkShape(path string, t *model.Type, cr *crField) error {
	switch {
	case cr.ref != "" && !backendOnlyID(t, cr):
		return cannotShow(path, "the CR holds the API id as a reference")
	case cr.joinedBy != "" && !joinsString(t):
		return cannotShow(path, "the CR shows an API %s as a list (joinedBy)", t.Kind)
	case cr.intNames != nil:
		return cannotShow(path, "the CR shows an integer as a name (integerNames)")
	case cr.group || cr.fold != nil || cr.armOf != "":
		return cannotShow(path, "the CR moves the field to another place than the API")
	case cr.numericString:
		return cannotShow(path, "the CR shows an API string as an integer (numericString)")
	case t.Keyed != nil || t.Projected != nil:
		return cannotShow(path, "the CR shows a list of objects as a map or as strings")
	case t.WireKind != "" && t.WireKind != t.Kind:
		return cannotShow(path, "the CR shows a %s as a %s", t.WireKind, t.Kind)
	}
	v := valueType(t)
	if v.Kind == model.String && v.Format == "date-time" {
		return cannotShow(path, "the format has no date-time fact")
	}
	if t.Elem != nil && (t.Elem.Kind == model.List || t.Elem.Kind == model.Set || t.Elem.Kind == model.Map) {
		return cannotShow(path, "a collection of collections")
	}
	if t.Elem != nil && len(t.Elem.Wrappers) > 0 && isScalarKind(t.Elem.Kind) {
		return cannotShow(path, "a collection of wrapped values")
	}
	return nil
}

// joinsString reports whether a field is a plain string that a CR can show as the list of its pieces.
func joinsString(t *model.Type) bool {
	return t.Kind == model.String && t.Format != "date-time" && len(t.Wrappers) == 0
}

// refNamedBackendOnly is the ref form whose CR object holds the backend id or name of the target and
// has no arm for a custom resource.
const refNamedBackendOnly = "namedBackendOnly"

// backendOnlyID reports whether a reference is one string id that the CR holds in backendRef.id. The
// id is a plain value of the API at the path of the field, so the manifest says where it goes and
// needs no fact: a renderer never writes the name or a custom resource, which this form has none of.
// A list of ids, an integer id, and the forms with a custom resource arm stay refused.
func backendOnlyID(t *model.Type, cr *crField) bool {
	return cr.refForm == refNamedBackendOnly && t.Kind == model.String && cr.refIDType == "" && !strings.HasPrefix(cr.GoType, "[]")
}

func isScalarKind(k model.Kind) bool {
	return slices.Contains([]model.Kind{model.String, model.Bool, model.Number, model.Integer, model.Enum}, k)
}

// valueType is the type that the scalar facts apply to: the element of a list, set, or map of
// scalars, or the type itself.
func valueType(t *model.Type) *model.Type {
	if (t.Kind == model.List || t.Kind == model.Set || t.Kind == model.Map) && t.Elem != nil && isScalarKind(t.Elem.Kind) {
		return t.Elem
	}
	return t
}

// facts is the entry of a shown field.
func (b *manifestBuilder) facts(path, target string, t *model.Type, cr *crField, arm, negated bool) (manifest.Field, error) {
	entry := manifest.Field{Path: path, Target: target}
	v := valueType(t)

	if t.Kind == model.List || t.Kind == model.Set {
		entry.Collection = manifest.CollectionList
		if t.Kind == model.Set && slices.Contains(cr.Markers, "+listType=set") {
			entry.Collection = manifest.CollectionSet
		}
	}
	if cr.joinedBy != "" {
		// One API string that the CR holds as the list of its pieces. The renderer splits at the
		// separator, so the CR list, which Create and Update join, reads back as it was written.
		entry.JoinedBy = cr.joinedBy
		entry.Collection = manifest.CollectionList
		if slices.Contains(cr.Markers, "+listType=set") {
			entry.Collection = manifest.CollectionSet
		}
		if slices.ContainsFunc(cr.Markers, func(m string) bool { return strings.HasPrefix(m, defaultMarker) }) {
			return entry, cannotShow(path, "a default on a joined string")
		}
		if secretSourceName(cr) != "" {
			return entry, cannotShow(path, "a secret source on a joined string")
		}
		return entry, nil
	}
	if negated {
		if v.Kind != model.Bool {
			return entry, cannotShow(path, "a negation on a %s", v.Kind)
		}
		entry.Negate = true
	}
	switch v.Kind {
	case model.Integer:
		entry.Number = manifest.NumberInt
	case model.Number:
		switch v.Format {
		case "float":
			entry.Number = manifest.NumberFloat32
		case "double":
			entry.Number = manifest.NumberFloat64
		default:
			return entry, cannotShow(path, "a number with format %q", v.Format)
		}
		// The CR holds a number as a resource.Quantity, which writes as a quoted decimal.
		entry.Quoted = true
	case model.Enum:
		enum, err := enumFact(path, v, cr, b.file)
		if err != nil {
			return entry, err
		}
		entry.Enum, entry.EnumRefused = enum.accepted, enum.refused
	case model.String, model.Bool, model.Object, model.OneOf, model.List, model.Set, model.Map:
		// No number or enum fact.
	}
	if sibling := secretSourceName(cr); sibling != "" {
		if v.Kind != model.String {
			return entry, cannotShow(path, "a secret source on a %s", v.Kind)
		}
		entry.Secret = &manifest.Secret{StandIn: manifest.StandInSecretRef, Target: joinAPIPath(parentPath(target), sibling)}
	}

	if def, ok, err := markerDefault(path, t, cr); err != nil {
		return entry, err
	} else if ok {
		if arm {
			return entry, cannotShow(path, "a oneOf arm has a default")
		}
		entry.Default = def
		return entry, nil
	}
	if !arm && writesZero(t, cr, entry.Enum) {
		entry.Absent = manifest.AbsentZero
	}
	return entry, nil
}

// secretSourceName is the CR name of the field that names the Secret that holds the value, or "".
func secretSourceName(cr *crField) string {
	switch {
	case cr.secret != nil:
		return cr.secret.sibling
	case cr.secretRef != "":
		return cr.secretRef
	}
	return ""
}

// parentPath is the path without its last name. A target path never ends in a step.
func parentPath(path string) string {
	i := strings.LastIndexByte(path, '.')
	if i < 0 {
		return ""
	}
	return path[:i]
}

// writesZero reports whether the CR needs a value where the API omits one, and the zero value
// makes a valid CR. A protobuf API leaves out a zero value, an empty list, and an empty
// message. A required CR field would then be missing.
func writesZero(t *model.Type, cr *crField, enum map[string]*string) bool {
	if cr.Optional {
		return false
	}
	switch t.Kind {
	case model.List, model.Set, model.Map:
		return t.MinItems == nil || *t.MinItems <= 0
	case model.Object:
		return cr.object != nil && canBeEmpty(cr.object)
	case model.Enum:
		zero, ok := enum[t.EnumZero]
		return ok && zero != nil
	case model.String, model.Bool, model.Number, model.Integer:
		return t.ZeroValid
	case model.OneOf:
		// A oneOf has no zero value: a missing arm is another choice.
	}
	return false
}

// canBeEmpty reports whether an object with no field set passes the validation of the CRD.
func canBeEmpty(obj *crType) bool {
	if slices.ContainsFunc(obj.Markers, func(m string) bool { return strings.Contains(m, "XValidation") }) {
		return false
	}
	return !slices.ContainsFunc(obj.Fields, func(f *crField) bool { return !f.Optional && !f.synthetic })
}

// enumFacts are the enum and enumRefused facts of a field.
type enumFacts struct {
	accepted map[string]*string
	refused  map[string]string
}

// enumFact maps each API value of an enum to the spelling that the CR shows. It is the inverse of
// the conversion that the generator renders from the same enumMap.
func enumFact(path string, t *model.Type, cr *crField, file *overrides.File) (enumFacts, error) {
	e := cr.enum
	if e == nil {
		return enumFacts{}, cannotShow(path, "the CR has no enum for the field")
	}
	line, _ := file.Enum(t.Schema)
	facts := enumFacts{accepted: map[string]*string{}}
	values := append([]string{}, t.Values...)
	if t.EnumZero != "" {
		values = append(values, t.EnumZero)
	}
	for _, api := range values {
		if reason := rejectedReason(line, api); reason != "" {
			if facts.refused == nil {
				facts.refused = map[string]string{}
			}
			facts.refused[api] = reason
			continue
		}
		i := slices.IndexFunc(e.Values, func(v enumValue) bool { return v.API == api })
		if i < 0 {
			// The CR has no spelling for the value, so no configuration holds it. The only such
			// value that is not rejected is the zero value: the API has no value to say.
			if api != t.EnumZero {
				return enumFacts{}, cannotShow(path, "the enum value %s has no CR spelling", api)
			}
			facts.accepted[api] = nil
			continue
		}
		spelling := e.Values[i].Name
		if send := e.Values[i].Send; send != "" {
			// An alias: the CR accepts this spelling and sends another value. A read shows the
			// spelling of that other value, so the configuration needs no alias.
			j := slices.IndexFunc(e.Values, func(v enumValue) bool { return v.API == send })
			if j < 0 {
				return enumFacts{}, cannotShow(path, "the alias of %s names a value that the CR does not accept", api)
			}
			spelling = e.Values[j].Name
		}
		facts.accepted[api] = &spelling
	}
	return facts, nil
}

func rejectedReason(line overrides.Enum, api string) string {
	i := slices.IndexFunc(line.Rejected, func(r overrides.RejectedValue) bool { return r.Value == api })
	if i < 0 {
		return ""
	}
	return line.Rejected[i].Reason
}

const defaultMarker = "+kubebuilder:default="

// markerDefault reads the Kubernetes default of the CR field. A missing value in the API data
// shows as this default, so the manifest says it, and a renderer writes it.
func markerDefault(path string, t *model.Type, cr *crField) (json.RawMessage, bool, error) {
	i := slices.IndexFunc(cr.Markers, func(m string) bool { return strings.HasPrefix(m, defaultMarker) })
	if i < 0 {
		return nil, false, nil
	}
	raw := strings.TrimPrefix(cr.Markers[i], defaultMarker)
	text := func() (string, error) {
		if s, ok := strings.CutPrefix(raw, "`"); ok {
			if s, ok = strings.CutSuffix(s, "`"); ok {
				return s, nil
			}
		}
		if s, err := strconv.Unquote(raw); err == nil {
			return s, nil
		}
		return "", cannotShow(path, "the default %s is not a string", raw)
	}
	var value any
	switch t.Kind {
	case model.List, model.Set:
		if raw != "{}" {
			return nil, false, cannotShow(path, "the list default %s is not empty", raw)
		}
		value = []any{}
	case model.Map, model.Object, model.OneOf:
		if raw != "{}" {
			return nil, false, cannotShow(path, "the object default %s is not empty", raw)
		}
		value = map[string]any{}
	case model.String, model.Enum, model.Number:
		s, err := text()
		if err != nil {
			return nil, false, err
		}
		value = s
	case model.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, false, cannotShow(path, "the default %s is not a bool", raw)
		}
		value = b
	case model.Integer:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, false, cannotShow(path, "the default %s is not an integer", raw)
		}
		value = n
	default:
		return nil, false, cannotShow(path, "a default on a %s", t.Kind)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, false, fmt.Errorf("%s: write the default: %w", path, err)
	}
	return data, true, nil
}
