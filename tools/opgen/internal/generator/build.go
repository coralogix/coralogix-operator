package generator

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// Issue codes of the operator checks.
const (
	codeNameCollision    = "OPERATOR_NAME_COLLISION"
	codeShapeUnsupported = "RENDERER_SHAPE_UNSUPPORTED"
	codeOverrideInvalid  = "OVERRIDE_INVALID"
	codeOverrideUnused   = "OVERRIDE_UNUSED"
	codeUpdateOnlyField  = "OPERATOR_UPDATE_ONLY_FIELD"
	codeDuplicateEntry   = "OPERATOR_DUPLICATE_ENTRY"
)

// shapeError is a contract shape that the operator renderer cannot write. code is the issue code.
type shapeError struct {
	code, path, msg string
}

func (e *shapeError) Error() string { return e.path + ": " + e.msg }

func unsupported(path, format string, args ...any) error {
	return &shapeError{code: codeShapeUnsupported, path: path, msg: fmt.Sprintf(format, args...)}
}

func collision(path, format string, args ...any) error {
	return &shapeError{code: codeNameCollision, path: path, msg: fmt.Sprintf(format, args...)}
}

// kindData is everything that the templates of one kind need.
type kindData struct {
	Header    string
	Kind      string // ViewFolder
	Lower     string // viewfolder
	Plural    string // viewfolders
	Finalizer string
	Module    string // the operator module path
	// Version is the API version of the kind. Empty means v1alpha1.
	Version string
	// HideBodiesInLogs keeps request and response bodies out of the logs (hideBodiesInLogs).
	HideBodiesInLogs bool
	// Recorder gives the reconciler an event recorder (recorder).
	Recorder bool

	SDKPath, SDKAlias string
	CxsdkPath         string
	Client            string // the SDK client type
	Accessor          string // the method of the SDK client set that returns the client

	Spec    *crType
	Types   []*crType   // nested types, in order of first use
	Scalars []*crScalar // map value types, in order of first use
	Enums   []*enumMap
	Convs   []string // conversion methods, as Go code

	CreateBody, UpdateBody     string // SDK request body types
	CreateConv, UpdateConv     string // spec conversion methods
	CreateMethod, CreateSetter string
	UpdateMethod, UpdateSetter string
	GetMethod, DeleteMethod    string
	Replace                    bool
	Mask, MaskSetter           string // the update mask and its setter, "" for a full replace
	// MaskArms are the update mask paths of oneOf arms of a nested object (api.updateMask.nested).
	// The mask names an arm only when the spec sets it, so UpdateMask is a method, not a const.
	MaskArms    []maskArm
	IDField     string // the Go field of the id in the resource response
	IDValue     bool   // the id field is a value, not a pointer
	IDBits      int    // 32 or 64 for a numeric API id; status still stores a string
	IDGoType    string // int32 or int64 for a numeric API id
	IDZeroValid bool
	// IDWrapperField is the field that holds the id inside the wrapper object that the id field
	// of the response is, "" when the id is not wrapped. IDWrapperValue: it is a value, not a pointer.
	IDWrapperField      string
	IDWrapperValue      bool
	CreateResponseField string // the field that wraps the resource in the Create response
	CreateResponseValue bool
	// CreateResponseIDField is the field of a Create response that holds only the id
	// (api.createResponseOnlyIDProperty). CreateResponseIDValue: it is a value, not a pointer.
	CreateResponseIDField string
	CreateResponseIDValue bool
	GetResponseField      string
	GetResponseValue      bool
	// GetByIDs is the setter of the Get query parameter that takes a list of ids (api.getByIDs).
	// Get then has no id in its path, and GetResponseField is the slice of resources it returns.
	GetByIDs string
	// IDQuerySetter is the builder method of Get and Delete that sets the id in a query parameter
	// (api.idInQuery). The methods take only the context.
	IDQuerySetter string
	// UpdateIDQuerySetter is the builder method of Update that sets the id in the same query
	// parameter, when Update takes it there. Update then sets the id after its body, as Delete does.
	UpdateIDQuerySetter string
	// GetClearExprs are the Go expressions of the fields that a Delete clears while the API keeps
	// the resource (e2e.yaml deleteClears), in a Get response named got. Get then reads a resource
	// with all of them empty as missing. GetResponseType is the SDK type of the Get response.
	GetClearExprs []string
	// ClearActiveOperation is the SDK method that reads the active resource of the team without an id
	// (e2e.yaml clearActive), and ClearActiveID the Go path of the id in its response. The live tests
	// delete the active resource before they start.
	ClearActiveOperation, ClearActiveID string
	// ClearActiveName is the Go path of the name of the active resource, and ClearActivePrefix the
	// prefix of the names that the tests give. The test deletes only a resource with that prefix.
	ClearActiveName, ClearActivePrefix string
	// GoneStatus and GoneMessage are the status and the lower-case message text of the answer of
	// a Get of a deleted resource that is not a 404 (e2e.yaml gone). GoneStatus is 0 otherwise.
	GoneStatus  int
	GoneMessage string
	// SkipOnForbidden is the reason the live tests skip when a Get of an unused id answers 403
	// (e2e.yaml skipOnForbidden), "" otherwise.
	SkipOnForbidden string
	GetResponseType string
	// GetFromList: no operation reads one resource by its id, and Get is the List (api.getFromList).
	// The e2e test reads the List and selects the item whose id is the status id. GetListField is
	// the slice of the List response, and GetItemType the SDK type of an item.
	GetFromList  bool
	GetListField string
	GetItemType  string
	// GetList holds what the List call sends: its fixed query values (api.getFromList.query) and its
	// paging. It is nil for a List with neither.
	GetList                    *getListData
	CreateWrapperField         string // the request field that wraps the resource
	CreateWrapperValue         bool
	UpdateWrapperField         string
	UpdateWrapperValue         bool
	CreateResourceBody         string // the SDK type inside the Create wrapper: the resource, or a request component; "" when Create has no wrapper
	UpdateResourceBody         string // the SDK type inside the Update wrapper; "" when Update has no wrapper
	MaskInBody                 bool
	MaskBodyField              string
	MaskBodyValue              bool
	CreateValues, UpdateValues []requestValueData
	// CreateRequestID is the SDK field (a *string) of the idempotency key of Create in the body, ""
	// when the body has none. CreateRequestIDSetter is the SDK setter of the key in the query, ""
	// when the query has none. A contract has at most one of the two. The generated Create sets the
	// key to a value that the UID of the CR fixes.
	CreateRequestID, CreateRequestIDSetter string
	// CreateBatch and UpdateBatch: the SDK body is an array of the request item (api.batchWrite).
	// The request builders return the item, and the controller sends a one-item array.
	CreateBatch, UpdateBatch bool
	// BatchResult reads the id of the created resource from the one result per request item that a
	// batch Create answers with (api.batchWrite.createResult).
	BatchResult *batchResultData
	// UpdateResult checks that the batch Update response lists the resource (api.updateResultItems).
	UpdateResult *updateResultData
	// DeleteIDs removes the resource through a body that holds the id in an array and fixed values
	// (api.delete.ids), such as deactivating a user. The remote resource stays.
	DeleteIDs *deleteIDsData
	HasUUID   bool
	// SecretRefs is set when a CR field can read its value from a Secret (secretRef): the
	// controller reads and watches Secrets.
	SecretRefs    bool
	HasNameLookup bool
	// UpdateIDInBody: Update has no id in its path (the contract says so). UpdateRequest copies the
	// status id into the body field BodyIDField, a value when BodyIDValue is true.
	UpdateIDInBody  bool
	BodyIDInWrapper bool
	BodyIDField     string
	BodyIDValue     bool

	// Overwrite: one write replaces the whole list (api.overwrite). The status has no id, Create and
	// Update send the spec, and Delete sends WriteFields empty.
	Overwrite   bool
	WriteFields []writeField
	ItemGetType string // the SDK type of an item of the list that Get returns
	// ServerOwned is set when the items of the written list have a field that the server owns
	// (serverOwned): the write only updates items. Update reads the list with Get, and sends each
	// item with the owned field of the item at the same position. Delete makes no call.
	ServerOwned *serverOwnedData

	// Singleton: the API has one resource per team and no id (api.operations with delete: none).
	// Create and Update call the Set operation, Create writes SingletonID to status.id, and the
	// generated Delete makes no call.
	Singleton           bool
	SingletonID         string
	StatuslessSingleton bool
	// SingletonDeletes: the singleton has a Create, an Update, and a Delete call of its own, and
	// the status id is fixed (singletonID.fixed). The generated Delete
	// calls the Delete operation.
	SingletonDeletes bool
	// AlwaysExists: the API has one resource per team that it cannot create or remove. It has Get
	// and Update only. The CR has no status id, and every reconcile takes the Update path. Delete
	// makes no call: the API keeps the last value.
	AlwaysExists bool
	// Requires is the kind whose enable switch turns on the feature of this kind ("" for none). The
	// e2e test calls the helper that the test of that kind defines.
	Requires string
	// Switch is set when another kind requires this singleton: the e2e test defines the helper that
	// turns the feature on.
	Switch *switchData
	// inlined is the object of the response that holds each field of an inline line on the
	// resource.
	inlined map[string]overrides.InlineParent

	// Content is set for a kind with the content key: the CR holds the resource as JSON text.
	Content *contentData

	// KeepIDs is set by the keepItemIDs key: Update keeps the stored ids of list items.
	KeepIDs *keepIDsData

	// Hooks and Status come from the hooks and status keys of the overrides file.
	Hooks  hookData
	Status []statusField

	// CreateValidateOnly and UpdateValidateOnly are the SDK setters of the AIP-163 validate_only
	// query parameter of the Create and the Update call that a reconcile sends, "" when the call has
	// none. CreateValidateOnlyField and UpdateValidateOnlyField are the SDK fields (a *bool) of the
	// flag in the body, "" when the body has none. A call has the flag in at most one place. The
	// validation webhook sends the write of the next reconcile with the flag set to true
	// (validate_only.go). ValidateOnlyNote says what the check leaves out, "" when nothing.
	CreateValidateOnly, UpdateValidateOnly           string
	CreateValidateOnlyField, UpdateValidateOnlyField string
	ValidateOnlyNote                                 string

	E2E *e2eData

	// NoManifest is why the kind has no manifest, "" when it has one.
	NoManifest string
}

