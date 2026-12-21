// Package overrides reads behavior-overrides.yaml of a kind. The file states where a kind differs
// from what the API contract alone gives: a field with a line keeps its released behavior, and a
// field without a line follows the contract.
//
// The reader is strict. An unknown key is an error. A line that matches nothing is an error too
// (OVERRIDE_UNUSED), so a stale line cannot stay.
package overrides

import (
	"bytes"
	"errors"
	"fmt"
	"go/token"
	"io"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	iacoverrides "github.com/coralogix/coralogix-management-sdk/iac/overrides"
)

// FileName is the name of the file in the directory of the kind.
const FileName = "behavior-overrides.yaml"

const (
	// ModeExisting is a kind that users already have. The contract checks of a released resource
	// apply.
	ModeExisting = "existing"
	// ModeNew is a new kind that uses an operator key. The contract checks of a new resource apply.
	ModeNew = "new"
)

// File is the content of behavior-overrides.yaml.
type File struct {
	// Resource is the OpenAPI component of the resource. It must match the resource of the kind.
	Resource string `yaml:"resource"`
	// Mode is "existing" or "new".
	Mode string `yaml:"mode"`
	// Validators says which validation markers the generated kind has. A kind that users already
	// have must state it.
	Validators *Validators `yaml:"validators"`
	// API describes the parts of the HTTP contract that differ from a new resource. These are the
	// API keys of the shared iac module that the operator renderer supports.
	API API `yaml:"api"`
	// Types has one entry per OpenAPI component.
	Types map[string]Type `yaml:"types"`
	// Unwrap names one-property components whose value is shown without its wrapper.
	Unwrap []string `yaml:"unwrap"`
	// Groups place API fields under released CR objects.
	Groups map[string]Group `yaml:"groups"`
	// ExactlyOneOf lists sets of spec fields of which a CR sets exactly one, when the contract
	// states the choice only in text. A name is an API property, or a group name. Each field must be
	// optional.
	ExactlyOneOf [][]string `yaml:"exactlyOneOf"`
	// Enums keeps released custom resource spellings of API enum values.
	Enums map[string]Enum `yaml:"enums"`
	// Finalizer keeps the released finalizer name of an existing kind. It is an operator key; the
	// shared iac module does not know it. The generated name is kebab(Kind).coralogix.com/finalizer.
	Finalizer string `yaml:"finalizer"`
	// HideBodiesInLogs keeps the Create and Update bodies and responses out of the operator logs,
	// for a kind whose spec can hold secrets, such as a collector configuration with credentials.
	// The logs name the kind and the id only. It is an operator key; the shared iac module does not
	// know it.
	HideBodiesInLogs bool `yaml:"hideBodiesInLogs"`
	// Manifest holds the settings of the manifest of the kind: skip holds it back, computed states
	// which skipped fields the server owns.
	Manifest *ManifestSettings `yaml:"manifest"`
	// Recorder gives the reconciler an event recorder, so a hook can record an event, such as a
	// Warning for a setting that the API accepts and that can miss data. The registry sets it from
	// the manager. It needs a hook. It is an operator key; the shared iac module does not know it.
	Recorder bool `yaml:"recorder"`
	// Hooks names the handwritten steps that the generated lifecycle calls. Each hook is an
	// unexported method of the reconciler, defined in a handwritten file of the same package. Hooks
	// change the generated body; they never replace it. Mode existing only.
	Hooks []string `yaml:"hooks"`
	// Status declares status fields beside id, conditions, and printableStatus. A hook sets them.
	// Mode existing only.
	Status map[string]StatusField `yaml:"status"`
	// Content makes the CR hold the API resource as JSON text, not as fields. The CRD has no
	// schema for the resource: opgen models only its id. Mode existing only.
	Content *Content `yaml:"content"`
	// Spec declares spec fields of handwritten Go types that a hook reads. The generated
	// conversions do not use them. Mode existing only, and the kind needs a hook.
	Spec map[string]SpecField `yaml:"spec"`
	// UpdateMask "omit" sends no update mask in the PATCH body (api.updateMaskInBody), as a released
	// kind that never sent one. The server then updates each field in the body, and it replaces
	// the whole value of a field, nested oneOf arms included: a config of another arm replaces the
	// stored one. That lets Update change a nested oneOf through a mask that names only top-level
	// fields, which the shared module cannot check. Mode existing only.
	UpdateMask string `yaml:"updateMask"`
	// RequiredMayBeEmpty lists required strings that the released CR accepts empty, although the
	// contract does not set a minimum length. The CR keeps them required and sends them as they
	// are. Mode existing only.
	RequiredMayBeEmpty []EmptyAccepted `yaml:"requiredMayBeEmpty"`
	// KeepItemIDs names lists whose items the server gives an id, and gives a new one for each item
	// that an Update sends without it. The CR holds no ids, so Update reads the stored resource with
	// Get and writes the stored id into each item that has none, matching items by the values of
	// the fields in matchBy. A new item keeps no id. Both modes.
	KeepItemIDs *KeepItemIDs `yaml:"keepItemIDs"`
	// EmptyArms: map shows each oneOf arm whose component has no fields as a map with no properties
	// (MaxProperties=0), the form whose oneOf rules stay valid on Kubernetes 1.28 and older. An arm that
	// gains a field becomes a struct with no line to change. A stored {} is valid in both forms. It is
	// the kind-level form of the emptyObject field line, which a field of the kind can still state.
	// Existing kinds only: a new kind gets this form for every such arm, with no key.
	EmptyArms string `yaml:"emptyArms"`

	// SingletonID is the status id of a singleton: the API has one resource per team and no id.
	// It is an operator key. Mode existing only.
	SingletonID *SingletonID `yaml:"singletonID"` //nolint:tagliatelle // the key of the Terraform generator and of serverSetID, clientSetID

	// Inlined is set by the generator when it reshapes the contract: the object of the API
	// response that holds each field of an inline line on the resource.
	Inlined map[string]InlineParent `yaml:"-"`
	// FlattenedRequests is set by the generator: the inlined objects of which the Create and Update
	// bodies were flattened too, because the object has a oneOf that moved to the resource. The shared
	// model sees these requests flat, so a requestAs below such an object is for the renderer only.
	FlattenedRequests map[string]bool `yaml:"-"`
	// PrunedArms is set by the generator: the skipped arms of the oneOf group of the resource that
	// it removed from the response, because no request has them.
	PrunedArms []string `yaml:"-"`
	// OperationsResolved is set by the generator after it reads the operations of the kind: the
	// file's api.operations hold the pinned operations, and the ones that the contract names by
	// operationId suffix when the file pins none.
	OperationsResolved bool `yaml:"-"`
	// OperationsPinned is set with OperationsResolved: the file states api.operations itself.
	OperationsPinned bool `yaml:"-"`
	// UpdateIDInQuery is set by the generator when it reshapes the contract: Update takes the id in
	// the query parameter that api.idInQuery names, as Get and Delete do.
	UpdateIDInQuery bool `yaml:"-"`

	// hooksNode is the hooks key as the file writes it, nil without one. A written empty list is an
	// error, and a Go slice cannot tell it from a missing key.
	hooksNode *yaml.Node
	// apiNode is the api section as the file writes it, nil without one. A Go bool cannot tell a
	// written false from a missing key, so the checks of the api keys read the node.
	apiNode *yaml.Node
	// validatorsNode is the validators section as the file writes it, nil without one. A written
	// validators: null decodes as a missing section.
	validatorsNode *yaml.Node
}

// SingletonID is the singletonID key.
type SingletonID struct {
	// Fixed is the status id that Create writes. A released kind keeps the id that its objects
	// hold.
	Fixed string `yaml:"fixed"`
	// None keeps the released status of a singleton without an id.
	None bool `yaml:"none"`
}

// InlineParent is the object of the API response that holds an inlined field.
type InlineParent struct {
	// Field is the property of the resource that holds the object, Schema is its component.
	Field, Schema string
}

// UpsertDelete is the value of api.operations.delete for a singleton that the API cannot remove.
const UpsertDelete = "none"

// The operationIds of the PUT and the DELETE that opgen adds to the contract of an upsert, so that
// the shared module sees every lifecycle step. The generated code calls the Set operation for both
// Create and Update, and makes no Delete call.
const (
	UpsertPutSuffix    = "_UpsertPut"
	UpsertDeleteSuffix = "_UpsertDelete"
)

// DeleteAtGetPathSuffix ends the operationId of the DELETE that opgen adds on the path of Get for
// api.deleteAtGetPath. The generated code calls the operation of the file, never this one.
const DeleteAtGetPathSuffix = "_DeleteAtGetPath"

// FixedSingleton reports whether the kind is a singleton with its own Create, Update, and Delete
// calls and a fixed status id: singletonID.fixed without the upsert shape.
func (f *File) FixedSingleton() bool {
	return f != nil && !f.Upserts() && f.SingletonID != nil && f.SingletonID.Fixed != ""
}

// Upserts reports whether the kind is a singleton that one POST creates and replaces, and that the
// API cannot remove: api.operations names the POST as create and update, and delete is none.
func (f *File) Upserts() bool {
	return f != nil && f.API.Operations != nil && f.API.Operations.Delete == UpsertDelete
}

func (f *File) StatuslessSingleton() bool {
	return f != nil && f.SingletonID != nil && f.SingletonID.None
}

// UpsertOperations returns the operation ids that the shared module reads for an upsert: the ids of
// the PUT and the DELETE that opgen adds to the contract.
func (f *File) UpsertOperations() model.OperationIDs {
	o := f.API.Operations
	return model.OperationIDs{Create: o.Create, Get: o.Get, Update: o.Create + UpsertPutSuffix, Delete: o.Get + UpsertDeleteSuffix}
}

// ResponseMapFields returns the fields of the resource that responseMap lines name, in name order.
func (f *File) ResponseMapFields() []string {
	if f == nil {
		return nil
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(f.Types[f.Resource].Fields)) {
		if f.Types[f.Resource].Fields[name].ResponseMap {
			out = append(out, name)
		}
	}
	return out
}

// InlinedFields returns the fields of the resource that inline lines name, in name order.
func (f *File) InlinedFields() []string {
	if f == nil {
		return nil
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(f.Types[f.Resource].Fields)) {
		if f.Types[f.Resource].Fields[name].Inline {
			out = append(out, name)
		}
	}
	return out
}

// Content is the content key: the CR holds the resource as JSON from one of three sources, json,
// gzipJson, or configMapRef, as the released Dashboard does. Create and Update decode the JSON
// into the SDK type of the resource with Decode.
type Content struct {
	// Decode is the function that decodes the JSON text into the SDK type of the resource, as
	// <import path>.<Func>, with the signature func([]byte, any) error.
	Decode string `yaml:"decode"`
}

// DecodePackage and DecodeFunc split Decode into its import path and its function.
func (c *Content) DecodePackage() string {
	i := strings.LastIndex(c.Decode, ".")
	return c.Decode[:i]
}

func (c *Content) DecodeFunc() string {
	return c.Decode[strings.LastIndex(c.Decode, ".")+1:]
}

// SpecField is one handwritten spec field.
type SpecField struct {
	// Type is a Go type of the API package that a handwritten file defines. The field is a
	// pointer to it, optional.
	Type string `yaml:"type"`
	// Value makes the field the type itself with omitempty, not a pointer, as a released field of
	// a map type or of a type that marshals its own empty value, such as runtime.RawExtension.
	Value bool `yaml:"value"`
	// Description is the doc of the spec field, and so its description in the CRD. A handwritten
	// field has no contract to take it from.
	Description string `yaml:"description"`
}

// Hook names. The generated controller calls each one in a fixed place of the lifecycle.
const (
	// HookValidate runs first in Create and Update. An error stops before any API call.
	HookValidate = "validate"
	// HookBeforeCreate and HookBeforeUpdate change the request body before the API call.
	HookBeforeCreate = "beforeCreate"
	HookBeforeUpdate = "beforeUpdate"
	// HookAfterCreate runs after status.id and the finalizer are saved.
	HookAfterCreate = "afterCreate"
	// HookAfterUpdate runs after every successful Update, also when nothing changed.
	HookAfterUpdate = "afterUpdate"
	// HookBeforeDelete runs before the generated DELETE.
	HookBeforeDelete = "beforeDelete"
	// HookDelete runs in place of the generated DELETE.
	HookDelete = "delete"
	// HookAdopt runs in Create after beforeCreate. An id that it returns becomes status.id, and
	// the generated code does not call the API Create.
	HookAdopt = "adopt"
)

