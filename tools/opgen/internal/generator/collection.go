package generator

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v4"
	"golang.org/x/tools/go/packages"

	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/version"
)

// A collection kind is a custom resource that holds a set of remote objects under stable keys and
// manages them through the bulk operations of the API: one Create, one Replace, and one Delete for
// the whole set. It has no resource in the contract of its own. The items of its spec are the spec of
// another kind, and the API calls are the three bulk operations, so the generator reads the shape
// of the calls from collection.yaml and checks every name against the pinned SDK.
//
// The reconcile loop is not generated. It is internal/controller/coralogix/bulkcollection, which
// the generated controller configures: what depends on the API is the conversion of one item (the
// createItem and replaceItem hooks of the kind) and the three calls with the way their answers
// name the items. The generated controller turns those answers into the normalized form of the
// package.

// collectionAPIVersion is the API version of a collection kind. The item spec can come from the
// package of another version, but the kind itself is v1alpha1.
const collectionAPIVersion = "v1alpha1"

// collectionFileName is the input file of a collection kind, in its directory under kinds/.
const collectionFileName = "collection.yaml"

const (
	codeCollectionInvalid = "COLLECTION_INVALID"
	codeCollectionSDK     = "COLLECTION_SDK_MISMATCH"
)

// collectionFile is the input of a collection kind.
type collectionFile struct {
	// Noun names one item in messages and in the docs of the CRD: "alert" gives "one alert".
	Noun string `yaml:"noun"`
	// Finalizer keeps the released finalizer of the kind when it is not the generated one.
	Finalizer string          `yaml:"finalizer"`
	Items     collectionItems `yaml:"items"`
	// Ignored keeps released fields of the status of an item that the API does not have and this
	// operator no longer sets, as types.<Component>.ignored of a behavior-overrides.yaml does for a
	// field of the spec: each has a type and a doc that says why it has no effect. The CR keeps them,
	// so that stored objects stay valid.
	Ignored map[string]ignoredStatusField `yaml:"ignored"`
	SDK     collectionSDK                 `yaml:"sdk"`
	Create  collectionCreate              `yaml:"create"`
	Replace collectionReplace             `yaml:"replace"`
	Delete  collectionDelete              `yaml:"delete"`
	E2E     collectionE2E                 `yaml:"e2e"`
}

// collectionItems describes the list of the spec.
type collectionItems struct {
	// Field is the name of the list in the spec, such as alerts.
	Field string `yaml:"field"`
	// Min and Max bound the list. The CRD and the reconciler state the same bounds.
	Min int `yaml:"min"`
	Max int `yaml:"max"`
	// Spec is the type of the value of an item.
	Spec itemSpecType `yaml:"spec"`
}

// itemSpecType names the kind whose spec is the value of an item, as {kind, version} does in a ref
// and in the fixtures of an e2e.yaml. The Go type is the <Kind>Spec of the API package of the version.
type itemSpecType struct {
	// Kind is the kind of the custom resource, such as Alert.
	Kind string `yaml:"kind"`
	// Version is the API version of the kind, such as v1beta1.
	Version string `yaml:"version"`
}

// Type is the name of the Go type of the spec, such as AlertSpec.
func (t itemSpecType) Type() string { return t.Kind + "Spec" }

// ignoredStatusField is a released status field of an item that the operator keeps. It has the shape
// of an ignored field of a spec.
type ignoredStatusField struct {
	// Type is bool or string.
	Type string `yaml:"type"`
	// Doc is the doc of the field. It says why the field has no effect. Each line of it is a line of
	// the Go doc.
	Doc string `yaml:"doc"`
}

// legacyStatusField is an ignored status field, as the template of the types writes it.
type legacyStatusField struct {
	Name, Type string
	Doc        []string
}

// collectionSDK names the client of the SDK.
type collectionSDK struct {
	// Package is the directory of the SDK package, such as alert_definitions_service.
	Package string `yaml:"package"`
	// Client is the type of the client, and Accessor the method of the client set that returns it.
	Client   string `yaml:"client"`
	Accessor string `yaml:"accessor"`
}