// APIVersion returns the API version of the kind: v1alpha1 unless the kind names another.
func (d *kindData) APIVersion() string {
	if d.Version == "" {
		return defaultAPIVersion
	}
	return d.Version
}

// APIAlias is the import name of the API package of the kind in the generated Go files.
func (d *kindData) APIAlias() string { return "coralogix" + d.APIVersion() }

// maskArm is an update mask path that the mask holds when Check, a Go expression on the CR, is true.
type maskArm struct {
	Path, Check string
}

// crType is a Go struct of the custom resource.
type crType struct {
	Name    string
	Doc     []string
	Markers []string
	Fields  []*crField
	schema  string // the response component, "" for the spec
	path    string // CR path used to build this component's validation
	groups  []model.OneOfGroup
}

// crScalar is a named Go type of the values of a map. A map value has no marker of its own, so
// the limits of the contract sit on its type, as they do on the items of a list.
type crScalar struct {
	Name    string
	GoType  string
	Doc     []string
	Markers []string
	path    string
}

// crField is a field of a Go struct of the custom resource.
type crField struct {
	API      string // the API property name
	JSON     string // the custom resource name: the API name, or the name of a reference
	GoName   string
	GoType   string
	Optional bool
	Doc      []string
	Markers  []string
	typ      *model.Type // the type in the resource response
	object   *crType     // the struct of an object, or of the items of a list or map
	enum     *enumMap    // the enum, or the enum of the items of a list
	// intNames maps the CR names of an integer field, or of the items of a list of integers, to
	// their integers (integerNames). It is not an API enum, so coverage does not count its values.
	intNames       *enumMap
	immutable      bool
	ref            string // the kind that a reference names, "" for a field that is not one
	refType        string // the CR reference type, when it differs from ResourceIDRef
	refForm        string // split, named, namedBackendOnly, or empty for backendRef and resourceRef
	refVersion     string // the referenced CR API version, empty for v1alpha1
	refIDType      string // int32 or int64 for a numeric API id; empty for a string id
	refSibling     string // second CR field of a split reference
	refLookup      string // Go function that resolves a backend name
	refStatusField string // the status field of the referenced CR to send, empty for id
	refIDField     string // Go id field of a handwritten namedBackendOnly type
	validationPath string // final CR spec path used for inferred validation and defaults
	synthetic      bool   // a CR field with no API property of its own
	group          bool   // this field groups API fields under a released CR object

	// fold: this flat CR field holds a property of an object that Update and Get nest (createAs).
	fold *foldOrigin

	omitEmptyInRequest bool
	sendNullAsEmpty    bool // Create and Update send "" or [] when the optional field is unset

	// inlineParent is the API object field that holds this field in the API, when an inline line
	// shows the fields of the object beside the fields of its component. "" otherwise.
	inlineParent string
	// joinedBy is the separator of a CR list of strings that the API holds as one string.
	joinedBy string
	// numericString is true for an integer CR field that the API holds as a digit string.
	numericString bool
	// secretRef is the CR name of the sibling field that holds a Secret reference for this string
	// (valueFrom). "" for a field without the key. secretExactlyOne: the CR sets this field or the
	// sibling, never neither.
	secretRef        string
	secretExactlyOne bool
	// secret is set for a field that the CR can also read from a Secret (secretRef).
	secret *secretSource
	// secretOf is set on the sibling field that names the Secret of a secretRef field.
	secretOf *crField
	// armOf is the top-level API field that this field of a oneOf arm holds (inArms).
	armOf string
	// iac are the test knobs of the API contract (x-coralogix-iac), nil for none. See iacknobs.go.
	iac *model.IaCHints
}