// HookNames lists every hook in the order of the lifecycle.
var HookNames = []string{HookValidate, HookBeforeCreate, HookAdopt, HookBeforeUpdate, HookAfterCreate, HookAfterUpdate, HookBeforeDelete, HookDelete}

// HasHook reports whether the file declares the hook.
func (f *File) HasHook(name string) bool {
	return f != nil && slices.Contains(f.Hooks, name)
}

// StatusField is one extra status field.
type StatusField struct {
	// Type is string, int32, int64, or bool. The Go field is a pointer with omitempty.
	Type string `yaml:"type"`
	// KeepOnCleanup keeps the field when a selector mismatch clears the remote status, as Dashboard
	// status.imported does.
	KeepOnCleanup bool `yaml:"keepOnCleanup"`
}

// StatusTypes are the allowed types of an extra status field.
var StatusTypes = []string{"string", "int32", "int64", "bool"}

// reservedStatusFields are the status fields that every generated kind has.
var reservedStatusFields = []string{"id", "conditions", "printableStatus"}

// Validators is the validators section.
type Validators struct {
	// Inferred: false drops the contract limits (lengths, bounds, patterns, item counts) from the
	// markers, as the released kind has none. A required field stays required, and an enum keeps
	// its values. true keeps the limits.
	Inferred *bool `yaml:"inferred"`
	// Fields changes released validation at one CR spec path. Unlisted fields follow the contract.
	Fields map[string]Validation `yaml:"fields"`
}

// Validation changes the validation markers of one released CR spec path.
type Validation struct {
	// Inferred overrides validators.inferred for this path's contract limits and default.
	Inferred *bool `yaml:"inferred"`
	// Remove names exact generated markers. Add supplies released markers.
	Remove []string `yaml:"remove"`
	Add    []string `yaml:"add"`
}

// API is the api section: the API keys of the iac module.
type API struct {
	iacoverrides.API `yaml:",inline"`
	// RequestValues sets fields beside a request wrapper from the CR or a generated value.
	RequestValues map[string]map[string]RequestValue `yaml:"requestValues"`
	// UpdateMask changes the paths of the update mask of a PATCH Update.
	UpdateMask *UpdateMask `yaml:"updateMask"`
	// AdoptStatuses lists the statuses of a batch Create result (api.batchWrite.createResult.status)
	// that mean the resource already exists, such as an ALREADY_EXISTS status. The result then
	// holds the existing resource, and Create takes its id as status.id instead of failing, so a
	// retry after a lost status write, and a re-applied CR whose remote resource was only
	// deactivated, both sync. The next Update writes the spec over the existing resource. Mode
	// existing only.
	AdoptStatuses []string `yaml:"adoptStatuses"`
	// UpdateResultItems names the property of the batch Update response that lists the resources
	// that the API updated, such as users. A response that does not list the id of the CR is an
	// error: the API did not update the resource. The items have the type of the resource, and the
	// id is a string. Mode existing only.
	UpdateResultItems string `yaml:"updateResultItems"`
	// GetAtOwnPath says that Get has a path of its own, such as /things/id/{id}, while Update and
	// Delete are on the Create path plus the id, such as /things/{id}. opgen gives the shared module
	// a contract where Get is on the item path of Update, because the generated code calls the
	// operations by name and never by path.
	GetAtOwnPath bool `yaml:"getAtOwnPath"`
	// IDInQuery names the query parameter of Get and Delete that takes the id, such as
	// GET /things?id=<id>. Update takes the id in the body, or in the same optional query parameter.
	// opgen gives the shared module a contract where the id is a path parameter of Get and Delete
	// (and of Update, when it has the query parameter), and the generated code sets it with the
	// query setter of the SDK. Mode existing only, with customMethods. The operations are the ones
	// that api.operations pin, or that the contract names by operationId suffix.
	IDInQuery string `yaml:"idInQuery"`

	// DeleteAtGetPath says that Delete is a call with no id and no body, such as POST /things/disable,
	// on a path of its own, while Get, Create, and Update are on one path with no id. The API has
	// one resource per team, and removing it is a call of its own. opgen gives the shared module a
	// contract where Delete is a DELETE on the path of Get, because the generated code calls the
	// operations by name and never by path.
	DeleteAtGetPath bool `yaml:"deleteAtGetPath"`
}

// UpdateMask changes the paths of the update mask of a PATCH Update.
type UpdateMask struct {
	// Nested names object fields of the resource that the mask names by the paths of their fields,
	// such as family.active, when the API rejects the bare object path. A oneOf in the object adds
	// the path of the arm that the CR sets, and no other arm.
	Nested []string `yaml:"nested"`
}

// RequestValue names the source of a string field beside a request wrapper.
type RequestValue struct {
	// Source is spec.<field>, uuid, literal, field, or omit. field makes the sibling a spec field of
	// its own name: an optional string with the description of the contract, sent when it is set.
	// omit never sends the sibling, which must be optional.
	Source string `yaml:"source"`
	// Value is the value of a literal source, or the prefix of a uuid source.
	Value string `yaml:"value"`
}

func (a API) Check() error {
	if err := a.API.Check(); err != nil {
		return err
	}
	if len(a.AdoptStatuses) != 0 && (a.BatchWrite == nil || a.BatchWrite.CreateResult == nil) {
		return errors.New("api.adoptStatuses names statuses of the batch Create result: set api.batchWrite.createResult")
	}
	if a.UpdateResultItems != "" && a.BatchWrite == nil {
		return errors.New("api.updateResultItems is for a batch Update: set api.batchWrite")
	}
	if a.GetAtOwnPath {
		switch {
		case a.GetByIDs != "" || a.GetFromList != nil || a.Overwrite != nil || a.Operations != nil && a.Operations.Delete == UpsertDelete:
			return errors.New("api.getAtOwnPath is for a resource with the id in the path of Get and Update; it cannot go with getByIDs, getFromList, overwrite, or delete: none")
		}
	}
	if a.IDInQuery != "" {
		switch {
		case !a.CustomMethods:
			return errors.New("api.idInQuery is for a resource whose Update takes no id in its path: set customMethods")
		// The shared check above requires a delete operation, so an empty one never reaches here.
		case a.GetAtOwnPath || a.GetByIDs != "" || a.GetFromList != nil || a.Overwrite != nil || a.Operations != nil && a.Operations.Delete == UpsertDelete:
			return errors.New("api.idInQuery cannot go with getAtOwnPath, getByIDs, getFromList, overwrite, or delete: none")
		}
	}
	if a.DeleteAtGetPath {
		switch {
		case a.Operations == nil || a.Operations.Delete == "" || a.Operations.Delete == UpsertDelete:
			return errors.New("api.deleteAtGetPath needs api.operations, which name the call that removes the resource as delete")
		case a.GetAtOwnPath || a.GetByIDs != "" || a.GetFromList != nil || a.Overwrite != nil || a.Delete != nil:
			return errors.New("api.deleteAtGetPath is for a singleton whose calls take no id; it cannot go with getAtOwnPath, getByIDs, getFromList, overwrite, or the api.delete section")
		}
	}
	if a.UpdateMask != nil {
		if len(a.UpdateMask.Nested) == 0 {
			return errors.New("api.updateMask: name an object field in nested")
		}
		seen := map[string]bool{}
		for _, name := range a.UpdateMask.Nested {
			if name == "" || strings.Contains(name, ".") {
				return fmt.Errorf("api.updateMask.nested: %q must be a top-level field of the resource", name)
			}
			if seen[name] {
				return fmt.Errorf("api.updateMask.nested: %s is listed twice", name)
			}
			seen[name] = true
		}
	}
	if len(a.RequestValues) == 0 {
		return nil
	}
	if a.RequestWrapper == "" {
		return errors.New("api.requestValues needs api.requestWrapper")
	}
	for _, operation := range slices.Sorted(maps.Keys(a.RequestValues)) {
		fields := a.RequestValues[operation]
		if operation != "create" && operation != "update" {
			return fmt.Errorf("api.requestValues.%s: want create or update", operation)
		}
		if len(fields) == 0 {
			return fmt.Errorf("api.requestValues.%s: no fields", operation)
		}
		for _, name := range slices.Sorted(maps.Keys(fields)) {
			source := fields[name]
			if name == "" || name == a.RequestWrapper {
				return fmt.Errorf("api.requestValues.%s.%s: name a field beside the wrapper", operation, name)
			}
			switch {
			case source.Source == "field", source.Source == "omit":
				if source.Value != "" {
					return fmt.Errorf("api.requestValues.%s.%s: %s cannot set value", operation, name, source.Source)
				}
				if !validJSONName(name) {
					return fmt.Errorf("api.requestValues.%s.%s: %q is not a CR property name", operation, name, name)
				}
			case source.Source == "uuid", source.Source == "literal":
				if source.Source == "literal" && source.Value == "" {
					return fmt.Errorf("api.requestValues.%s.%s: literal needs a value", operation, name)
				}
			case strings.HasPrefix(source.Source, "spec.") && len(source.Source) > len("spec."):
				if source.Value != "" {
					return fmt.Errorf("api.requestValues.%s.%s: spec source cannot set value", operation, name)
				}
			default:
				return fmt.Errorf("api.requestValues.%s.%s: source is not spec.<field>, uuid, literal, field, or omit", operation, name)
			}
		}
	}
	return nil
}

// Type is the lines of one component.
type Type struct {
	Fields map[string]Field `yaml:"fields"`
	Groups map[string]Group `yaml:"groups"`
	// ExactlyOneOf is the key of the resource, for the fields of this component.
	ExactlyOneOf [][]string `yaml:"exactlyOneOf"`
	// RequestWrapper is the property of the request object of a nested component that holds its
	// fields, for example policy in {"policy": {...}, "logRules": {...}}. The CR shows the fields
	// beside the other fields of the component, as Get does. Mode existing only.
	RequestWrapper string `yaml:"requestWrapper"`
	// Ignored lists released CR fields of the component that the API does not have, such as a
	// deprecated field that was never sent. The CR keeps each one, so stored objects and manifests
	// that set it stay valid, and Create and Update never send it. Existing kinds only.
	Ignored map[string]IgnoredField `yaml:"ignored"`
	// UnsupportedArms are oneOf arms of this component that the released CR never had, such as an
	// arm that another kind manages. They stay out of the CR and the requests. Existing kinds only.
	UnsupportedArms []UnsupportedArm `yaml:"unsupportedArms"`
}

// KeepItemIDs is the keepItemIDs key.
type KeepItemIDs struct {
	// StoredAt is the property of the Get response that holds the resource, when the response wraps
	// it. Empty when the response is the resource.
	StoredAt string `yaml:"storedAt"`
	// Lists are the lists whose item ids Update keeps.
	Lists []KeepItemIDsList `yaml:"lists"`
}

// KeepItemIDsList is one list of keepItemIDs.
type KeepItemIDsList struct {
	// List is the path of the list in the Update body, as API properties joined by dots.
	List string `yaml:"list"`
	// ID is the property of an item that holds its id.
	ID string `yaml:"id"`
	// MatchBy are the paths, inside an item, of the values that identify it.
	MatchBy []string `yaml:"matchBy"`
}

// EmptyAccepted is one required string that the CR accepts empty.
type EmptyAccepted struct {
	// Path ends the location of the field in the contract: the property of the object and the
	// property of the field, such as parseParameters.destinationField. It must be unambiguous: an
	// entry that matches no required string is an error.
	Path string `yaml:"path"`
	// Reason says why the CR accepts the empty value.
	Reason string `yaml:"reason"`
	// Derived marks an entry that the generator made from the knobs of the contract, not one that
	// the file states. It is not reported unused: a request may not have the field.
	Derived bool `yaml:"-"`
}

// UnsupportedArm is one oneOf arm that the CR does not offer.
type UnsupportedArm struct {
	// Arm is the API property of the arm.
	Arm string `yaml:"arm"`
	// Reason says why the CR does not offer the arm.
	Reason string `yaml:"reason"`
}

// IgnoredField is one released CR field that the API does not have.
type IgnoredField struct {
	// Type is the Go type of the CR field: string, []string, or bool.
	Type string `yaml:"type"`
	// Doc is the description of the CR field. It says why the field has no effect.
	Doc string `yaml:"doc"`
	// Default is the Kubernetes default of the field, such as true for a bool. Empty means none.
	Default string `yaml:"default"`
}