// collectionCreate describes the bulk Create. The API answers with the created objects in request
// order, without the refused ones, and names each refused item by its index in the request.
type collectionCreate struct {
	// Operation is the method of the client, Request the type of the request, Items the list in the
	// request, and Item the type of an item of the list.
	Operation string `yaml:"operation"`
	Request   string `yaml:"request"`
	Items     string `yaml:"items"`
	Item      string `yaml:"item"`
	// Created is the list of the created objects in the answer, with the property that holds the id.
	Created createdList `yaml:"created"`
	// Failed is the list of the refused items in the answer.
	Failed createFailures `yaml:"failed"`
}

type createdList struct {
	List string `yaml:"list"`
	ID   string `yaml:"id"`
}

type createFailures struct {
	List   string `yaml:"list"`
	Index  string `yaml:"index"`
	Reason string `yaml:"reason"`
}

// collectionReplace describes the bulk Replace. The API names each object of the answer by its id.
type collectionReplace struct {
	Operation string `yaml:"operation"`
	Request   string `yaml:"request"`
	Items     string `yaml:"items"`
	Item      string `yaml:"item"`
	// Replaced is the list of the replaced objects in the answer.
	Replaced createdList `yaml:"replaced"`
	// Skipped is the list of ids that the API left as they were.
	Skipped string `yaml:"skipped"`
	// Failed is the list of the objects that the API refused.
	Failed replaceFailures `yaml:"failed"`
	// NotFound is the list of ids that the API does not know.
	NotFound string `yaml:"notFound"`
}

type replaceFailures struct {
	List   string `yaml:"list"`
	ID     string `yaml:"id"`
	Reason string `yaml:"reason"`
}

// collectionDelete describes the bulk Delete.
type collectionDelete struct {
	Operation string `yaml:"operation"`
	Request   string `yaml:"request"`
	// IDs is the list of ids in the request.
	IDs string `yaml:"ids"`
	// Deleted and NotFound are the lists of ids in the answer.
	Deleted  string `yaml:"deleted"`
	NotFound string `yaml:"notFound"`
	// Single is the operation that deletes one object by its id. The reconciler falls back to it when
	// the bulk Delete is refused with a 400, and for an id that the answer leaves out. Without it, an
	// id that the answer leaves out keeps its key.
	Single string `yaml:"single"`
}

// collectionE2E is what the generated live test needs.
type collectionE2E struct {
	// Get is the operation that reads one remote object by its id.
	Get string `yaml:"get"`
	// Remote is the path, in the JSON of the Get response, of the value that the test compares, and
	// Field the field of the item spec that holds the same value. The test changes that field in its
	// update step. A string; the path has no list.
	Remote string `yaml:"remote"`
	Field  string `yaml:"field"`
	// Items are the items of the spec: the sample and the live test use them. A string value that
	// holds @{run} gets the name of the run, so that two runs never meet.
	Items []collectionE2EItem `yaml:"items"`
}

type collectionE2EItem struct {
	Key  string         `yaml:"key"`
	Spec map[string]any `yaml:"spec"`
}

// collectionKind is a collection kind that passed every check.
type collectionKind struct {
	entry kindEntry
	file  *collectionFile
	data  *collectionData
}

// collectionData is what the templates of a collection kind need.
type collectionData struct {
	Header, Kind, Lower, Plural, Module, Finalizer, Noun, Article string
	// Version is the API version of the kind; APIAlias the import name of its API package.
	Version, APIAlias string
	// ItemsField is the Go name of the list of the spec, ItemsJSON its JSON name.
	ItemsField, ItemsJSON string
	Min, Max              int
	// ItemSpecType is the Go type of the value of an item as the API package of the kind writes it,
	// ItemSpecImport the import of the package of that type, "" for the package of the kind.
	ItemSpecType   string
	ItemSpecImport string
	ItemSpecAlias  string
	Legacy         []legacyStatusField
	File           *collectionFile
	SDKPath        string
	SDKAlias       string
	CxsdkPath      string
	// E2E data.
	Items        []collectionItemData
	FirstKey     string
	RemoteGet    string
	RemoteSteps  []string // the JSON path of Remote, split
	FieldGoName  string
	DeleteSingle string
	// CreateRequestID is the SDK field of the idempotency key of a create item, "" when the item has
	// none. BuildCreate sets it from the UID of the CR and the key of the item.
	CreateRequestID string
}

type collectionItemData struct {
	Key, SpecJSON string
}