// secretSource describes a CR field that holds a literal value, beside a sibling that reads the value
// from a Secret (secretRef).
type secretSource struct {
	// sibling is the CR name of the field that names the Secret: <name>SecretKeyRef for a string,
	// <name>FromSecret for a map of strings.
	sibling string
	// values: the field is a map of strings, and each key has its own source.
	values bool
	// required: the API needs a value, so the CR sets exactly one of the two fields.
	required bool
}

// JSONTag is the json struct tag of the field.
func (f *crField) JSONTag() string {
	if f.Optional {
		return f.JSON + ",omitempty"
	}
	return f.JSON
}

// enumMap maps the custom resource spelling of an enum to the SDK constants.
type enumMap struct {
	Func    string // the function that maps a spec value to the SDK value
	Var     string // the map
	SDKType string
	// Zero is the Go zero value of SDKType that the function returns with an error: "" for an SDK
	// enum, 0 for the integer of integerNames.
	Zero   string
	Values []enumValue
	// Released are CR spellings that a released CRD accepts and the API no longer has. The CR enum
	// lists them after Values; the conversion has no entry for them, so it rejects them.
	Released []string
	schema   string // the contract component of the enum
}

type enumValue struct {
	API, Name, Const string
	// Send is the API value that the conversion sends for this CR spelling, when it differs from
	// API: an alias maps a spelling to another business value.
	Send string
}