// IgnoredTypes are the allowed types of an ignored field.
var IgnoredTypes = []string{"string", "[]string", "bool"}

// Group is a released CR object that holds fields from one API component.
type Group struct {
	Fields []string `yaml:"fields"`
	// RequireOne keeps the released exactly-one rule of the arms of the group.
	RequireOne bool `yaml:"requireOne"`
	// Optional lets a CR leave the group out. The Go field is a pointer, and a request skips the
	// fields of a missing group. Use it when a new API field replaces the fields of the group, and
	// ExactlyOneOf states the choice. The released CRD requires the group, so this loosens it.
	Optional bool `yaml:"optional"`
}

// Field is one field line.
type Field struct {
	// Collection keeps an API set as a released CR list.
	Collection string `yaml:"collection"`
	// ListMapKey identifies items when the released list is a Kubernetes list-map.
	ListMapKey string `yaml:"listMapKey"`
	// EmptyObject keeps the released map form of an object with no fields.
	EmptyObject string `yaml:"emptyObject"`
	// CreateAs names Create-body fields that hold the parts of an object that Update and Get nest,
	// such as {limit: permutationsLimit}. The CR keeps the flat Create fields; Update builds the
	// object when one of them is set. It applies to a field of the resource in an existing kind.
	CreateAs map[string]string `yaml:"createAs"`
	// SendNullAsEmpty sends "" for an optional string, or [] for an optional list, in Create and
	// Update when the CR leaves the field out. Use it when the API keeps the stored value of an
	// omitted field on a full replace, or needs [] instead of null.
	SendNullAsEmpty bool `yaml:"sendNullAsEmpty"`
	// Skip omits an API field from the CR and requests. The field can belong to the resource or to
	// a nested component. A nested skip applies to every CR path of the component. Skipping a oneOf
	// arm removes the arm. A root oneOf with fewer than two arms left is no group.
	Skip bool `yaml:"skip"`
	// Immutable keeps a released CR field that cannot change after Create, when the PATCH Update
	// of the API accepts it. The CRD rejects a change of the field, and Update leaves it out, as
	// for a field that only Create has. A top-level field of an existing kind with a PATCH Update.
	Immutable bool `yaml:"immutable"`
	// Ref makes a string id of another resource a reference (way 2): the custom resource sets
	// backendRef.id, or resourceRef, the custom resource that manages the other resource.
	Ref *Ref `yaml:"ref"`
	// ReadOnly states that the server owns this field, even when the contract does not.
	ReadOnly bool `yaml:"readOnly"`
	// Required and Optional keep the released CRD presence rule.
	Required bool `yaml:"required"`
	Optional bool `yaml:"optional"`
	// OmitEmptyInRequest keeps a required collection out of the API request when it is empty.
	OmitEmptyInRequest bool `yaml:"omitEmptyInRequest"`
	// Name is the released CR property name when it differs from the API property.
	Name string `yaml:"name"`
	// RequireOne keeps the released exactly-one rule for a oneOf that allows no arm in the CR.
	RequireOne bool `yaml:"requireOne"`
	// Unwrap overrides the component-wide wrapper choice at this field.
	Unwrap *bool `yaml:"unwrap"`
	// RequestValueBy sends a hidden API value chosen by the populated object arm.
	RequestValueBy map[string]string `yaml:"requestValueBy"`
	// RequestAs is the path of the property that holds the field in the Create and Update bodies,
	// when it is not the name of the field. A dot goes into an object: "integrationParameters.parameters".
	// The CR keeps the name of the field. It applies to a field of the resource in an existing kind,
	// and, with one segment, to a field of a nested component.
	RequestAs string `yaml:"requestAs"`
	// Negate states that the request sends the opposite of this boolean field, under the name that
	// requestAs gives: the CR holds the request value (disabled) where a read has the opposite
	// (enabled). A renderer that writes the CR from a read negates the value. Create and Update send
	// the CR value as it is. Mode existing only.
	Negate bool `yaml:"negate"`
	// UpdateAs names the Update-body field when it differs from Create and Get.
	UpdateAs string `yaml:"updateAs"`
	// UpdateDefault is the value that a new resource has in a field that only Update and Get have:
	// Create cannot send it. Create follows with an Update when the CR sets another value. It
	// applies to a field of the resource in an existing kind.
	UpdateDefault string `yaml:"updateDefault"`
	// ItemName shows a list of objects as the strings of one property of the items, for an API
	// whose response holds each item as an object and whose requests send the property, such as a
	// preset {name, permissions} in Get and its name in Create. Mode existing only.
	ItemName string `yaml:"itemName"`
	// SetByHook leaves the field out of the CR and the generated requests: the beforeCreate and
	// beforeUpdate hooks set it in the body, from spec fields that the spec key adds. Create and
	// Update always build the objects of its requestAs path, so the hook finds them. It applies
	// to a field of the resource in an existing kind, and the line can set only requestAs.
	SetByHook bool `yaml:"setByHook"`
	// ServerOwned marks a field of an item of the list that an overwrite resource writes, such as the
	// id of a retention tag: the server sets it, and the write requires it. The CR has no field for
	// it. The generated Update reads the list with Get and copies the field from the item at the
	// same position. Such a write can only update the items, never add or remove one, so Delete
	// makes no call. It applies to a field of a nested component, in both modes.
	ServerOwned bool `yaml:"serverOwned"`
	// Inline shows the fields of an optional object beside the other fields of its component, as the
	// released CR does. Create and Update rebuild the object when the CR sets one of them. Mode
	// existing only.
	Inline bool `yaml:"inline"`
	// JoinedBy shows a string that holds several values as a list. Create and Update join the items
	// with this separator. Mode existing only.
	JoinedBy string `yaml:"joinedBy"`
	// Description replaces the contract description of the CR field, when the contract text does
	// not fit the released CR, such as a deprecation that points at a field the CR does not have.
	// Mode existing only.
	Description string `yaml:"description"`
	// IntegerNames shows an integer API field, or the items of a list of integers, as names, such as
	// the days of a week. The CR accepts only these names, in this order. Create and Update send the
	// integer of each name. Mode existing only.
	IntegerNames []IntegerName `yaml:"integerNames"`
	// SecretRef lets the CR read a string field, or the values of a map of strings, from a Secret
	// in the namespace of the CR. A string gets the sibling <name>SecretKeyRef, and a map gets
	// <name>FromSecret. The literal stays as it is, and is optional. Create and Update read the
	// Secret on every write, and the controller watches the Secrets that a CR names.
	SecretRef bool `yaml:"secretRef"`
	// InArms shows a top-level field of the resource in each listed oneOf arm instead of at the top
	// of the spec, as a released CR does. Create and Update send the value of the arm that the CR
	// sets. Mode existing only.
	InArms []string `yaml:"inArms"`
	// ReleasedLimits states that the Create, Update, and response schemas of the field carry
	// different limits, and that the CR holds none of them. The API enforces the limits of the
	// request itself, and the kind states the limits that the CR needs with validators.fields. It
	// is a fact of the contract, so the shared iac module reads the key. Mode existing only.
	ReleasedLimits bool `yaml:"releasedLimits"`
	// ResponseMap says that the requests send this field of the resource as a list, while the
	// response holds the same items as a map from an id that the server makes. opgen gives the shared
	// module a response with a list. The operator never reads the field from a response. Mode
	// existing only.
	ResponseMap bool `yaml:"responseMap"`
	// NumericString shows a string that holds an unsigned decimal number (pattern ^[0-9]+$), such as
	// a limit that the API sends as text, as an integer, as a released CR does. Create and Update
	// send the decimal text of the integer. The text limits of the contract do not apply to the
	// integer. Mode existing only.
	NumericString bool `yaml:"numericString"`
	// ValueFrom lets a CR source a string from a Secret: the CR gets a sibling field that holds a
	// reference, and Create and Update send the Secret value in the API string. Mode existing only.
	ValueFrom *ValueFrom `yaml:"valueFrom"`
	// DropItemWhen states that a renderer must not show the list item or map value that holds this
	// field when the field has this value (a bool, a string, or a number). It is for a field that the
	// CR does not have, such as a contract read-only flag that marks an item that the service owns and
	// the operator refuses. It changes only the manifest, which a tool that renders configuration
	// reads. The line can set no other key.
	DropItemWhen any `yaml:"dropItemWhen"`
}

// IntegerName is one CR spelling of an integer API value.
type IntegerName struct {
	Name  string `yaml:"name"`
	Value int64  `yaml:"value"`
}

// ValueFrom is the valueFrom key of a field line. The API accepts only a literal, so the Secret is
// a feature of the custom resource: the operator reads it when it builds the request. It is not a
// fact of the API contract, so the shared iac module does not know it.
type ValueFrom struct {
	// Secret is the CR property name of the new sibling field, a corev1.SecretKeySelector.
	Secret string `yaml:"secret"`
}

// Enum records the rejected API values and the custom resource spellings of an enum. The accepted
// values are the contract values, without the zero value and the rejected values. A new contract
// value is accepted without a change of this line.
type Enum struct {
	Zero       string            `yaml:"zero"`
	RejectZero bool              `yaml:"rejectZero"`
	Verbatim   bool              `yaml:"verbatim"`
	TrimPrefix string            `yaml:"trimPrefix"`
	Names      map[string]string `yaml:"names"`
	Aliases    map[string]string `yaml:"aliases"`
	// Order lists API values in the order of the released CRD. The CR enum lists them first, in
	// this order, then the accepted values that the line does not list, in contract order.
	Order    []string        `yaml:"order"`
	Rejected []RejectedValue `yaml:"rejected"`
	// Released lists CR spellings that a released CRD accepts and the API no longer has. The CR enum
	// keeps them after the accepted values, so stored objects stay valid, and the conversion
	// rejects them. A new contract value still reaches the CR enum with no edit of the line.
	Released []ReleasedValue `yaml:"released"`
	// Values is the removed list of accepted values. The key is read only to tell the user to delete it.
	Values []string `yaml:"values"`
}

// RejectedValue is an API value that the operator does not accept, with the reason.
type RejectedValue struct {
	Value  string `yaml:"value"`
	Reason string `yaml:"reason"`
}

// ReleasedValue is a CR spelling that a released CRD accepts and the API no longer has, with the reason.
type ReleasedValue struct {
	Value  string `yaml:"value"`
	Reason string `yaml:"reason"`
}

// UnmarshalYAML reads the mapping form. The old plain string form gets a message that shows the new form.
func (r *RejectedValue) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return fmt.Errorf("rejected: write {value: %s, reason: <why the operator cannot accept it>} instead of the plain value", node.Value)
	}
	type plain RejectedValue
	return node.Decode((*plain)(r))
}

// RejectedAPIValues returns the API values of the rejected list.
func (e Enum) RejectedAPIValues() []string {
	values := make([]string, len(e.Rejected))
	for i, rejected := range e.Rejected {
		values[i] = rejected.Value
	}
	return values
}

// IsRejected reports whether an API value is in the rejected list.
func (e Enum) IsRejected(value string) bool {
	return slices.ContainsFunc(e.Rejected, func(r RejectedValue) bool { return r.Value == value })
}

// Ordered returns the accepted API values in the order of the line: the values of order first, then
// the others in the order given. A new contract value keeps its place at the end.
func (e Enum) Ordered(accepted []string) []string {
	if len(e.Order) == 0 {
		return accepted
	}
	ordered := make([]string, 0, len(accepted))
	ordered = append(ordered, e.Order...)
	for _, value := range accepted {
		if !slices.Contains(e.Order, value) {
			ordered = append(ordered, value)
		}
	}
	return ordered
}

// Ref is the ref key of a field line.
type Ref struct {
	// Kind is the kind of the custom resource that resourceRef names. Its status id is sent.
	Kind string `yaml:"kind"`
	// Form selects a reference shape other than the default backendRef or resourceRef: split,
	// named, or namedBackendOnly.
	Form string `yaml:"form"`
	// ResourceField is the second CR field of a split reference.
	ResourceField string `yaml:"resourceField"`
	// Lookup names a Go function that resolves a backend name through a second SDK client.
	Lookup string `yaml:"lookup"`
	// IDField is the Go name of a handwritten namedBackendOnly type's backend id field.
	IDField string `yaml:"idField"`
	// Version is the API version of the referenced custom resource; v1alpha1 is the default.
	Version string `yaml:"version"`
	// BackendIDType keeps a released numeric backendRef.id type, such as uint32.
	BackendIDType string `yaml:"backendIdType"`
	// StatusField is the status field of the referenced custom resource that holds the value to
	// send, when it is not status.id, such as externalId for the numeric id of an outbound webhook.
	// It needs a named reference with an integer id.
	StatusField string `yaml:"statusField"`
	// Type is NCRef when a released CR uses its one-rule reference validation. Without it,
	// generated fields use ResourceIDRef and its four rules.
	Type string `yaml:"type"`
}