// readCollection reads the collection.yaml of a kind. The file is strict: an unknown key is an error.
func readCollection(root string, entry kindEntry) (*collectionFile, error) {
	path := filepath.Join(root, entry.dir(), collectionFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &shapeError{code: codeCollectionInvalid, path: collectionFileName, msg: fmt.Sprintf("a collection kind needs %s/%s: %v", kindsDir+"/"+strings.ToLower(entry.Kind), collectionFileName, err)}
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var file collectionFile
	if err := dec.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		return nil, &shapeError{code: codeCollectionInvalid, path: collectionFileName, msg: err.Error()}
	}
	return &file, nil
}

// checkCollectionFile checks the names and the numbers of the file. Each problem is one error.
func checkCollectionFile(entry kindEntry, f *collectionFile) error {
	var errs []error
	bad := func(path, format string, args ...any) {
		errs = append(errs, &shapeError{code: codeCollectionInvalid, path: collectionFileName + ":" + path, msg: fmt.Sprintf(format, args...)})
	}
	ident := func(path, value string) {
		switch {
		case value == "":
			bad(path, "a value is required")
		case !token.IsIdentifier(value):
			bad(path, "%q is not a Go identifier", value)
		}
	}
	jsonName := func(path, value string) {
		if value == "" || !unicode.IsLower(rune(value[0])) || strings.ContainsAny(value, " ._-/") {
			bad(path, "%q is not a lower camel case name", value)
		}
	}
	if f.Noun == "" || strings.ContainsAny(f.Noun, " \t") || f.Noun != strings.ToLower(f.Noun) {
		bad("noun", "the noun %q must be one lower-case word, such as alert", f.Noun)
	}
	jsonName("items.field", f.Items.Field)
	if f.Items.Min < 1 || f.Items.Max < f.Items.Min {
		bad("items", "min and max must hold 1 <= min <= max, got %d and %d", f.Items.Min, f.Items.Max)
	}
	if !apiVersionPattern.MatchString(f.Items.Spec.Version) {
		bad("items.spec.version", "%q is not a Kubernetes API version", f.Items.Spec.Version)
	}
	ident("items.spec.kind", f.Items.Spec.Kind)
	if f.Finalizer != "" && f.Finalizer == kebab(entry.Kind)+".coralogix.com/finalizer" {
		bad("finalizer", "the value is the generated finalizer")
	}
	seen := map[string]bool{"key": true, "id": true, "state": true, "message": true}
	for _, name := range slices.Sorted(maps.Keys(f.Ignored)) {
		field := f.Ignored[name]
		path := "ignored." + name
		jsonName(path, name)
		if seen[name] {
			bad(path, "the status of an item already has %s", name)
		}
		seen[name] = true
		if field.Type != "bool" && field.Type != "string" {
			bad(path+".type", "the type must be bool or string")
		}
		if strings.TrimSpace(field.Doc) == "" {
			bad(path+".doc", "say why the field has no effect")
		}
	}
	ident("sdk.client", f.SDK.Client)
	ident("sdk.accessor", f.SDK.Accessor)
	if f.SDK.Package == "" || strings.ContainsAny(f.SDK.Package, "/. ") {
		bad("sdk.package", "%q is not the directory of an SDK package", f.SDK.Package)
	}
	for _, name := range []struct{ path, value string }{
		{"create.operation", f.Create.Operation}, {"create.request", f.Create.Request}, {"create.items", f.Create.Items}, {"create.item", f.Create.Item},
		{"create.created.list", f.Create.Created.List}, {"create.created.id", f.Create.Created.ID},
		{"create.failed.list", f.Create.Failed.List}, {"create.failed.index", f.Create.Failed.Index}, {"create.failed.reason", f.Create.Failed.Reason},
		{"replace.operation", f.Replace.Operation}, {"replace.request", f.Replace.Request}, {"replace.items", f.Replace.Items}, {"replace.item", f.Replace.Item},
		{"replace.replaced.list", f.Replace.Replaced.List}, {"replace.replaced.id", f.Replace.Replaced.ID}, {"replace.skipped", f.Replace.Skipped},
		{"replace.failed.list", f.Replace.Failed.List}, {"replace.failed.id", f.Replace.Failed.ID}, {"replace.failed.reason", f.Replace.Failed.Reason},
		{"replace.notFound", f.Replace.NotFound},
		{"delete.operation", f.Delete.Operation}, {"delete.request", f.Delete.Request}, {"delete.ids", f.Delete.IDs},
		{"delete.deleted", f.Delete.Deleted}, {"delete.notFound", f.Delete.NotFound},
		{"e2e.get", f.E2E.Get},
	} {
		ident(name.path, name.value)
	}
	if f.Delete.Single != "" {
		ident("delete.single", f.Delete.Single)
	}
	if f.E2E.Remote == "" || strings.HasPrefix(f.E2E.Remote, ".") || strings.HasSuffix(f.E2E.Remote, ".") {
		bad("e2e.remote", "state the JSON path of the value in the Get response, such as alertDef.alertDefProperties.name")
	}
	jsonName("e2e.field", f.E2E.Field)
	if len(f.E2E.Items) < 2 {
		bad("e2e.items", "the live test needs at least two items, got %d", len(f.E2E.Items))
	}
	// The sample holds every item, and the live test removes one of them, so the list must stay
	// inside the bounds of the CRD before and after the removal.
	if f.Items.Min >= 1 && f.Items.Max >= f.Items.Min {
		if len(f.E2E.Items) > f.Items.Max {
			bad("e2e.items", "the fixture has %d items, and items.max is %d", len(f.E2E.Items), f.Items.Max)
		}
		if len(f.E2E.Items)-1 < f.Items.Min {
			bad("e2e.items", "the live test removes one item, so the fixture needs at least %d items for items.min %d, got %d", f.Items.Min+1, f.Items.Min, len(f.E2E.Items))
		}
	}
	keys := map[string]bool{}
	for i, item := range f.E2E.Items {
		path := fmt.Sprintf("e2e.items[%d]", i)
		switch {
		case item.Key == "":
			bad(path+".key", "a key is required")
		case keys[item.Key]:
			bad(path+".key", "the key %q is used twice", item.Key)
		}
		keys[item.Key] = true
		if len(item.Spec) == 0 {
			bad(path+".spec", "a spec is required")
			continue
		}
		if _, ok := item.Spec[f.E2E.Field].(string); !ok {
			bad(path+".spec."+f.E2E.Field, "the field that the update step changes must be a string")
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// sdkShape checks the names of the file against the loaded SDK packages.
type sdkShape struct {
	pkg     *packages.Package
	cxsdk   *packages.Package
	problem []string
}

func (s *sdkShape) failf(format string, args ...any) {
	s.problem = append(s.problem, fmt.Sprintf(format, args...))
}

// named returns the type of the package with the name, nil and a problem when it has none.
func (s *sdkShape) named(name string) *types.Named {
	object, ok := s.pkg.Types.Scope().Lookup(name).(*types.TypeName)
	if !ok {
		s.failf("the SDK package %s has no type %s", s.pkg.Name, name)
		return nil
	}
	named, ok := object.Type().(*types.Named)
	if !ok {
		s.failf("%s is not a defined type", name)
		return nil
	}
	return named
}

// field returns the type of the field of a struct, nil and a problem when it has none.
func (s *sdkShape) field(owner *types.Named, name string) types.Type {
	if owner == nil {
		return nil
	}
	st, ok := owner.Underlying().(*types.Struct)
	if !ok {
		s.failf("%s is not a struct", owner.Obj().Name())
		return nil
	}
	for f := range st.Fields() {
		if f.Name() == name {
			return f.Type()
		}
	}
	s.failf("%s has no field %s", owner.Obj().Name(), name)
	return nil
}

// stringField checks that the field is a string, or a pointer to one.
func (s *sdkShape) stringField(owner *types.Named, name string) {
	t := s.field(owner, name)
	if t == nil {
		return
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if b, ok := t.Underlying().(*types.Basic); !ok || b.Kind() != types.String {
		s.failf("%s.%s is %s, want a string", owner.Obj().Name(), name, t)
	}
}

// intField checks that the field is an int32, an int64, or an int, or a pointer to one.
func (s *sdkShape) intField(owner *types.Named, name string) {
	t := s.field(owner, name)
	if t == nil {
		return
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if b, ok := t.(*types.Basic); !ok || (b.Kind() != types.Int && b.Kind() != types.Int32 && b.Kind() != types.Int64) {
		s.failf("%s.%s is %s, want an int, int32 or int64", owner.Obj().Name(), name, t)
	}
}

// stringList checks that the field is a list of strings.
func (s *sdkShape) stringList(owner *types.Named, name string) {
	t := s.field(owner, name)
	if t == nil {
		return
	}
	if sl, ok := t.(*types.Slice); !ok || !isString(sl.Elem()) {
		s.failf("%s.%s is %s, want []string", owner.Obj().Name(), name, t)
	}
}

func isString(t types.Type) bool {
	b, ok := t.(*types.Basic)
	return ok && b.Kind() == types.String
}

// structList checks that the field is a list of structs and returns the struct type.
func (s *sdkShape) structList(owner *types.Named, name string) *types.Named {
	t := s.field(owner, name)
	if t == nil {
		return nil
	}
	sl, ok := t.(*types.Slice)
	if !ok {
		s.failf("%s.%s is %s, want a list of structs", owner.Obj().Name(), name, t)
		return nil
	}
	elem, ok := sl.Elem().(*types.Named)
	if !ok {
		s.failf("%s.%s is %s, want a list of values of a defined struct type", owner.Obj().Name(), name, t)
		return nil
	}
	return elem
}

// method returns the method of the pointer type of the client, nil and a problem when it has none.
func (s *sdkShape) method(owner *types.Named, name string) *types.Func {
	if owner == nil {
		return nil
	}
	sel := types.NewMethodSet(types.NewPointer(owner)).Lookup(s.pkg.Types, name)
	if sel == nil {
		s.failf("%s has no method %s", owner.Obj().Name(), name)
		return nil
	}
	fn, _ := sel.Obj().(*types.Func)
	return fn
}

// builder returns the type that an operation method returns: the request builder.
func (s *sdkShape) builder(client *types.Named, operation string) *types.Named {
	fn := s.method(client, operation)
	if fn == nil {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Results().Len() != 1 {
		s.failf("%s does not return one request builder", operation)
		return nil
	}
	named, ok := sig.Results().At(0).Type().(*types.Named)
	if !ok {
		s.failf("%s does not return a request builder type", operation)
		return nil
	}
	return named
}

// answer returns the response type that Execute of the request builder returns.
func (s *sdkShape) answer(builder *types.Named) *types.Named {
	if builder == nil {
		return nil
	}
	sel := types.NewMethodSet(types.NewPointer(builder)).Lookup(s.pkg.Types, "Execute")
	if sel == nil {
		s.failf("%s has no method Execute", builder.Obj().Name())
		return nil
	}
	sig := sel.Obj().(*types.Func).Type().(*types.Signature)
	if sig.Results().Len() != 3 {
		s.failf("Execute of %s does not return a response, an HTTP response, and an error", builder.Obj().Name())
		return nil
	}
	p, ok := sig.Results().At(0).Type().(*types.Pointer)
	if !ok {
		s.failf("Execute of %s does not return a pointer to a response type", builder.Obj().Name())
		return nil
	}
	named, ok := p.Elem().(*types.Named)
	if !ok {
		s.failf("Execute of %s does not return a defined response type", builder.Obj().Name())
		return nil
	}
	return named
}

// setter checks that the builder has the method that takes the request: it is named after the
// request type, as the SDK generator names it.
func (s *sdkShape) setter(builder *types.Named, request string) {
	if builder == nil {
		return
	}
	if types.NewMethodSet(types.NewPointer(builder)).Lookup(s.pkg.Types, request) == nil {
		s.failf("%s has no method %s that takes the request", builder.Obj().Name(), request)
	}
}

// checkCollectionSDK loads the SDK packages and checks every name of the file against them. It
// returns the SDK field of the idempotency key of a create item, "" when the item has none.
func checkCollectionSDK(f *collectionFile, sdkModule, loadDir string) (string, error) {
	pkgPath := sdkModule + "/go/openapi/gen/" + f.SDK.Package
	cxsdkPath := sdkModule + "/go/openapi/cxsdk"
	loaded, err := sdkcheck.Load([]sdkcheck.Ref{{Pkg: pkgPath}, {Pkg: cxsdkPath}}, loadDir)
	if err != nil {
		return "", err
	}
	s := &sdkShape{pkg: loaded[pkgPath], cxsdk: loaded[cxsdkPath]}
	if s.pkg == nil || s.cxsdk == nil {
		return "", &shapeError{code: codeCollectionSDK, path: "sdk", msg: "the SDK package " + pkgPath + " is not in the pinned SDK"}
	}
	client := s.named(f.SDK.Client)

	// The client set returns the client.
	set, ok := s.cxsdk.Types.Scope().Lookup("ClientSet").(*types.TypeName)
	if !ok {
		s.failf("the cxsdk package has no ClientSet")
	} else if sel := types.NewMethodSet(types.NewPointer(set.Type())).Lookup(s.cxsdk.Types, f.SDK.Accessor); sel == nil {
		s.failf("ClientSet has no method %s", f.SDK.Accessor)
	} else if results := sel.Obj().(*types.Func).Type().(*types.Signature).Results(); results.Len() != 1 ||
		types.TypeString(results.At(0).Type(), func(p *types.Package) string { return p.Path() }) != "*"+pkgPath+"."+f.SDK.Client {
		s.failf("ClientSet.%s does not return *%s", f.SDK.Accessor, f.SDK.Client)
	}

	// Create.
	create := f.Create
	builder := s.builder(client, create.Operation)
	s.setter(builder, create.Request)
	request := s.named(create.Request)
	if item := s.structList(request, create.Items); item != nil && item.Obj().Name() != create.Item {
		s.failf("%s.%s holds %s, not %s", create.Request, create.Items, item.Obj().Name(), create.Item)
	}
	response := s.answer(builder)
	if created := s.structList(response, create.Created.List); created != nil {
		s.stringField(created, create.Created.ID)
	}
	if failed := s.structList(response, create.Failed.List); failed != nil {
		s.intField(failed, create.Failed.Index)
		s.stringField(failed, create.Failed.Reason)
	}

	// Replace.
	replace := f.Replace
	builder = s.builder(client, replace.Operation)
	s.setter(builder, replace.Request)
	request = s.named(replace.Request)
	if item := s.structList(request, replace.Items); item != nil && item.Obj().Name() != replace.Item {
		s.failf("%s.%s holds %s, not %s", replace.Request, replace.Items, item.Obj().Name(), replace.Item)
	}
	response = s.answer(builder)
	if replaced := s.structList(response, replace.Replaced.List); replaced != nil {
		s.stringField(replaced, replace.Replaced.ID)
	}
	s.stringList(response, replace.Skipped)
	if failed := s.structList(response, replace.Failed.List); failed != nil {
		s.stringField(failed, replace.Failed.ID)
		s.stringField(failed, replace.Failed.Reason)
	}
	s.stringList(response, replace.NotFound)
	requestID := ""
	if len(s.problem) == 0 {
		// The item types exist: the checks above found them.
		requestID = s.requestIDField(s.named(create.Item), s.named(replace.Item))
	}

	// Delete.
	del := f.Delete
	builder = s.builder(client, del.Operation)
	s.setter(builder, del.Request)
	s.stringList(s.named(del.Request), del.IDs)
	response = s.answer(builder)
	s.stringList(response, del.Deleted)
	s.stringList(response, del.NotFound)
	if del.Single != "" {
		s.checkOneObjectOperation(client, del.Single, "delete.single")
	}
	s.checkOneObjectOperation(client, f.E2E.Get, "e2e.get")

	if len(s.problem) == 0 {
		return requestID, nil
	}
	slices.Sort(s.problem)
	var errs []error
	for _, p := range s.problem {
		errs = append(errs, &shapeError{code: codeCollectionSDK, path: "sdk", msg: p})
	}
	return "", errors.Join(errs...)
}

// requestIDField returns the SDK field of the idempotency key of a create item (AIP-155), "" when
// the item has none. The key is the optional string RequestId that the replace item does not have,
// the rule of the shared model for a single Create. The generated BuildCreate sets it from the UID
// of the CR and the key of the item.
func (s *sdkShape) requestIDField(create, replace *types.Named) string {
	const name = "RequestId"
	if !structHasField(create, name) || structHasField(replace, name) {
		return ""
	}
	t := s.field(create, name)
	if p, ok := t.(*types.Pointer); !ok || !isString(p.Elem()) {
		s.failf("%s.%s is %s; the idempotency key of a create item must be an optional string", create.Obj().Name(), name, t)
		return ""
	}
	return name
}

// structHasField reports whether the struct type has the field.
func structHasField(owner *types.Named, name string) bool {
	if owner == nil {
		return false
	}
	st, ok := owner.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for f := range st.Fields() {
		if f.Name() == name {
			return true
		}
	}
	return false
}

// checkOneObjectOperation checks the operation that takes the id of one object and has the usual
// request builder, with an Execute method.
func (s *sdkShape) checkOneObjectOperation(client *types.Named, operation, path string) {
	before := len(s.problem)
	fn := s.method(client, operation)
	if fn == nil {
		return
	}
	sig := fn.Type().(*types.Signature)
	if sig.Params().Len() != 2 || !isString(sig.Params().At(1).Type()) {
		s.problem = append(s.problem[:before], fmt.Sprintf("%s (%s) must take a context and the id as a string", operation, path))
		return
	}
	builder := s.builder(client, operation)
	if builder == nil {
		return
	}
	sel := types.NewMethodSet(types.NewPointer(builder)).Lookup(s.pkg.Types, "Execute")
	if sel == nil || sel.Obj().(*types.Func).Type().(*types.Signature).Results().Len() != 3 {
		s.failf("%s: Execute of %s does not return a response, an HTTP response, and an error", path, builder.Obj().Name())
	}
}

// buildCollection turns the file into the data of the templates.
func buildCollection(entry kindEntry, f *collectionFile, sdkModule, module, requestID string) (*collectionData, error) {
	d := &collectionData{
		Header: version.GoHeader, Kind: entry.Kind, Lower: strings.ToLower(entry.Kind), Plural: plural(entry.Kind),
		Module: module, Finalizer: kebab(entry.Kind) + ".coralogix.com/finalizer", Noun: f.Noun,
		Version: collectionAPIVersion, File: f, Min: f.Items.Min, Max: f.Items.Max,
		ItemsField: goName(f.Items.Field), ItemsJSON: f.Items.Field,
		Legacy: legacyStatusFields(f.Ignored), FirstKey: f.E2E.Items[0].Key, RemoteGet: f.E2E.Get,
		RemoteSteps: strings.Split(f.E2E.Remote, "."), FieldGoName: goName(f.E2E.Field),
		DeleteSingle: f.Delete.Single, SDKPath: sdkModule + "/go/openapi/gen/" + f.SDK.Package,
		SDKAlias: sdkAlias(f.SDK.Package), CxsdkPath: sdkModule + "/go/openapi/cxsdk",
		CreateRequestID: requestID,
	}
	d.APIAlias = "coralogix" + d.Version
	if f.Finalizer != "" {
		d.Finalizer = f.Finalizer
	}
	d.Article = "a"
	if strings.ContainsRune("AEIOU", rune(entry.Kind[0])) {
		d.Article = "an"
	}
	if f.Items.Spec.Version == d.Version {
		d.ItemSpecType = f.Items.Spec.Type()
	} else {
		d.ItemSpecAlias = "coralogix" + f.Items.Spec.Version
		d.ItemSpecImport = module + "/api/coralogix/" + f.Items.Spec.Version
		d.ItemSpecType = d.ItemSpecAlias + "." + f.Items.Spec.Type()
	}
	for _, item := range f.E2E.Items {
		data, err := json.Marshal(item.Spec)
		if err != nil {
			return nil, &shapeError{code: codeCollectionInvalid, path: collectionFileName + ":e2e.items", msg: err.Error()}
		}
		d.Items = append(d.Items, collectionItemData{Key: item.Key, SpecJSON: string(data)})
	}
	return d, nil
}

// legacyStatusFields lists the ignored status fields by name, each with the lines of its doc.
func legacyStatusFields(ignored map[string]ignoredStatusField) []legacyStatusField {
	var out []legacyStatusField
	for _, name := range slices.Sorted(maps.Keys(ignored)) {
		field := ignored[name]
		out = append(out, legacyStatusField{Name: name, Type: field.Type, Doc: strings.Split(strings.TrimSpace(field.Doc), "\n")})
	}
	return out
}

// kindData gives the files that list every kind what they need of a collection kind.
func (c *collectionKind) kindData(sdkModule string) *kindData {
	d := c.data
	return &kindData{
		Kind: d.Kind, Lower: d.Lower, Plural: d.Plural, Finalizer: d.Finalizer, Module: d.Module,
		Accessor: c.file.SDK.Accessor, CxsdkPath: sdkModule + "/go/openapi/cxsdk",
		Hooks: hookData{Any: true},
	}
}

// validateCollection reads and checks a collection kind.
func validateCollection(root string, entry kindEntry, sdkModule, module, loadDir string) (*collectionKind, error) {
	f, err := readCollection(root, entry)
	if err != nil {
		return nil, asEligibility(entry, err)
	}
	if err := checkCollectionFile(entry, f); err != nil {
		return nil, collectionEligibility(entry, err)
	}
	requestID, err := checkCollectionSDK(f, sdkModule, loadDir)
	if err != nil {
		return nil, collectionEligibility(entry, err)
	}
	d, err := buildCollection(entry, f, sdkModule, module, requestID)
	if err != nil {
		return nil, asEligibility(entry, err)
	}
	return &collectionKind{entry: entry, file: f, data: d}, nil
}

// collectionEligibility reports each error of a joined error as an issue of the kind.
func collectionEligibility(entry kindEntry, err error) *EligibilityError {
	var report []*EligibilityError
	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		for _, e := range joined.Unwrap() {
			report = append(report, asEligibility(entry, e))
		}
	} else {
		report = append(report, asEligibility(entry, err))
	}
	out := &EligibilityError{}
	for _, r := range report {
		out.Report = append(out.Report, r.Report...)
	}
	out.Report = out.Report.Normalize()
	return out
}

// renderCollection returns the files of a collection kind by path.
func renderCollection(c *collectionKind) (map[string][]byte, error) {
	d := c.data
	files := map[string][]byte{}
	for _, f := range []struct{ path, tmpl string }{
		{apiDirOf(collectionAPIVersion) + "/" + d.Lower + "_types.go", "collection_types.go.tmpl"},
		{controllerDirOf(collectionAPIVersion) + "/" + d.Lower + "_controller.go", "collection_controller.go.tmpl"},
		{e2eDir + "/" + d.Lower + "_generated_test.go", "collection_e2e_test.go.tmpl"},
	} {
		src, err := execute(f.tmpl, d)
		if err != nil {
			return nil, &shapeError{code: "RENDERER_OUTPUT_INVALID", path: "renderer.output", msg: err.Error()}
		}
		files[f.path] = src
	}
	sample, err := renderCollectionSample(c)
	if err != nil {
		return nil, err
	}
	files[samplesDirOf(collectionAPIVersion)+"/"+d.Lower+".yaml"] = sample
	return files, nil
}

// renderCollectionSample writes the sample custom resource with the items of the file.
func renderCollectionSample(c *collectionKind) ([]byte, error) {
	d := c.data
	items := &yaml.Node{Kind: yaml.SequenceNode}
	for _, item := range c.file.E2E.Items {
		spec := replaceRun(item.Spec, d.Kebab()+"-sample")
		var node yaml.Node
		if err := node.Encode(map[string]any{"key": item.Key, "spec": spec}); err != nil {
			return nil, err
		}
		items.Content = append(items.Content, &node)
	}
	scalar := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: v} }
	spec := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar(d.ItemsJSON), items}}
	root := &yaml.Node{Kind: yaml.MappingNode}
	add := func(key string, value *yaml.Node) {
		root.Content = append(root.Content, scalar(key), value)
	}
	add("apiVersion", scalar("coralogix.com/"+d.Version))
	add("kind", scalar(d.Kind))
	add("metadata", &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar("name"), scalar(d.Kebab() + "-sample")}})
	add("spec", spec)
	var buf bytes.Buffer
	buf.WriteString(version.YAMLHeader + "\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Kebab is the kebab-case name of the kind.
func (d *collectionData) Kebab() string { return kebab(d.Kind) }

// replaceRun returns a copy of the value with @{run} replaced by name in each string.
func replaceRun(v map[string]any, name string) map[string]any {
	out := make(map[string]any, len(v))
	for k, x := range v {
		out[k] = replaceRunValue(x, name)
	}
	return out
}

func replaceRunValue(v any, name string) any {
	switch x := v.(type) {
	case string:
		return strings.ReplaceAll(x, "@{run}", name)
	case map[string]any:
		return replaceRun(x, name)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = replaceRunValue(e, name)
		}
		return out
	}
	return v
}