// sent returns the API value that the conversion sends for the spelling.
func (v enumValue) sent() string {
	if v.Send != "" {
		return v.Send
	}
	return v.API
}

// serverOwnedData holds the SDK names that the generated Update needs to copy a server-owned field
// of the items of the list that Get returns into the items of the write.
type serverOwnedData struct {
	ListAPI       string // the API name of the list that holds the items with the owned field
	BodyList      string // the list field of the write body
	GetList       string // the list field of the Get response
	Field         string // the owned field of an item of the write
	FieldValue    bool   // the write field is a plain value, not a pointer
	GetField      string // the owned field of an item of Get
	GetFieldValue bool   // the Get field is a plain value, not a pointer
	// Item types of the write and of Get, and the spec items that carry the other fields.
	BodyItemType, GetItemType string
	NameField, GetNameField   string // the name of an item in the write and in Get, for the e2e test
	NameValue, GetNameValue   bool
}

// writeField is a field of the write of an overwrite resource, with its empty value.
type writeField struct {
	Field, Empty string
}

// batchResultData holds the SDK names of the answer of a batch Create. A Value is true when the SDK
// field is a plain value, false when it is a pointer.
type batchResultData struct {
	Items         string // the slice of results in the response
	ResourceField string // the field of a result that holds the created resource
	ResourceValue bool
	StatusField   string
	StatusValue   bool
	Created       []string // the SDK constants of the status values that mean created
	Existing      []string // the SDK constants of the status values that mean it exists: Create adopts it (api.adoptStatuses)
	MatchField    string   // the field of a result that echoes the username, "" for none
	MatchValue    bool
	RequestMatch  string // the Go expression of the username of the request item, as a string
	ResultType    string
}