// ManifestSettings are the settings of the manifest of a kind.
type ManifestSettings struct {
	// Skip holds the manifest of the kind back and says why. The generator then writes no manifest
	// for the kind (and removes one that exists), and it prints the reason. The CR, the requests,
	// and the other generated files do not change. Use it for a kind whose manifest would state a
	// shape wrongly until the API changes: the line goes when the manifest is right.
	Skip string `yaml:"skip"`
	// Computed lists API fields that a skip line leaves out of the CR and that the server owns: the
	// API reads the field back with a value of its own, such as an item that it adds to every
	// resource, and no request carries it. Without the entry the manifest says "skipped", and a
	// renderer that finds a value in a skipped field refuses the export. The entry makes the
	// manifest say "computed", so a renderer leaves the value out, as it does for any field that the
	// server owns. It changes only the manifest: the CR, the requests, and the sample stay as they
	// are. Mode existing only. A new kind states it in the contract, with a read-only field.
	Computed []ManifestComputed `yaml:"computed"`
}

// ManifestComputed names one skipped field that the server owns.
type ManifestComputed struct {
	// Path is the manifest path of the field, as the manifest lists it, such as items[].weight.
	// The field must be a field that a skip line leaves out.
	Path string `yaml:"path"`
	// Reason says what the server puts in the field.
	Reason string `yaml:"reason"`
}

// Line is one field line: the component and the field that it names.
type Line struct {
	Component, Field string
}

func (l Line) String() string { return "types." + l.Component + ".fields." + l.Field }

// Parse reads the file. An unknown key or a wrong value is an error.
func Parse(data []byte) (*File, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var f File
	if err := dec.Decode(&f); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s is empty", FileName)
		}
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	f.hooksNode = section(&doc, "hooks")
	f.apiNode = section(&doc, "api")
	f.validatorsNode = section(&doc, "validators")
	if err := f.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	f.leaveServerOwnedOut()
	return &f, nil
}

// leaveServerOwnedOut gives a serverOwned field the rest of the setByHook treatment: the CR and the
// generated conversions leave it out. The generated controller sets it from Get.
func (f *File) leaveServerOwnedOut() {
	for _, line := range f.Lines() {
		if field := f.Types[line.Component].Fields[line.Field]; field.ServerOwned {
			field.SetByHook = true
			f.Types[line.Component].Fields[line.Field] = field
		}
	}
}

// HasServerOwned reports whether a field of the written list is owned by the server
// (serverOwned). The write then only updates items: it cannot add or remove one.
func (f *File) HasServerOwned() bool {
	for _, line := range f.Lines() {
		if f.Field(line.Component, line.Field).ServerOwned {
			return true
		}
	}
	return false
}