// updateResultData holds the SDK name of the list of resources that a batch Update answers with.
type updateResultData struct {
	Items string
}

// getListData holds the calls that the e2e read of a List sends beyond the call itself.
type getListData struct {
	Query    []listCall // the fixed query values: Setter(Expr)
	PageSize *listCall  // the page size parameter, with the size that the read asks for
	// Token is the setter of the page token, and Next the response field that holds the token of the
	// next page, a pointer.
	TokenSetter, Next, TokenType string
	// FilterSetter is the setter of the List filter that narrows the read by a string field of the
	// spec, and FilterSpec the Go expression of that field of a CR named cr. The read is a hint: the
	// id match stays authoritative.
	FilterSetter, FilterSpec string
	// RemovedField, RemovedPointer, and RemovedConst mark an item that a remove kept in the List
	// (e2e.yaml removedWhen): the item is a missing resource.
	RemovedField, RemovedConst string
	RemovedPointer             bool
}

// listCall is a setter of the List builder and the Go expression of its argument.
type listCall struct{ Setter, Expr string }

// deleteIDsData holds the SDK names of a Delete through a body that holds the ids in an array.
type deleteIDsData struct {
	Body, Setter string
	IDsField     string
	Values       []deleteValue
}

// deleteValue is a fixed property of the Delete body: an enum constant.
type deleteValue struct {
	Field, Expr string
	Pointer     bool
}

type requestValueData struct {
	Field string
	Expr  string
}

// Names returns the custom resource values, for the Enum marker.
// Names returns the value list of the Enum marker. controller-gen reads a bare value that starts
// with a digit, such as 5m, as a number, so a list with such a value is written as quoted strings.
func (e *enumMap) Names() string {
	all := make([]string, 0, len(e.Values)+len(e.Released))
	for _, v := range e.Values {
		all = append(all, v.Name)
	}
	all = append(all, e.Released...)
	quoted := make([]string, len(all))
	quote := false
	for i, name := range all {
		quoted[i] = strconv.Quote(name)
		if !bareMarkerString(name) {
			quote = true
		}
	}
	if quote {
		return "{" + strings.Join(quoted, ",") + "}"
	}
	return strings.Join(all, ";")
}

// pairs lists each name with its API value, such as "Sunday=1, Monday=2".
func (e *enumMap) pairs() string {
	out := make([]string, len(e.Values))
	for i, v := range e.Values {
		out[i] = v.Name + "=" + v.API
	}
	return strings.Join(out, ", ")
}

// bareMarkerString reports whether controller-gen reads the unquoted value as the same string.
func bareMarkerString(value string) bool {
	for i, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case r >= '0' && r <= '9' && i > 0:
		default:
			return false
		}
	}
	return value != "" && value != "true" && value != "false"
}

type builder struct {
	kind             string
	plain            map[string][]any // the plain examples of the contract, by component.property
	file             *overrides.File
	used             map[overrides.Line]bool // the lines of the file that changed the output
	usedEnums        map[string]bool
	usedGroups       map[string]bool
	usedExactlyOne   map[string]bool // components whose exactlyOneOf sets became oneOf groups
	usedIgnored      map[string]bool // components whose ignored fields are in a CR type
	usedValidators   map[string]bool
	ix               *refIndex
	alias            string
	types            map[string]*crType
	order            []*crType
	scalars          []*crScalar
	enums            map[string]*enumMap
	enumSeq          []*enumMap
	convs            map[string]string // conversion method by "crType->sdkType"
	code             []string
	tmp              int
	conversionSuffix string // separates Create and Update conversions of a wrapped resource
	hasNameLookup    bool
	// secretRefs: a field of the kind can read its value from a Secret (secretRef).
	secretRefs bool
	// droppedLimits: validators.inferred: false dropped at least one contract limit.
	droppedLimits bool
	// folds are the createAs folds of the top-level fields, by API field name. The spec holds the
	// flat Create fields; Update rebuilds the object that they came from.
	folds    map[string]*foldedField
	specType *crType
	// outVar names the SDK value that assignFrom sets. It is "out" when empty.
	outVar string
	// joinedArms lists, by component, the oneOf arms that no groups line names while another arm of
	// their oneOf is in a group: each joins that group (joinGroupArms).
	joinedArms map[string][]joinedArm
}

// joinedArm is a oneOf arm that joins the group of its sibling arms.
type joinedArm struct {
	Arm, Group string
}

// foldOrigin names the object and the property that a flat createAs field comes from.
type foldOrigin struct {
	Object, Property string // for example permutations and limit
}

// foldedField is a top-level object field that a createAs line replaces in the CR by the flat
// Create fields of its properties.
type foldedField struct {
	field *model.ResourceField
	folds []model.CreateFold
}

func (b *builder) out() string {
	if b.outVar != "" {
		return b.outVar
	}
	return "out"
}