func (f *File) check() error {
	if f.Resource == "" {
		return errors.New("resource is required")
	}
	if f.Mode != ModeExisting && f.Mode != ModeNew {
		return fmt.Errorf("mode is %q, want %q or %q", f.Mode, ModeExisting, ModeNew)
	}
	if err := f.checkAPI(); err != nil {
		return err
	}
	if err := f.checkValidators(); err != nil {
		return err
	}
	if err := f.checkSingleton(); err != nil {
		return err
	}
	if err := f.checkFinalizer(); err != nil {
		return err
	}
	if err := f.checkManifest(); err != nil {
		return err
	}
	if err := f.checkHooks(); err != nil {
		return err
	}
	if err := f.checkStatus(); err != nil {
		return err
	}
	if err := f.checkContent(); err != nil {
		return err
	}
	if err := f.checkSpec(); err != nil {
		return err
	}
	for _, component := range slices.Sorted(maps.Keys(f.Types)) {
		wrapper := f.Types[component].RequestWrapper
		switch {
		case wrapper == "":
		case f.Mode != ModeExisting:
			return fmt.Errorf("types.%s.requestWrapper: a new kind follows the contract", component)
		case component == f.Resource:
			return fmt.Errorf("types.%s.requestWrapper: use api.requestWrapper for the resource", component)
		case !validJSONName(wrapper):
			return fmt.Errorf("types.%s.requestWrapper: %q is not a property name", component, wrapper)
		}
	}
	if err := f.checkIgnored(); err != nil {
		return err
	}
	if err := f.checkUnsupportedArms(); err != nil {
		return err
	}
	if err := f.checkEmptyArms(); err != nil {
		return err
	}
	if err := f.checkRequiredMayBeEmpty(); err != nil {
		return err
	}
	if err := f.checkKeepItemIDs(); err != nil {
		return err
	}
	if err := f.checkUpdateMask(); err != nil {
		return err
	}
	for _, line := range f.Lines() {
		field := f.Types[line.Component].Fields[line.Field]
		if !field.Skip && !field.ReleasedLimits && !field.SendNullAsEmpty && len(field.CreateAs) == 0 && field.Ref == nil && !field.ReadOnly && !field.Required && !field.Optional && !field.OmitEmptyInRequest && field.Name == "" && !field.RequireOne && field.Unwrap == nil && len(field.RequestValueBy) == 0 && field.Collection == "" && field.ListMapKey == "" && field.EmptyObject == "" && field.RequestAs == "" && field.UpdateAs == "" && field.UpdateDefault == "" && field.ItemName == "" && !field.Inline && field.JoinedBy == "" && field.Description == "" && !field.Immutable && len(field.IntegerNames) == 0 && !field.SetByHook && !field.ServerOwned && !field.SecretRef && len(field.InArms) == 0 && field.ValueFrom == nil && !field.NumericString && field.DropItemWhen == nil && !field.ResponseMap && !field.Negate {
			return fmt.Errorf("%s: the line sets no key", line)
		}
		if field.DropItemWhen != nil {
			switch field.DropItemWhen.(type) {
			case bool, string, int, int64, uint64, float64:
			default:
				return fmt.Errorf("%s.dropItemWhen: the value must be a bool, a string, or a number", line)
			}
			if !reflect.DeepEqual(field, Field{DropItemWhen: field.DropItemWhen}) {
				return fmt.Errorf("%s.dropItemWhen: the line cannot set another key", line)
			}
		}
		if field.Skip && (field.ReleasedLimits || field.SendNullAsEmpty || len(field.CreateAs) != 0 || field.Ref != nil || field.ReadOnly || field.Required || field.Optional || field.OmitEmptyInRequest || field.Name != "" || field.RequireOne || field.Unwrap != nil || len(field.RequestValueBy) != 0 || field.Collection != "" || field.ListMapKey != "" || field.EmptyObject != "" || field.RequestAs != "" || field.UpdateAs != "" || field.UpdateDefault != "" || field.ItemName != "" || field.Inline || field.JoinedBy != "" || field.Description != "" || field.Immutable || len(field.IntegerNames) != 0 || field.SetByHook || field.ServerOwned || field.SecretRef || len(field.InArms) != 0 || field.ValueFrom != nil || field.NumericString || field.ResponseMap || field.Negate) {
			return fmt.Errorf("%s.skip: skip cannot change another property of the CR field", line)
		}
		if field.ServerOwned {
			switch {
			case line.Component == f.Resource:
				return fmt.Errorf("%s.serverOwned: it applies to a field of an item of the written list, not to a field of the resource", line)
			case f.API.Overwrite == nil:
				return fmt.Errorf("%s.serverOwned: it applies to an overwrite resource (api.overwrite)", line)
			case !reflect.DeepEqual(field, Field{ServerOwned: true}):
				return fmt.Errorf("%s.serverOwned: the line cannot set another key", line)
			}
		}
		if field.SetByHook {
			switch {
			case f.Mode != ModeExisting:
				return fmt.Errorf("%s.setByHook: a new kind follows the contract", line)
			case !f.HasHook(HookBeforeCreate) || !f.HasHook(HookBeforeUpdate):
				return fmt.Errorf("%s.setByHook: declare the beforeCreate and beforeUpdate hooks that set the field", line)
			case field.SendNullAsEmpty || len(field.CreateAs) != 0 || field.Ref != nil || field.ReadOnly || field.Required || field.Optional || field.OmitEmptyInRequest || field.Name != "" || field.RequireOne || field.Unwrap != nil || len(field.RequestValueBy) != 0 || field.Collection != "" || field.ListMapKey != "" || field.EmptyObject != "" || field.UpdateAs != "" || field.UpdateDefault != "" || field.ItemName != "" || field.Inline || field.JoinedBy != "" || field.Description != "" || field.Immutable || len(field.IntegerNames) != 0 || field.SecretRef || len(field.InArms) != 0 || field.NumericString || field.ResponseMap:
				return fmt.Errorf("%s.setByHook: the line can set only requestAs", line)
			}
		}
		if field.Immutable {
			switch {
			case f.Mode != ModeExisting:
				return fmt.Errorf("%s.immutable: a new kind follows the contract", line)
			case line.Component != f.Resource:
				return fmt.Errorf("%s.immutable: only a top-level field of the resource can be immutable", line)
			case field.ReadOnly || len(field.CreateAs) != 0 || field.RequestAs != "" || field.UpdateAs != "" || len(field.RequestValueBy) != 0:
				return fmt.Errorf("%s.immutable: the line cannot set readOnly, createAs, requestAs, updateAs, or requestValueBy", line)
			}
		}
		if field.Skip && f.Mode != ModeExisting {
			return fmt.Errorf("%s.skip: a new kind follows the contract", line)
		}
		if len(field.CreateAs) != 0 {
			if f.Mode != ModeExisting {
				return fmt.Errorf("%s.createAs: a new kind follows the contract", line)
			}
			if line.Component != f.Resource {
				return fmt.Errorf("%s.createAs: it applies only to a field of the resource", line)
			}
			if err := (iacoverrides.Field{CreateAs: field.CreateAs}).Check(); err != nil {
				return fmt.Errorf("%s.%w", line, err)
			}
			if field.SendNullAsEmpty || field.Ref != nil || field.ReadOnly || field.Required || field.Optional || field.Name != "" || field.RequireOne || field.Unwrap != nil || len(field.RequestValueBy) != 0 || field.Collection != "" || field.ListMapKey != "" || field.EmptyObject != "" || field.RequestAs != "" || field.UpdateAs != "" {
				return fmt.Errorf("%s.createAs: the line cannot set another key", line)
			}
		}
		if field.RequestAs != "" {
			// A new overwrite resource states the name that the write gives its list: the contract
			// cannot say that the list of Get is the list of the write.
			overwriteList := f.API.Overwrite != nil && line.Component == f.Resource && !strings.Contains(field.RequestAs, ".")
			if f.Mode != ModeExisting && !overwriteList {
				return fmt.Errorf("%s.requestAs: a new kind follows the contract", line)
			}
			if line.Component != f.Resource && strings.Contains(field.RequestAs, ".") {
				return fmt.Errorf("%s.requestAs: a field of a nested component takes a name, not a path", line)
			}
			if err := (iacoverrides.Field{RequestAs: field.RequestAs}).Check(); err != nil {
				return fmt.Errorf("%s.%w", line, err)
			}
			if field.Ref != nil || field.ReadOnly || len(field.RequestValueBy) != 0 || field.Unwrap != nil {
				return fmt.Errorf("%s.requestAs: the line cannot set ref, readOnly, requestValueBy, or unwrap", line)
			}
		}
		if field.Negate {
			switch {
			case f.Mode != ModeExisting:
				return fmt.Errorf("%s.negate: a new kind follows the contract", line)
			case field.RequestAs == "":
				return fmt.Errorf("%s.negate: name the request field with requestAs, the opposite of this one", line)
			case field.Skip || field.Ref != nil || field.ReadOnly || field.Unwrap != nil || len(field.RequestValueBy) != 0 || len(field.CreateAs) != 0 || field.JoinedBy != "" || field.Inline || field.SendNullAsEmpty || field.Collection != "":
				return fmt.Errorf("%s.negate: the line cannot set skip, ref, readOnly, unwrap, requestValueBy, createAs, joinedBy, inline, sendNullAsEmpty, or collection", line)
			}
		}
		if field.UpdateAs != "" {
			if f.Mode != ModeExisting || line.Component != f.Resource {
				return fmt.Errorf("%s.updateAs: use it on a released resource field", line)
			}
			if err := (iacoverrides.Field{UpdateAs: field.UpdateAs}).Check(); err != nil {
				return fmt.Errorf("%s.%w", line, err)
			}
			if field.Ref != nil || field.ReadOnly || len(field.RequestValueBy) != 0 || field.Unwrap != nil || len(field.CreateAs) != 0 {
				return fmt.Errorf("%s.updateAs: the line cannot set ref, readOnly, requestValueBy, unwrap, or createAs", line)
			}
		}
		if field.UpdateDefault != "" {
			switch {
			case f.Mode != ModeExisting || line.Component != f.Resource:
				return fmt.Errorf("%s.updateDefault: use it on a released resource field", line)
			case field.Ref != nil || field.ReadOnly || len(field.RequestValueBy) != 0 || len(field.CreateAs) != 0 || field.RequestAs != "" || field.Immutable:
				return fmt.Errorf("%s.updateDefault: the line cannot set ref, readOnly, requestValueBy, createAs, requestAs, or immutable", line)
			}
		}
		if field.ItemName != "" {
			switch {
			case f.Mode != ModeExisting:
				return fmt.Errorf("%s.itemName: a new kind follows the contract", line)
			case !validJSONName(field.ItemName):
				return fmt.Errorf("%s.itemName: %q is not a property name", line, field.ItemName)
			case field.Ref != nil || len(field.RequestValueBy) != 0 || len(field.CreateAs) != 0 || field.Unwrap != nil || field.ListMapKey != "" || field.JoinedBy != "" || len(field.IntegerNames) != 0:
				return fmt.Errorf("%s.itemName: the line cannot set ref, requestValueBy, createAs, unwrap, listMapKey, joinedBy, or integerNames", line)
			}
		}
		if field.Inline {
			if f.Mode != ModeExisting {
				return fmt.Errorf("%s.inline: a new kind follows the contract", line)
			}
			// required states that the response always has an object that the contract marks
			// optional. It applies only to an object of the resource, whose fields the CR shows flat.
			if field.Required && line.Component != f.Resource {
				return fmt.Errorf("%s.inline: required applies only to an object of the resource", line)
			}
			if field.SendNullAsEmpty || field.Ref != nil || field.ReadOnly || field.Optional || field.Name != "" || field.RequireOne || field.Unwrap != nil || len(field.RequestValueBy) != 0 || field.Collection != "" || field.ListMapKey != "" || field.EmptyObject != "" || field.RequestAs != "" || field.UpdateAs != "" || field.JoinedBy != "" || field.OmitEmptyInRequest || field.ValueFrom != nil {
				return fmt.Errorf("%s.inline: the line cannot set another key", line)
			}
		}
		if field.JoinedBy != "" {
			if f.Mode != ModeExisting {
				return fmt.Errorf("%s.joinedBy: a new kind follows the contract", line)
			}
			if field.Ref != nil || field.ReadOnly || field.SendNullAsEmpty || len(field.RequestValueBy) != 0 || field.Unwrap != nil || field.Collection != "" || field.ListMapKey != "" || field.EmptyObject != "" {
				return fmt.Errorf("%s.joinedBy: the line cannot set ref, readOnly, sendNullAsEmpty, requestValueBy, unwrap, collection, listMapKey, or emptyObject", line)
			}
		}
		if field.ResponseMap {
			switch {
			case f.Mode != ModeExisting:
				return fmt.Errorf("%s.responseMap: a new kind follows the contract", line)
			case line.Component != f.Resource:
				return fmt.Errorf("%s.responseMap: only a top-level field of the resource can be a response map", line)
			case field.Ref != nil || field.ReadOnly || field.JoinedBy != "" || len(field.IntegerNames) != 0 || len(field.RequestValueBy) != 0 || len(field.CreateAs) != 0 || field.Unwrap != nil || field.EmptyObject != "" || field.SecretRef || len(field.InArms) != 0 || field.ItemName != "" || field.Inline || field.SetByHook || field.ValueFrom != nil || field.NumericString:
				return fmt.Errorf("%s.responseMap: the line can set only required, optional, name, description, collection, listMapKey, sendNullAsEmpty, omitEmptyInRequest, requestAs, updateAs, and immutable", line)
			}
		}
		if field.NumericString {
			switch {
			case f.Mode != ModeExisting:
				return fmt.Errorf("%s.numericString: a new kind follows the contract", line)
			case field.Ref != nil || field.ReadOnly || field.JoinedBy != "" || len(field.IntegerNames) != 0 || field.SendNullAsEmpty || len(field.RequestValueBy) != 0 || len(field.CreateAs) != 0 || field.Unwrap != nil || field.Collection != "" || field.ListMapKey != "" || field.EmptyObject != "" || field.SecretRef || len(field.InArms) != 0 || field.ItemName != "" || field.Inline || field.SetByHook || field.ValueFrom != nil:
				return fmt.Errorf("%s.numericString: the line can set only required, optional, name, description, requestAs, updateAs, and immutable", line)
			}
		}
		if len(field.IntegerNames) != 0 {
			if err := checkIntegerNames(field); err != nil {
				return fmt.Errorf("%s.integerNames: %w", line, err)
			}
			if f.Mode != ModeExisting {
				return fmt.Errorf("%s.integerNames: a new kind follows the contract", line)
			}
		}
		if field.SecretRef && (field.Ref != nil || field.ReadOnly || field.JoinedBy != "" || len(field.IntegerNames) != 0 || field.SendNullAsEmpty || len(field.RequestValueBy) != 0 || len(field.CreateAs) != 0 || field.Immutable || field.Optional || field.Inline) {
			return fmt.Errorf("%s.secretRef: the line cannot set ref, readOnly, joinedBy, integerNames, sendNullAsEmpty, requestValueBy, createAs, immutable, optional, or inline", line)
		}
		if len(field.InArms) != 0 {
			switch {
			case f.Mode != ModeExisting:
				return fmt.Errorf("%s.inArms: a new kind follows the contract", line)
			case field.Ref != nil || field.ReadOnly || field.Name != "" || field.JoinedBy != "" || len(field.IntegerNames) != 0 || field.SendNullAsEmpty || len(field.RequestValueBy) != 0 || len(field.CreateAs) != 0 || field.RequestAs != "" || field.UpdateAs != "" || field.Immutable || field.Optional || field.Inline:
				return fmt.Errorf("%s.inArms: the line can set only required, description, and secretRef", line)
			}
			seen := map[string]bool{}
			for _, arm := range field.InArms {
				if !validJSONName(arm) || seen[arm] {
					return fmt.Errorf("%s.inArms: %q is not a new property name", line, arm)
				}
				seen[arm] = true
			}
		}
		if field.ValueFrom != nil {
			if field.SecretRef || len(field.InArms) != 0 {
				return fmt.Errorf("%s.valueFrom: the line cannot set secretRef or inArms", line)
			}
			if f.Mode != ModeExisting {
				return fmt.Errorf("%s.valueFrom: a new kind follows the contract", line)
			}
			if !validJSONName(field.ValueFrom.Secret) {
				return fmt.Errorf("%s.valueFrom.secret: %q is not a CR property name", line, field.ValueFrom.Secret)
			}
			if field.ValueFrom.Secret == field.Name || (field.Name == "" && field.ValueFrom.Secret == line.Field) {
				return fmt.Errorf("%s.valueFrom.secret: the sibling needs a name of its own", line)
			}
			if len(field.CreateAs) != 0 || field.Ref != nil || field.ReadOnly || field.Required || field.SendNullAsEmpty || field.OmitEmptyInRequest || len(field.RequestValueBy) != 0 || field.Unwrap != nil || field.Collection != "" || field.ListMapKey != "" || field.EmptyObject != "" || field.RequestAs != "" || field.JoinedBy != "" || field.UpdateAs != "" || field.UpdateDefault != "" || field.ItemName != "" || field.Immutable || len(field.IntegerNames) != 0 || field.SetByHook {
				return fmt.Errorf("%s.valueFrom: the line cannot set ref, readOnly, required, sendNullAsEmpty, omitEmptyInRequest, createAs, requestAs, updateAs, updateDefault, itemName, requestValueBy, unwrap, joinedBy, immutable, integerNames, setByHook, collection, listMapKey, or emptyObject", line)
			}
		}
		if field.SendNullAsEmpty && f.Mode != ModeExisting {
			return fmt.Errorf("%s.sendNullAsEmpty: a new kind follows the contract", line)
		}
		if field.OmitEmptyInRequest && f.Mode != ModeExisting {
			return fmt.Errorf("%s.omitEmptyInRequest: a new kind follows the contract", line)
		}
		if field.Ref != nil && field.ReadOnly {
			return fmt.Errorf("%s: ref and readOnly cannot be set together", line)
		}
		if field.Collection != "" && field.Collection != "list" {
			return fmt.Errorf("%s.collection: want list", line)
		}
		if field.Collection != "" && f.Mode != ModeExisting {
			return fmt.Errorf("%s.collection: a new kind follows the contract", line)
		}
		if field.ListMapKey != "" && (field.Collection != "list" || !validJSONName(field.ListMapKey)) {
			return fmt.Errorf("%s.listMapKey: name an item field and set collection: list", line)
		}
		if field.EmptyObject != "" && (field.EmptyObject != "map" || f.Mode != ModeExisting) {
			return fmt.Errorf("%s.emptyObject: a released empty object can use map", line)
		}
		if field.Required && field.Optional {
			return fmt.Errorf("%s: required and optional cannot be set together", line)
		}
		if field.ReadOnly && (field.Required || field.Optional || field.Name != "") {
			return fmt.Errorf("%s: readOnly cannot change the CR field", line)
		}
		if f.Mode == ModeNew && field.ReadOnly {
			return fmt.Errorf("%s.readOnly: a new kind follows the contract", line)
		}
		if f.Mode == ModeNew && (field.Required || field.Optional || field.Name != "" || field.RequireOne || field.Unwrap != nil || len(field.RequestValueBy) != 0 || field.Description != "") {
			return fmt.Errorf("%s: a new kind follows the contract", line)
		}
		if field.Description != "" && strings.TrimSpace(field.Description) == "" {
			return fmt.Errorf("%s.description: the description is blank", line)
		}
		if field.Name != "" && !validJSONName(field.Name) {
			return fmt.Errorf("%s.name: %q is not a CR property name", line, field.Name)
		}
		if len(field.RequestValueBy) != 0 {
			if field.Ref != nil || field.ReadOnly || field.Required || field.Optional || field.Name != "" || field.RequireOne || field.Unwrap != nil {
				return fmt.Errorf("%s.requestValueBy: the hidden API field cannot set another field key", line)
			}
			for source, value := range field.RequestValueBy {
				if source == "" || value == "" {
					return fmt.Errorf("%s.requestValueBy: name an arm and a nonempty API value", line)
				}
			}
		}
		if field.Ref != nil && (!token.IsIdentifier(field.Ref.Kind) || !token.IsExported(field.Ref.Kind)) {
			return fmt.Errorf("%s.ref.kind: %q is not a kind", line, field.Ref.Kind)
		}
		if field.Ref != nil {
			if field.Ref.BackendIDType != "" && field.Ref.BackendIDType != "int32" && field.Ref.BackendIDType != "int64" && field.Ref.BackendIDType != "uint32" {
				return fmt.Errorf("%s.ref.backendIdType: use int32, int64, or uint32", line)
			}
			if field.Ref.Form == "resourceRefOnly" {
				// A released CR-only reference takes the default form: backendRef is a new optional
				// arm, and every stored object that sets resourceRef stays valid.
				return fmt.Errorf("%s.ref.form: resourceRefOnly is gone; omit form, so the field takes backendRef or resourceRef", line)
			}
			if field.Ref.Form != "" && field.Ref.Form != "split" && field.Ref.Form != "named" && field.Ref.Form != "namedBackendOnly" {
				return fmt.Errorf("%s.ref.form: use split, named, namedBackendOnly, or omit form", line)
			}
			if (field.Ref.Form == "named" || field.Ref.Form == "namedBackendOnly") && (!token.IsIdentifier(field.Ref.Lookup) || !token.IsExported(field.Ref.Lookup)) {
				return fmt.Errorf("%s.ref.lookup: a named reference needs an exported lookup function", line)
			}
			if field.Ref.StatusField != "" && (field.Ref.Form != "named" || !token.IsIdentifier(field.Ref.StatusField)) {
				return fmt.Errorf("%s: ref.statusField needs form: named and a status field name", line)
			}
			if field.Ref.Form != "named" && field.Ref.Form != "namedBackendOnly" && field.Ref.Lookup != "" {
				return fmt.Errorf("%s.ref.lookup: only a named reference uses this key", line)
			}
			if field.Ref.Form == "split" && (!validJSONName(field.Ref.ResourceField) || field.Ref.ResourceField == field.Name) {
				return fmt.Errorf("%s.ref.resourceField: split needs a distinct CR property name", line)
			}
			if field.Ref.Form != "split" && field.Ref.ResourceField != "" {
				return fmt.Errorf("%s.ref.resourceField: only split uses this key", line)
			}
			if field.Ref.Version != "" && !regexp.MustCompile(`^v[0-9]+(?:(?:alpha|beta)[0-9]+)?$`).MatchString(field.Ref.Version) {
				return fmt.Errorf("%s.ref.version: %q is not a Kubernetes API version", line, field.Ref.Version)
			}
			if field.Ref.IDField != "" && (field.Ref.Form != "namedBackendOnly" || field.Ref.Type == "" || !token.IsIdentifier(field.Ref.IDField)) {
				return fmt.Errorf("%s.ref.idField: use it with a handwritten namedBackendOnly type", line)
			}
			if field.Ref.Form != "" && field.Ref.Form != "namedBackendOnly" && field.Ref.Type != "" {
				return fmt.Errorf("%s.ref.type: the selected form has its own CR type", line)
			}
			switch field.Ref.Type {
			case "":
			case "NCRef":
				if field.Ref.Form != "" {
					return fmt.Errorf("%s.ref.type: NCRef needs the default reference form", line)
				}
				if f.Mode != ModeExisting {
					return fmt.Errorf("%s.ref.type: NCRef keeps released validation and needs mode existing", line)
				}
			default:
				if field.Ref.Form != "namedBackendOnly" || f.Mode != ModeExisting || !token.IsIdentifier(field.Ref.Type) || !token.IsExported(field.Ref.Type) {
					return fmt.Errorf("%s.ref.type: %q is not a supported released reference type", line, field.Ref.Type)
				}
			}
		}
	}
	if f.Mode == ModeNew && len(f.Enums) != 0 {
		return errors.New("enums: a new kind follows the contract")
	}
	for name, enum := range f.Enums {
		if err := enum.check(name); err != nil {
			return err
		}
	}
	if f.Mode == ModeNew && len(f.Unwrap) != 0 {
		return errors.New("unwrap: a new kind follows the contract")
	}
	seenUnwrap := map[string]bool{}
	for _, name := range f.Unwrap {
		if name == "" || seenUnwrap[name] {
			return fmt.Errorf("unwrap: component %q is empty or listed twice", name)
		}
		seenUnwrap[name] = true
	}
	if f.Mode == ModeNew && len(f.Groups) != 0 {
		return errors.New("groups: a new kind follows the contract")
	}
	if err := checkGroups("groups", f.Groups); err != nil {
		return err
	}
	if err := checkExactlyOneOf("exactlyOneOf", f.ExactlyOneOf); err != nil {
		return err
	}
	for name, typ := range f.Types {
		if f.Mode == ModeNew && len(typ.Groups) != 0 {
			return fmt.Errorf("types.%s.groups: a new kind follows the contract", name)
		}
		if err := checkGroups("types."+name+".groups", typ.Groups); err != nil {
			return err
		}
		if err := checkExactlyOneOf("types."+name+".exactlyOneOf", typ.ExactlyOneOf); err != nil {
			return err
		}
	}
	return nil
}