// buildKind maps the resource and its SDK names to the data of the templates. It is also the
// renderer check of check: an error is a contract that the renderer cannot write.
func buildKind(r *model.Resource, refs []sdkcheck.Ref, entry kindEntry, module string, file *overrides.File, updateIDOutsideWrapper bool, fields []wrapperField, plain map[string][]any) (*kindData, error) {
	ix, err := indexRefs(refs)
	if err != nil {
		return nil, err
	}
	b := &builder{kind: entry.Kind, file: file, used: map[overrides.Line]bool{}, usedEnums: map[string]bool{}, ix: ix, alias: sdkAlias(ix.pkg.Name), types: map[string]*crType{},
		enums: map[string]*enumMap{}, usedGroups: map[string]bool{}, usedExactlyOne: map[string]bool{}, usedIgnored: map[string]bool{}, usedValidators: map[string]bool{}, convs: map[string]string{}, plain: plain}
	d := &kindData{
		Kind: entry.Kind, Lower: strings.ToLower(entry.Kind), Plural: plural(entry.Kind), Version: entry.Version,
		Finalizer: kebab(entry.Kind) + ".coralogix.com/finalizer", Module: module,
		SDKPath: ix.pkg.Pkg, SDKAlias: b.alias, CxsdkPath: ix.cxsdk, Replace: r.Replace,
	}
	d.BodyIDInWrapper = r.Policy.WrapperOf(false) != "" && !updateIDOutsideWrapper
	d.HideBodiesInLogs = file != nil && file.HideBodiesInLogs
	d.Recorder = file != nil && file.Recorder
	if file != nil && file.Finalizer != "" {
		if file.Finalizer == d.Finalizer {
			return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":finalizer", msg: "the value is the generated finalizer"}
		}
		d.Finalizer = file.Finalizer
	}
	if err := checkLifecycle(r, file); err != nil {
		return nil, err
	}
	if file != nil {
		d.inlined = file.Inlined
	}
	for _, field := range file.InlinedFields() {
		// reshape moved the fields of the object into the resource: the line made the contract.
		b.used[overrides.Line{Component: file.Resource, Field: field}] = true
	}
	hasGroups := false
	if file != nil {
		hasGroups = len(file.Groups) != 0
		for _, typ := range file.Types {
			hasGroups = hasGroups || len(typ.Groups) != 0
		}
	}
	if !r.Replace && hasGroups {
		return nil, unsupported("groups", "groups need a full-replace Update; PATCH nested mask paths are not supported")
	}
	b.joinGroupArms(r)
	if d.Spec, err = b.spec(r); err != nil {
		return nil, err
	}
	if err := b.operations(r, d); err != nil {
		return nil, err
	}
	if err := b.extraSpec(r, d, fields); err != nil {
		return nil, err
	}
	if err := b.requests(r, d); err != nil {
		return nil, err
	}
	if err := b.createRequestID(r, d); err != nil {
		return nil, err
	}
	if b.secretRefs {
		b.code = append(b.code, secretNamesCode(d.Kind, d.Spec))
	}
	d.Types, d.Scalars, d.Enums, d.Convs = b.order, b.scalars, b.enumSeq, b.code
	d.HasNameLookup = b.hasNameLookup
	d.SecretRefs = b.secretRefs
	if err := b.keepItemIDs(r, d); err != nil {
		return nil, err
	}
	if err := b.hooks(d); err != nil {
		return nil, err
	}
	if err := b.validateOnly(r, d); err != nil {
		return nil, err
	}
	if err := b.checkNames(d); err != nil {
		return nil, err
	}
	for _, line := range file.Lines() {
		if file.Field(line.Component, line.Field).Unwrap != nil && r.UnwrapUsed[line.Component+"."+line.Field] {
			b.used[line] = true
		}
		if len(file.Field(line.Component, line.Field).CreateAs) != 0 && b.folds[line.Field] != nil && line.Component == r.Name {
			b.used[line] = true
		}
		if file.Field(line.Component, line.Field).Skip {
			// overrideIssues checked that this is a used top-level API property. The model
			// removes it before the renderer sees the resource.
			b.used[line] = true
		}
		if file.Field(line.Component, line.Field).ItemName != "" {
			// The shared model shows the items as strings, and refuses a line on a field that is no
			// list of objects with the property (ITEM_NAME_UNSUPPORTED).
			b.used[line] = true
		}
		if file.Field(line.Component, line.Field).DropItemWhen != nil {
			// The manifest builder applies the line, and reports a line that it did not apply.
			b.used[line] = true
		}
		if file.Field(line.Component, line.Field).ResponseMap {
			// reshape checked that the response holds a map and the requests a list, and changed
			// the response to a list.
			b.used[line] = true
		}
		if file.Field(line.Component, line.Field).ReleasedLimits {
			// The shared model compares the Create, Update, and response types without the limits,
			// and refuses a line that the contract does not need (RELEASED_LIMITS_UNUSED).
			b.used[line] = true
		}
		if file.Field(line.Component, line.Field).Immutable {
			// applyImmutable checked that Update had the field, and removed it.
			b.used[line] = true
		}
		if file.Types[line.Component].Fields[line.Field].ReadOnly && resourceHasField(r, line) {
			// The shared model removes a read-only field from the spec and requests.
			b.used[line] = true
		}
		if !b.used[line] {
			return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":" + line.String(), msg: "the line changes no generated code"}
		}
	}
	if file != nil {
		if file.Validators != nil {
			for _, path := range slices.Sorted(maps.Keys(file.Validators.Fields)) {
				if !b.usedValidators[path] {
					return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":validators.fields." + path, msg: "the line changes no generated validation"}
				}
			}
		}
		for _, name := range file.Unwrap {
			if !r.UnwrapUsed["unwrap."+name] {
				return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":unwrap." + name, msg: "the component has no wrapper in this resource"}
			}
		}
		for name := range file.Groups {
			if !b.usedGroups[r.Name+"."+name] {
				return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":groups." + name, msg: "the group changes no generated CR field"}
			}
		}
		if len(file.ExactlyOneOf) != 0 && !b.usedExactlyOne[r.Name] {
			return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":exactlyOneOf", msg: "the resource has no such set of fields"}
		}
		for component, typ := range file.Types {
			if len(typ.ExactlyOneOf) != 0 && !b.usedExactlyOne[component] {
				return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":types." + component + ".exactlyOneOf", msg: "the component is not an object of the CR"}
			}
			for name := range typ.Groups {
				if !b.usedGroups[component+"."+name] {
					return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":types." + component + ".groups." + name, msg: "the group changes no generated CR field"}
				}
			}
		}
		for component, typ := range file.Types {
			if len(typ.Ignored) != 0 && !b.usedIgnored[component] {
				return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":types." + component + ".ignored", msg: "the component is not an object of the CR"}
			}
		}
		for name := range file.Enums {
			for _, field := range r.Fields {
				if field.Behavior == model.Computed && field.Type.Kind == model.Enum && field.Type.Schema == name {
					// The model needs this line even though no CR field is rendered.
					b.usedEnums[name] = true
				}
			}
			if !b.usedEnums[name] {
				return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":enums." + name, msg: "the line changes no generated code"}
			}
		}
	}
	if !file.Inferred() && !b.droppedLimits {
		return nil, &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":validators.inferred",
			msg: "the contract has no limit that validators.inferred: false drops"}
	}
	return d, nil
}

func resourceHasField(r *model.Resource, line overrides.Line) bool {
	seen := map[*model.Type]bool{}
	var hasTypeField func(*model.Type) bool
	hasTypeField = func(t *model.Type) bool {
		if t == nil || seen[t] {
			return false
		}
		seen[t] = true
		if t.Schema == line.Component {
			for _, f := range t.Fields {
				if f.Name == line.Field {
					return true
				}
			}
		}
		if hasTypeField(t.Elem) {
			return true
		}
		for _, f := range t.Fields {
			if hasTypeField(f.Type) {
				return true
			}
		}
		return false
	}
	for _, f := range r.Fields {
		if r.Name == line.Component && f.Name == line.Field {
			return true
		}
		if hasTypeField(f.Type) {
			return true
		}
	}
	return false
}

// checkLifecycle rejects the API shapes that only a released resource has. Their keys land with
// the first kind that needs them.
func checkLifecycle(r *model.Resource, file *overrides.File) error {
	if r.Overwrite {
		return checkOverwrite(r)
	}
	switch {
	case r.Singleton && (r.AlwaysExists || file.Upserts() || file.StatuslessSingleton() || file.FixedSingleton()):
		return nil // the status id is fixed, and no call takes an id
	case r.Singleton:
		return unsupported("resource", "a singleton is supported only when one POST sets it (api.operations with delete: none), when it has a fixed status id (singletonID.fixed), or when it has no status id (singletonID.none)")
	case r.IDType == nil:
		return unsupported("resource", "the id has no type")
	case r.IDType.Kind == model.Integer && r.IDType.Format != "int32" && r.IDType.Format != "int64":
		return unsupported("resource", "a numeric id must be int32 or int64")
	case r.IDType.Kind != model.String && r.IDType.Kind != model.Integer:
		return unsupported("resource", "the id must be a string, int32, or int64")
	case !r.Create.Response.Direct && r.Create.Response.Field == "" && r.Create.Response.ID == "" && r.Create.Response.Result == nil:
		return unsupported("create.response", "Create must return the resource directly, in a field, or its id (api.createResponseOnlyIDProperty)")
	}
	return nil
}

// checkOverwrite checks an overwrite resource (api.overwrite): one write replaces the whole list.
// The CR is the list, so its spec has the fields of the write, and the status has no id.
func checkOverwrite(r *model.Resource) error {
	// writeReturnsResource only states what the contract says: the shared model has checked that the
	// write response has the fields of the resource. The operator never reads the response.
	for _, f := range r.Fields {
		// When Delete makes no call, it sends no field empty, so a field of the write can be any type.
		if f.Create != nil && !r.DeleteMakesNoCall && f.Type.Kind != model.List && f.Type.Kind != model.Set && f.Type.Kind != model.Map {
			return unsupported("resource."+f.Name, "the write of an overwrite resource sends a list or a map")
		}
	}
	return nil
}

// isShapeError reports whether err is an operator check, and returns it.
func isShapeError(err error) (*shapeError, bool) {
	var s *shapeError
	ok := errors.As(err, &s)
	return s, ok
}

// switchData holds the SDK names of the helper that turns a feature on through the enabled field of
// a singleton. A Value is true when the SDK field is a plain bool, false when it is a pointer.
type switchData struct {
	GetField, SetField string
	GetValue, SetValue bool
}