// finalizerPattern is a Kubernetes qualified name with a DNS prefix: <prefix>/<name>.
var finalizerPattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/[A-Za-z0-9]([-A-Za-z0-9_.]*[A-Za-z0-9])?$`)

func (f *File) checkFinalizer() error {
	if f.Finalizer == "" {
		return nil
	}
	if f.Mode != ModeExisting {
		return errors.New("finalizer: a new kind uses the generated finalizer")
	}
	prefix, name, _ := strings.Cut(f.Finalizer, "/")
	if !finalizerPattern.MatchString(f.Finalizer) || len(prefix) > 253 || len(name) > 63 {
		return fmt.Errorf("finalizer: %q is not a qualified name such as example.coralogix.com/finalizer", f.Finalizer)
	}
	return nil
}

// checkSingleton checks an upsert and its singletonID. One POST creates and replaces the singleton,
// so create and update name it. The API cannot remove it, so delete is none. The status id is fixed.
func (f *File) checkSingleton() error {
	if !f.Upserts() {
		if f.SingletonID == nil {
			return nil
		}
		if f.SingletonID.Fixed != "" {
			switch {
			case f.SingletonID.None:
				return errors.New("singletonID: set fixed or none, not both")
			case f.Mode != ModeExisting || f.API.Operations == nil || f.API.Overwrite != nil:
				return errors.New("singletonID.fixed: a singleton with its own Create, Get, Update, and Delete operations needs an existing kind with api.operations; for a singleton that one POST sets, use delete: none")
			}
			return nil
		}
		if !f.SingletonID.None || f.Mode != ModeExisting || f.API.Operations == nil || f.API.Operations.Delete == UpsertDelete || f.API.Overwrite != nil {
			return errors.New("singletonID.none: an existing singleton with separate Create, Get, Update, and Delete operations is required")
		}
		return nil
	}
	o, a := f.API.Operations, f.API
	switch {
	case f.Mode != ModeExisting:
		return errors.New("api.operations.delete: none: a new kind follows the contract")
	case o.Create != o.Update:
		return errors.New("api.operations.delete: none needs create and update to name the same POST, which sets the singleton")
	case strings.HasSuffix(o.Create, UpsertPutSuffix) || strings.HasSuffix(o.Get, UpsertDeleteSuffix):
		return fmt.Errorf("api.operations: an operation id cannot end in %s or %s", UpsertPutSuffix, UpsertDeleteSuffix)
	case a.Overwrite != nil || a.Delete != nil || a.RequestWrapper != "" || a.ClientSetID || a.ServerSetID || a.IDProperty != "" || a.CustomMethods || a.UpdateMaskInBody || a.CreateResponseOnlyIDProperty != "" || len(a.RequestValues) != 0:
		return errors.New("api.operations.delete: none describes a singleton without an id or a wrapper; it cannot go with the other api keys")
	case f.SingletonID == nil || f.SingletonID.Fixed == "" || f.SingletonID.None:
		return errors.New("singletonID.fixed is required: the API has no id, so Create writes this one to status.id")
	case f.Content != nil:
		return errors.New("api.operations.delete: none cannot go with content")
	}
	return nil
}

// checkHooks checks the hooks key. Hooks are for a kind that users already have: a new kind
// follows the contract alone.
func (f *File) checkHooks() error {
	if f.Recorder && (f.Mode != ModeExisting || f.hooksNode == nil) {
		return errors.New("recorder: needs mode existing and a hook that records the event")
	}
	if f.hooksNode == nil {
		return nil
	}
	if f.Mode != ModeExisting {
		return errors.New("hooks: a new kind follows the contract")
	}
	if len(f.Hooks) == 0 {
		return errors.New("hooks: the list is empty; delete the key or name a hook")
	}
	seen := map[string]bool{}
	for _, name := range f.Hooks {
		switch {
		case !slices.Contains(HookNames, name):
			return fmt.Errorf("hooks: %q is not a hook; use one of %s", name, strings.Join(HookNames, ", "))
		case seen[name]:
			return fmt.Errorf("hooks: %q is listed twice", name)
		}
		seen[name] = true
	}
	if seen[HookAfterCreate] && !seen[HookAfterUpdate] {
		// A failed afterCreate keeps status.id, so the next run takes the Update path. Only
		// afterUpdate runs there and repairs what afterCreate missed.
		return fmt.Errorf("hooks: %s needs %s: %s repairs what a failed %s missed", HookAfterCreate, HookAfterUpdate, HookAfterUpdate, HookAfterCreate)
	}
	if seen[HookAdopt] && seen[HookAfterCreate] {
		// An adopted resource has no Create response for afterCreate.
		return fmt.Errorf("hooks: %s skips the API Create, so %s has no response; declare one", HookAdopt, HookAfterCreate)
	}
	if seen[HookDelete] && seen[HookBeforeDelete] {
		return fmt.Errorf("hooks: %s replaces the generated DELETE and %s runs before it; declare one", HookDelete, HookBeforeDelete)
	}
	return nil
}

// decodePattern is <import path>.<Func>: a Go import path, then an exported function name.
var decodePattern = regexp.MustCompile(`^[a-z0-9.\-]+(/[A-Za-z0-9_.\-]+)+\.[A-Z][A-Za-z0-9_]*$`)

// checkContent checks the content key.
func (f *File) checkContent() error {
	if f.Content == nil {
		return nil
	}
	if f.Mode != ModeExisting {
		return errors.New("content: a new kind follows the contract")
	}
	if !decodePattern.MatchString(f.Content.Decode) {
		return fmt.Errorf("content.decode: %q is not <import path>.<Func>", f.Content.Decode)
	}
	for _, name := range ContentFields {
		if _, ok := f.Spec[name]; ok {
			return fmt.Errorf("spec.%s: the content key has this field", name)
		}
	}
	return nil
}

// ContentFields are the spec fields of the content key.
var ContentFields = []string{"json", "gzipJson", "configMapRef"}

// checkSpec checks the spec key.
func (f *File) checkSpec() error {
	if len(f.Spec) == 0 {
		return nil
	}
	if f.Mode != ModeExisting {
		return errors.New("spec: a new kind follows the contract")
	}
	if len(f.Hooks) == 0 {
		return errors.New("spec: a handwritten spec field needs a hook that reads it")
	}
	for _, name := range slices.Sorted(maps.Keys(f.Spec)) {
		field := f.Spec[name]
		if !validJSONName(name) {
			return fmt.Errorf("spec.%s: %q is not a spec property name", name, name)
		}
		// A list of strings or of a handwritten type keeps a released field that is a plain slice.
		element, list := strings.CutPrefix(field.Type, "[]")
		if !token.IsIdentifier(element) || (!token.IsExported(element) && (!list || element != "string")) {
			return fmt.Errorf("spec.%s.type: %q is not an exported Go type name, or a list of one or of string", name, field.Type)
		}
		if list && !field.Value {
			return fmt.Errorf("spec.%s.type: a list type needs value: true, because a pointer to a list marshals as the list", name)
		}
	}
	return nil
}

// checkStatus checks the status key.
func (f *File) checkStatus() error {
	if len(f.Status) == 0 {
		return nil
	}
	if f.Mode != ModeExisting {
		return errors.New("status: a new kind follows the contract")
	}
	goNames := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(f.Status)) {
		field := f.Status[name]
		switch {
		case !validJSONName(name):
			return fmt.Errorf("status.%s: %q is not a status property name", name, name)
		case slices.Contains(reservedStatusFields, name):
			return fmt.Errorf("status.%s: every kind has this field", name)
		case !slices.Contains(StatusTypes, field.Type):
			return fmt.Errorf("status.%s.type: %q is not one of %s", name, field.Type, strings.Join(StatusTypes, ", "))
		}
		goName := model.GoName(name)
		if slices.Contains([]string{"ID", "Conditions", "PrintableStatus"}, goName) {
			return fmt.Errorf("status.%s: the Go field %s is a field that every kind has", name, goName)
		}
		if other, ok := goNames[goName]; ok {
			return fmt.Errorf("status.%s: the Go field %s is the one of status.%s too", name, goName, other)
		}
		goNames[goName] = name
	}
	return nil
}

func checkGroups(path string, groups map[string]Group) error {
	used := map[string]bool{}
	for name, group := range groups {
		if !validJSONName(name) || len(group.Fields) == 0 {
			return fmt.Errorf("%s.%s: name a CR object and at least one API field", path, name)
		}
		for _, field := range group.Fields {
			if field == "" || used[field] {
				return fmt.Errorf("%s.%s: field %q is empty or belongs to more than one group", path, name, field)
			}
			used[field] = true
		}
	}
	return nil
}

func checkExactlyOneOf(path string, sets [][]string) error {
	for i, set := range sets {
		if len(set) < 2 {
			return fmt.Errorf("%s[%d]: name at least two fields", path, i)
		}
		seen := map[string]bool{}
		for _, name := range set {
			if !validJSONName(name) || seen[name] {
				return fmt.Errorf("%s[%d]: %q is not a field name, or it is listed twice", path, i, name)
			}
			seen[name] = true
		}
	}
	return nil
}

func validJSONName(name string) bool {
	if name == "" || !asciiLetter(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		if !asciiLetter(c) && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}

func asciiLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func (e Enum) check(name string) error {
	if name == "" {
		return errors.New("enums: name an enum")
	}
	if len(e.Values) != 0 {
		return fmt.Errorf("enums.%s.values: the key is removed; every contract value is accepted except the zero value and the rejected values. Delete the key and list each unwanted value under rejected", name)
	}
	if !validEnumValue(e.Zero) && e.Zero != "" {
		return fmt.Errorf("enums.%s.zero: %q is not one CR enum value", name, e.Zero)
	}
	if e.RejectZero && e.Zero == "" {
		return fmt.Errorf("enums.%s.rejectZero: zero must name the omitted API value", name)
	}
	seen := map[string]bool{}
	for _, rejected := range e.Rejected {
		if rejected.Value == "" || seen[rejected.Value] {
			return fmt.Errorf("enums.%s.rejected: value %q is empty or listed twice", name, rejected.Value)
		}
		if strings.TrimSpace(rejected.Reason) == "" {
			return fmt.Errorf("enums.%s.rejected: value %q needs a reason", name, rejected.Value)
		}
		seen[rejected.Value] = true
	}
	listed := map[string]bool{}
	for _, value := range e.Order {
		if value == "" || listed[value] || e.IsRejected(value) {
			return fmt.Errorf("enums.%s.order: value %q is empty, listed twice, or rejected", name, value)
		}
		listed[value] = true
	}
	for value, cr := range e.Names {
		if e.IsRejected(value) || !validEnumValue(cr) {
			return fmt.Errorf("enums.%s.names.%s: name an accepted API value and a nonempty CR value", name, value)
		}
	}
	released := map[string]bool{}
	for _, r := range e.Released {
		if !validEnumValue(r.Value) || released[r.Value] {
			return fmt.Errorf("enums.%s.released: value %q is empty, not one CR enum value, or listed twice", name, r.Value)
		}
		if strings.TrimSpace(r.Reason) == "" {
			return fmt.Errorf("enums.%s.released: value %q needs a reason", name, r.Value)
		}
		released[r.Value] = true
	}
	for alias, target := range e.Aliases {
		if !validEnumValue(alias) || !validEnumValue(target) {
			return fmt.Errorf("enums.%s.aliases: %q and %q must be single CR enum values", name, alias, target)
		}
	}
	return nil
}

func validEnumValue(value string) bool { return value != "" && !strings.ContainsAny(value, ",;\r\n") }

// checkAPI accepts only the API keys that the operator renderer supports. A key may state its
// default (false), as validators.inferred: true does, but a new kind follows the contract, so it
// sets no key to another value. A written section must set a key.
func (f *File) checkAPI() error {
	if f.apiNode == nil {
		return nil
	}
	if f.apiNode.Kind != yaml.MappingNode || len(f.apiNode.Content) == 0 {
		return errors.New("api: the section sets no key; delete it")
	}
	for i := 0; i < len(f.apiNode.Content); i += 2 {
		key, value := f.apiNode.Content[i].Value, f.apiNode.Content[i+1]
		switch key {
		case "updateIDInBody", "updateIDOutsideWrapper":
			return fmt.Errorf("api.%s: the contract decides where Update takes the id; delete api.%s", key, key)
		case "operations", "methods", "customMethods", "serverSetID", "idProperty", "clientSetID", "delete", "updateMaskInBody", "requestWrapper", "requestValues", "overwrite", "createResponseOnlyIDProperty", "updateMask", "getByIDs", "getFromList", "getAtOwnPath", "deleteAtGetPath", "idInQuery", "batchWrite", "createValues", "adoptStatuses", "updateResultItems", "releasedLimits":
		default:
			return fmt.Errorf("api.%s: opgen does not support this api key", key)
		}
		// A new overwrite resource states which operations are its list read and its write, and that
		// the write replaces the list: the contract cannot say it.
		overwriteKey := (key == "operations" || key == "overwrite") && f.API.Overwrite != nil
		if f.Mode == ModeNew && !zeroValue(value) && !overwriteKey {
			return fmt.Errorf("api.%s: a new kind follows the contract, so mode new sets no api key", key)
		}
	}
	return f.API.Check()
}

// CheckUpdateID checks the keys that depend on where Update takes the id. The contract decides it,
// so the generator calls this after it reads the contract. inBody is true when Update has no id in
// its path. The reshape of api.idInQuery moves an Update that takes the id in the query to the item
// path, so UpdateIDInQuery tells that case from a real id in the path.
func (f *File) CheckUpdateID(inBody bool) error {
	a := f.API
	switch {
	case !inBody && a.IDInQuery != "" && !f.UpdateIDInQuery:
		return errors.New("api.idInQuery is for a resource whose Update takes the id in the body or in the query parameter that it names, but the contract has the id in the path of Update")
	case inBody && a.GetAtOwnPath:
		return errors.New("api.getAtOwnPath is for a resource with the id in the path of Update, but the contract has no id in that path")
	case inBody && a.DeleteAtGetPath:
		return errors.New("api.deleteAtGetPath is for a singleton whose calls take no id, but the contract has Update with no id in its path and a body that holds it")
	case inBody && (a.Overwrite != nil || f.Upserts() || f.SingletonID != nil && f.SingletonID.Fixed != ""):
		return errors.New("the kind describes a resource without an id, but the contract has the id of Update in the body")
	}
	return nil
}

// section returns the value of a top-level key of the document, nil when the file has no such key.
func section(doc *yaml.Node, key string) *yaml.Node {
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	root := doc.Content[0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == key {
			return root.Content[i+1]
		}
	}
	return nil
}

// checkValidators requires validators.inferred in mode existing, where it states the released
// validation. A new kind keeps the contract limits by default, so there the section is optional:
// inferred: false drops the limits of an API whose server does not apply them, and inferred: true
// states the default. A written section must set the key.
func (f *File) checkValidators() error {
	if f.Validators != nil {
		if f.Mode == ModeNew && len(f.Validators.Fields) != 0 {
			return errors.New("validators.fields: a new kind follows the contract")
		}
		for path, change := range f.Validators.Fields {
			if path != "spec" && !strings.HasPrefix(path, "spec.") {
				return fmt.Errorf("validators.fields.%s: use a spec path", path)
			}
			if change.Inferred == nil && len(change.Remove) == 0 && len(change.Add) == 0 {
				return fmt.Errorf("validators.fields.%s: set inferred, remove, or add", path)
			}
			for _, marker := range append(slices.Clone(change.Remove), change.Add...) {
				if !strings.HasPrefix(marker, "+kubebuilder:validation:") && !strings.HasPrefix(marker, "+kubebuilder:default=") {
					return fmt.Errorf("validators.fields.%s: %q is not a validation or default marker", path, marker)
				}
			}
		}
	}
	if f.Mode == ModeExisting {
		if f.Validators == nil || f.Validators.Inferred == nil {
			return errors.New("validators.inferred is required: use true and set validators.fields.<path>.inferred: false for released fields without contract limits")
		}
		return nil
	}
	if f.validatorsNode != nil && (f.Validators == nil || f.Validators.Inferred == nil) {
		return errors.New("validators: the section sets no key; delete it")
	}
	return nil
}

// zeroValue reports whether a node is false, 0, "", null, or empty: the value a missing key has.
func zeroValue(n *yaml.Node) bool {
	if n.Kind == yaml.MappingNode || n.Kind == yaml.SequenceNode {
		return len(n.Content) == 0
	}
	var v any
	if err := n.Decode(&v); err != nil {
		return false
	}
	return v == nil || reflect.ValueOf(v).IsZero()
}

// RequestAsFlattened reports whether the requestAs of a field of the resource names a path below an
// object whose requests the generator flattened. The shared model does not see such a path.
func (f *File) RequestAsFlattened(component, field string) bool {
	if f == nil || component != f.Resource || len(f.FlattenedRequests) == 0 {
		return false
	}
	first, _, _ := strings.Cut(f.Types[component].Fields[field].RequestAs, ".")
	return f.FlattenedRequests[first]
}

// FlattenedRequestPath returns the path at which the Create and Update bodies hold a field of the
// resource, when the generator flattened the requests of the object that the response nests. It is
// the requestAs line of the field, or the object and the API name of the field: the requests nest the
// fields of the object as the response does. It is nil for any other field.
func (f *File) FlattenedRequestPath(component, field string) []string {
	if f == nil || component != f.Resource || len(f.FlattenedRequests) == 0 {
		return nil
	}
	if f.RequestAsFlattened(component, field) {
		return strings.Split(f.Types[component].Fields[field].RequestAs, ".")
	}
	if f.Types[component].Fields[field].RequestAs != "" {
		return nil
	}
	if parent, ok := f.Inlined[field]; ok && f.FlattenedRequests[parent.Field] {
		return []string{parent.Field, field}
	}
	return nil
}

// Policy returns the contract rules of the kind: the rules of a released resource with the API keys
// of the file in mode existing, and the rules of a new resource in mode new. A new overwrite resource
// adds the operations and the write names that its file states.
func (f *File) Policy() model.Policy {
	if f == nil || f.Mode == ModeNew && f.API.Overwrite == nil {
		return model.Policy{}
	}
	exceptions := iacoverrides.Exceptions{API: f.API.API, Unwrap: f.Unwrap, Fields: map[string]map[string]iacoverrides.Field{}}
	for _, component := range slices.Sorted(maps.Keys(f.Types)) {
		if wrapper := f.Types[component].RequestWrapper; wrapper != "" {
			if exceptions.RequestWrappers == nil {
				exceptions.RequestWrappers = map[string]string{}
			}
			exceptions.RequestWrappers[component] = wrapper
		}
	}
	for _, line := range f.Lines() {
		field := f.Types[line.Component].Fields[line.Field]
		if f.RequestAsFlattened(line.Component, line.Field) {
			field.RequestAs = ""
		}
		if !field.Skip && !field.ReadOnly && !field.Optional && !field.ReleasedLimits && field.Unwrap == nil && len(field.CreateAs) == 0 && field.RequestAs == "" && field.UpdateAs == "" && field.UpdateDefault == "" && field.ItemName == "" && !field.Negate {
			continue
		}
		if exceptions.Fields[line.Component] == nil {
			exceptions.Fields[line.Component] = map[string]iacoverrides.Field{}
		}
		exceptions.Fields[line.Component][line.Field] = iacoverrides.Field{Skip: field.Skip, ReadOnly: field.ReadOnly, Optional: field.Optional, ReleasedLimits: field.ReleasedLimits, Unwrap: field.Unwrap, CreateAs: field.CreateAs, RequestAs: field.RequestAs, UpdateAs: field.UpdateAs, UpdateDefault: field.UpdateDefault, ItemName: field.ItemName, Negate: field.Negate}
	}
	p := exceptions.Policy()
	if f.HasServerOwned() {
		// The API cannot remove an item, so Delete makes no call and a field of the write can be
		// any type.
		p.DeleteMakesNoCall = true
	}
	if f.Upserts() {
		p.Operations = f.UpsertOperations()
	}
	if f.API.DeleteAtGetPath {
		o := f.API.Operations
		p.Operations = model.OperationIDs{Create: o.Create, Get: o.Get, Update: o.Update, Delete: o.Delete + DeleteAtGetPathSuffix}
	}
	for _, line := range f.Lines() {
		if field := f.Field(line.Component, line.Field); field.Optional || field.Required {
			p.Released = append(p.Released, line.Component+"."+line.Field)
		}
		if len(f.Field(line.Component, line.Field).RequestValueBy) != 0 {
			p.FixedRequest = append(p.FixedRequest, line.Component+"."+line.Field)
		}
		// An omitted optional string or list is sent as empty: the line states what the server
		// stores for an omitted value, so the contract need not declare the default.
		if line.Component == f.Resource && f.Field(line.Component, line.Field).SendNullAsEmpty {
			p.Defaults = append(p.Defaults, line.Component+"."+line.Field)
		}
	}
	for name := range f.Enums {
		p.EnumAnyPrefix = append(p.EnumAnyPrefix, name)
	}
	if f.Mode == ModeNew {
		// A new overwrite resource states only where its operations are. The contract checks of a
		// new resource still apply.
		p.Existing = false
	}
	return p
}

// Inferred reports whether the markers have the contract limits: true unless the file says
// validators.inferred: false.
func (f *File) Inferred() bool {
	return f == nil || f.Validators == nil || f.Validators.Inferred == nil || *f.Validators.Inferred
}

// InferredAt reports whether a CR spec path keeps contract validation and defaults.
func (f *File) InferredAt(path string) bool {
	if f != nil && f.Validators != nil {
		if change, ok := f.Validators.Fields[path]; ok && change.Inferred != nil {
			return *change.Inferred
		}
	}
	return f.Inferred()
}

// ValidationAt returns the released validation line at a CR spec path.
func (f *File) ValidationAt(path string) (Validation, bool) {
	if f == nil || f.Validators == nil {
		return Validation{}, false
	}
	change, ok := f.Validators.Fields[path]
	return change, ok
}

// Lines returns every field line in a stable order.
func (f *File) Lines() []Line {
	if f == nil {
		return nil
	}
	var out []Line
	for component, t := range f.Types {
		for field := range t.Fields {
			out = append(out, Line{Component: component, Field: field})
		}
	}
	slices.SortFunc(out, func(a, b Line) int {
		return strings.Compare(a.Component+"."+a.Field, b.Component+"."+b.Field)
	})
	return out
}

// Ref returns the ref key of component.field, or nil.
func (f *File) Ref(component, field string) *Ref {
	if f == nil {
		return nil
	}
	return f.Types[component].Fields[field].Ref
}

// Field returns the line for one API property.
func (f *File) Field(component, field string) Field {
	if f == nil {
		return Field{}
	}
	return f.Types[component].Fields[field]
}

// ExactlyOneOfFor returns the exactly-one sets of a resource or nested component.
func (f *File) ExactlyOneOfFor(component string) [][]string {
	if f == nil {
		return nil
	}
	if component == f.Resource {
		return f.ExactlyOneOf
	}
	return f.Types[component].ExactlyOneOf
}

// GroupsFor returns the groups of a resource or nested component.
func (f *File) GroupsFor(component string) map[string]Group {
	if f == nil {
		return nil
	}
	if component == f.Resource {
		return f.Groups
	}
	return f.Types[component].Groups
}

// Enum returns the line for an API enum component.
func (f *File) Enum(component string) (Enum, bool) {
	if f == nil {
		return Enum{}, false
	}
	e, ok := f.Enums[component]
	return e, ok
}

// checkIgnored checks the ignored fields of each component.
func (f *File) checkIgnored() error {
	for _, component := range slices.Sorted(maps.Keys(f.Types)) {
		typ := f.Types[component]
		for _, name := range slices.Sorted(maps.Keys(typ.Ignored)) {
			field := typ.Ignored[name]
			location := "types." + component + ".ignored." + name
			if f.Mode != ModeExisting {
				return fmt.Errorf("%s: a new kind follows the contract", location)
			}
			if !validJSONName(name) {
				return fmt.Errorf("%s: %q is not a CR property name", location, name)
			}
			if !slices.Contains(IgnoredTypes, field.Type) {
				return fmt.Errorf("%s.type: use %s", location, strings.Join(IgnoredTypes, ", "))
			}
			if strings.TrimSpace(field.Doc) == "" {
				return fmt.Errorf("%s.doc: say why the field has no effect", location)
			}
			if _, ok := typ.Fields[name]; ok {
				return fmt.Errorf("%s: a field line names the same field", location)
			}
			if field.Default != "" && (field.Type != "bool" || (field.Default != "true" && field.Default != "false")) {
				return fmt.Errorf("%s.default: only a bool can have a default, true or false", location)
			}
		}
	}
	return nil
}

// UpdateMaskOmit is the updateMask value that sends no update mask.
const UpdateMaskOmit = "omit"

// OmitsUpdateMask reports whether Update sends no update mask.
func (f *File) OmitsUpdateMask() bool {
	return f != nil && f.UpdateMask == UpdateMaskOmit
}

// checkUpdateMask checks the updateMask key. It accepts a PATCH body mask or a POST Update with
// no mask. A PATCH query mask is a required parameter of the SDK call.
func (f *File) checkUpdateMask() error {
	switch {
	case f.UpdateMask == "":
		if f.API.Methods != nil && f.API.Methods.Update == "POST" {
			return errors.New("updateMask: api.methods.update: POST needs updateMask: omit")
		}
		return nil
	case f.UpdateMask != UpdateMaskOmit:
		return fmt.Errorf("updateMask: want %q", UpdateMaskOmit)
	case f.Mode != ModeExisting:
		return errors.New("updateMask: a new kind follows the contract")
	case !f.API.UpdateMaskInBody && (f.API.Methods == nil || f.API.Methods.Update != "POST"):
		return errors.New("updateMask: omit needs api.updateMaskInBody: true or api.methods.update: POST")
	case f.API.UpdateMask != nil:
		return errors.New("updateMask: omit sends no mask, so api.updateMask has no paths to change")
	}
	return nil
}

// checkEmptyArms checks the kind-level emptyArms key.
func (f *File) checkEmptyArms() error {
	switch {
	case f.EmptyArms == "":
		return nil
	case f.EmptyArms != "map":
		return fmt.Errorf("emptyArms: %q is not supported, want map", f.EmptyArms)
	case f.Mode != ModeExisting:
		return errors.New("emptyArms: a new kind shows every arm with no fields as a map already")
	}
	return nil
}

// checkKeepItemIDs checks the keepItemIDs key. The generator checks the paths against the contract.
func (f *File) checkKeepItemIDs() error {
	k := f.KeepItemIDs
	if k == nil {
		return nil
	}
	validPath := func(path string) bool {
		return path != "" && !slices.ContainsFunc(strings.Split(path, "."), func(name string) bool { return !validJSONName(name) })
	}
	if k.StoredAt != "" && !validPath(k.StoredAt) {
		return fmt.Errorf("keepItemIDs.storedAt: %q is not a property path", k.StoredAt)
	}
	if len(k.Lists) == 0 {
		return errors.New("keepItemIDs.lists: name a list or delete the key")
	}
	seen := map[string]bool{}
	for i, list := range k.Lists {
		location := fmt.Sprintf("keepItemIDs.lists[%d]", i)
		switch {
		case !validPath(list.List):
			return fmt.Errorf("%s.list: %q is not a property path, such as caseLifecycle.codes", location, list.List)
		case seen[list.List]:
			return fmt.Errorf("%s.list: %s is listed twice", location, list.List)
		case !validJSONName(list.ID):
			return fmt.Errorf("%s.id: %q is not a property name", location, list.ID)
		case len(list.MatchBy) == 0:
			return fmt.Errorf("%s.matchBy: name the fields that identify an item, such as label", location)
		}
		for _, path := range list.MatchBy {
			if !validPath(path) {
				return fmt.Errorf("%s.matchBy: %q is not a property path", location, path)
			}
		}
		seen[list.List] = true
	}
	return nil
}

// checkRequiredMayBeEmpty checks the requiredMayBeEmpty entries.
func (f *File) checkRequiredMayBeEmpty() error {
	seen := map[string]bool{}
	for i, entry := range f.RequiredMayBeEmpty {
		location := fmt.Sprintf("requiredMayBeEmpty[%d]", i)
		switch {
		case f.Mode != ModeExisting:
			return fmt.Errorf("%s: a new kind follows the contract", location)
		case len(strings.Split(entry.Path, ".")) < 2 || slices.ContainsFunc(strings.Split(entry.Path, "."), func(name string) bool { return !validJSONName(name) }):
			return fmt.Errorf("%s.path: %q is not the property of an object and the property of a field, such as parseParameters.destinationField", location, entry.Path)
		case strings.TrimSpace(entry.Reason) == "":
			return fmt.Errorf("%s.reason: say why the CR accepts the empty value", location)
		case seen[entry.Path]:
			return fmt.Errorf("%s.path: %q is listed twice", location, entry.Path)
		}
		seen[entry.Path] = true
	}
	return nil
}

// checkUnsupportedArms checks the unsupportedArms of each component. The generator checks that
// each one is a oneOf arm of its component.
func (f *File) checkUnsupportedArms() error {
	for _, component := range slices.Sorted(maps.Keys(f.Types)) {
		typ := f.Types[component]
		seen := map[string]bool{}
		for i, arm := range typ.UnsupportedArms {
			location := fmt.Sprintf("types.%s.unsupportedArms[%d]", component, i)
			switch {
			case f.Mode != ModeExisting:
				return fmt.Errorf("%s: a new kind follows the contract", location)
			case !validJSONName(arm.Arm):
				return fmt.Errorf("%s.arm: %q is not a property name", location, arm.Arm)
			case seen[arm.Arm]:
				return fmt.Errorf("%s.arm: %s is listed twice", location, arm.Arm)
			case strings.TrimSpace(arm.Reason) == "":
				return fmt.Errorf("%s.reason: say why the CR does not offer the arm", location)
			}
			seen[arm.Arm] = true
			if _, ok := typ.Fields[arm.Arm]; ok {
				return fmt.Errorf("%s: a field line names the arm %s, which the CR does not have", location, arm.Arm)
			}
			for name, group := range typ.Groups {
				if slices.Contains(group.Fields, arm.Arm) {
					return fmt.Errorf("%s: group %s names the arm %s, which the CR does not have", location, name, arm.Arm)
				}
			}
			if component == f.Resource {
				for name, group := range f.Groups {
					if slices.Contains(group.Fields, arm.Arm) {
						return fmt.Errorf("%s: group %s names the arm %s, which the CR does not have", location, name, arm.Arm)
					}
				}
			}
		}
	}
	return nil
}

// UnsupportedArms returns the unsupported arms of each component, by component.
func (f *File) UnsupportedArms() map[string][]string {
	if f == nil {
		return nil
	}
	out := map[string][]string{}
	for component, typ := range f.Types {
		for _, arm := range typ.UnsupportedArms {
			out[component] = append(out[component], arm.Arm)
		}
	}
	return out
}

// checkIntegerNames checks the names of an integer field: each name is a plain word that an Enum
// marker holds as it is, and no two names or values are the same.
func checkIntegerNames(field Field) error {
	if field.Ref != nil || field.ReadOnly || field.JoinedBy != "" || field.SendNullAsEmpty || len(field.RequestValueBy) != 0 || field.Unwrap != nil || field.Inline || len(field.CreateAs) != 0 {
		return errors.New("the line cannot set ref, readOnly, joinedBy, sendNullAsEmpty, requestValueBy, unwrap, inline, or createAs")
	}
	names, values := map[string]bool{}, map[int64]bool{}
	for _, n := range field.IntegerNames {
		if !plainName.MatchString(n.Name) || n.Name == "true" || n.Name == "false" {
			return fmt.Errorf("%q is not a plain name: use letters, digits, and _, starting with a letter", n.Name)
		}
		if names[n.Name] {
			return fmt.Errorf("the name %q is listed twice", n.Name)
		}
		if values[n.Value] {
			return fmt.Errorf("the value %d is listed twice", n.Value)
		}
		names[n.Name], values[n.Value] = true, true
	}
	return nil
}

var plainName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// checkManifest checks the manifest settings: a reason for the skip, or computed entries, never both.
func (f *File) checkManifest() error {
	m := f.Manifest
	if m == nil {
		return nil
	}
	if len(m.Computed) == 0 {
		if strings.TrimSpace(m.Skip) == "" {
			return errors.New("manifest.skip: state the reason that the manifest is held back")
		}
		return nil
	}
	if m.Skip != "" {
		return errors.New("manifest.computed: a manifest that is held back has no fields to change")
	}
	if f.Mode != ModeExisting {
		return errors.New("manifest.computed: a new kind states a server-owned field in the contract (read-only)")
	}
	seen := map[string]bool{}
	for _, c := range m.Computed {
		if strings.TrimSpace(c.Path) == "" || strings.TrimSpace(c.Reason) == "" {
			return errors.New("manifest.computed: name the path of the field and say what the server puts in it")
		}
		if seen[c.Path] {
			return fmt.Errorf("manifest.computed: %s is listed twice", c.Path)
		}
		seen[c.Path] = true
	}
	return nil
}
