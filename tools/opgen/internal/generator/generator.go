// Package generator validates and generates operator kinds from the API contract.
package generator

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"golang.org/x/tools/go/packages"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"
	"github.com/coralogix/coralogix-management-sdk/iac/source"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// EligibilityError reports every reason that a kind cannot be generated.
type EligibilityError struct {
	Report issue.Report
}

func (e *EligibilityError) Error() string {
	return e.Report.Text("Kind is not eligible for operator generation")
}

// CheckOptions selects one resource in a local candidate OpenAPI document.
type CheckOptions struct {
	Kind        string // the custom resource kind; "" uses the resource name
	Resource    string
	OpenAPIPath string
	// E2EPath is the e2e.yaml file of the kind, "" for none.
	E2EPath string
	// OverridesPath is the behavior-overrides.yaml file of the kind, "" for none.
	OverridesPath string
}

type docType = *v3.Document

// validated is one kind that passed every check before the SDK check.
type validated struct {
	entry                  kindEntry
	resource               *model.Resource
	refs                   []sdkcheck.Ref
	e2e                    *e2eFile
	file                   *overrides.File // nil for a kind without a behavior-overrides file
	updateIDOutsideWrapper bool
	wrapperFields          []wrapperField
	plain                  map[string][]any // plain examples of the contract, by component.property

	// feature is the feature that the 412 response of Create says is off, "" for none: the
	// description "Product Analytics is not enabled for this team" gives "Product Analytics".
	feature string
	// switchText is the description of the enabled field of a singleton that has one: the switch
	// that turns a feature on.
	switchText string
	// requires is the kind whose switch turns the feature of this kind on. switchRequired is set on
	// that kind. Both come from linkPrerequisites.
	requires       *validated
	switchRequired bool
}

// Generate resolves the SDK that the operator pins and publishes every kind of the kinds file.
func Generate(start string) error {
	input, err := source.Resolve(start)
	if err != nil {
		return err
	}
	return generateFromInput(input, input.ModuleRoot, input.ModuleRoot)
}

// Check validates one resource of a candidate OpenAPI document. It renders the files, so it finds
// every problem that generate finds, but it writes nothing and it does not check the SDK.
func Check(options CheckOptions) error {
	if options.Resource == "" || options.OpenAPIPath == "" {
		return errors.New("the resource and the candidate OpenAPI file are required")
	}
	data, err := os.ReadFile(options.OpenAPIPath)
	if err != nil {
		return fmt.Errorf("read candidate OpenAPI %s: %w", options.OpenAPIPath, err)
	}
	return checkIn(&documents{raw: data}, options)
}

// CheckEach checks each resource on its own, as Check does, and reads the OpenAPI file once. It
// calls report with the resource and the error of its check (nil when it passes).
func CheckEach(openAPIPath string, resources []string, report func(resource string, err error)) error {
	data, err := os.ReadFile(openAPIPath)
	if err != nil {
		return fmt.Errorf("read candidate OpenAPI %s: %w", openAPIPath, err)
	}
	docs := &documents{raw: data}
	for _, resource := range resources {
		report(resource, checkIn(docs, CheckOptions{Resource: resource, OpenAPIPath: openAPIPath}))
	}
	return nil
}

// checkIn checks one resource of the documents, which keep the parsed contract between calls.
func checkIn(docs *documents, options CheckOptions) error {
	var err error
	entry := kindEntry{Kind: options.Kind, Resource: options.Resource}
	if entry.Kind == "" {
		entry.Kind = options.Resource
	}
	e2e := &e2eFile{}
	if options.E2EPath != "" {
		if e2e, err = readE2E(options.E2EPath); err != nil {
			return asEligibility(entry, err)
		}
	}
	file, err := readOverrides(options.OverridesPath)
	if err != nil {
		return asEligibility(entry, err)
	}
	doc, err := docs.forKind(entry, file)
	if err != nil {
		if shape, ok := isShapeError(err); ok {
			return asEligibility(entry, shape)
		}
		return &EligibilityError{Report: issue.Report{{Code: "OPENAPI_INVALID", Location: "openapi", Message: err.Error(), Remediation: "Correct the OpenAPI document."}}}
	}
	v, err := validate(doc, entry, source.SDKModule, "candidate.invalid/coralogix-operator", e2e, file)
	if err != nil {
		return err
	}
	if _, err := renderAll([]*validated{v}, source.SDKModule, "candidate.invalid/coralogix-operator"); err != nil {
		return err
	}
	return nil
}

// generateFromInput generates every listed kind into the operator at root. loadDir is the module
// that loads the SDK packages. It is the test seam for a synthetic contract and SDK.
func generateFromInput(input source.Input, root, loadDir string) error {
	kinds, err := readKinds(root)
	if err != nil {
		return err
	}
	var all []*validated
	var collections []*collectionKind
	var report issue.Report
	if len(kinds) != 0 {
		docs := &documents{raw: input.OpenAPI}
		for _, entry := range kinds {
			if entry.Collection {
				c, err := validateCollection(root, entry, input.SDKModule, input.Module, loadDir)
				if err != nil {
					report = append(report, eligibility(entry, err).Report...)
					continue
				}
				collections = append(collections, c)
				continue
			}
			e2e, err := readE2E(filepath.Join(root, entry.dir(), e2eFileName))
			if err != nil {
				report = append(report, eligibility(entry, err).Report...)
				continue
			}
			file, err := readOverrides(filepath.Join(root, entry.dir(), overrides.FileName))
			if err == nil {
				err = refKindIssues(root, kinds, file)
			}
			if err != nil {
				report = append(report, eligibility(entry, err).Report...)
				continue
			}
			doc, err := docs.forKind(entry, file)
			if err != nil {
				if _, ok := isShapeError(err); ok {
					report = append(report, eligibility(entry, err).Report...)
					continue
				}
				return fmt.Errorf("read the OpenAPI of the SDK: %w", err)
			}
			v, err := validate(doc, entry, input.SDKModule, input.Module, e2e, file)
			if err != nil {
				report = append(report, eligibility(entry, err).Report...)
				continue
			}
			all = append(all, v)
		}
	}
	if len(report) != 0 {
		return &EligibilityError{Report: report.Normalize()}
	}
	if err := checkSDK(all, input, loadDir); err != nil {
		return err
	}
	out, err := renderEverything(all, collections, input.SDKModule, input.Module)
	if err != nil {
		return err
	}
	if report := nameCollisions(root, out.files); len(report) != 0 {
		return &EligibilityError{Report: report.Normalize()}
	}
	if report := duplicateEntries(root, out); len(report) != 0 {
		return &EligibilityError{Report: report.Normalize()}
	}
	if err := publish(root, out); err != nil {
		return err
	}
	for _, note := range out.notes {
		_, _ = fmt.Fprintf(notesWriter, "opgen: %s\n", note)
	}
	return nil
}

// notesWriter receives the notes of a run: the kinds that have no manifest. A test replaces it.
var notesWriter io.Writer = os.Stderr

// validate runs the contract checks of iac and the operator checks on one kind.
func validate(doc docType, entry kindEntry, sdkModule, module string, e2e *e2eFile, file *overrides.File) (*validated, error) {
	file, err := deriveArmValues(doc, entry, file)
	if err != nil {
		return nil, asEligibility(entry, err)
	}
	file = deriveEmptyArms(doc, entry, file)
	file, err = withUpdateIDFromContract(doc, entry, file)
	if err != nil {
		return nil, asEligibility(entry, err)
	}
	if err := overrideIssues(doc, entry, file); err != nil {
		return nil, asEligibility(entry, err)
	}
	policy := withUpdateIDPlacement(doc, entry, withFoldKept(doc, entry, file, withHookEnums(doc, entry, file, file.Policy())))
	if err := getOnlySkipIssues(doc, entry, file, policy); err != nil {
		return nil, asEligibility(entry, err)
	}
	if report := emptyAcceptedIssues(hookFieldIssues(overwriteIssues(maskIssues(model.ValidateWithPolicy(doc, entry.Resource, model.OperationIDs{}, policy), file), file), entry, file), file); len(report) != 0 {
		return nil, &EligibilityError{Report: located(entry, report)}
	}
	r, err := model.BuildWithPolicy(doc, entry.Resource, model.OperationIDs{}, policy)
	if err != nil {
		return nil, fmt.Errorf("%s: build the validated resource: %w", entry.Kind, err)
	}
	if err := redundantOperationPin(doc, entry, file, policy, r); err != nil {
		return nil, asEligibility(entry, err)
	}
	if err := applyImmutable(r, file); err != nil {
		return nil, asEligibility(entry, err)
	}
	if err := undeclaredServerOwned(r, file); err != nil {
		return nil, asEligibility(entry, err)
	}
	if err := nestedSkipIssues(doc, entry, file, policy); err != nil {
		return nil, asEligibility(entry, err)
	}
	if err := checkRequestValues(doc, r, file); err != nil {
		return nil, asEligibility(entry, err)
	}
	fields, err := wrapperFields(doc, r, file)
	if err != nil {
		return nil, asEligibility(entry, err)
	}
	tag, err := sdkcheck.ResourceTag(doc, r)
	if err != nil {
		return nil, asEligibility(entry, &shapeError{code: "OPERATION_TAG_INCOMPATIBLE", path: "paths", msg: err.Error()})
	}
	outside := updateIDOutsideWrapper(doc, r)
	refs, err := resolveSDKNames(r, tag, sdkModule, outside, file, fields)
	if err != nil {
		return nil, asEligibility(entry, &shapeError{code: "SDK_SHAPE_UNSUPPORTED", path: "resource", msg: err.Error()})
	}
	v := &validated{entry: entry, resource: r, refs: refs, e2e: e2e, file: file, updateIDOutsideWrapper: outside, wrapperFields: fields, plain: plainExamples(doc),
		feature: disabledFeature(doc, r), switchText: enableSwitchText(r)}
	if _, err := renderAll([]*validated{v}, sdkModule, module); err != nil {
		return nil, err
	}
	return v, nil
}

// applyImmutable makes each field with an immutable line one that only Create sends: the shared
// model then gives it the Immutable behavior, so the CRD rejects a change and Update leaves the
// field out. A PATCH keeps a field that the body and the mask leave out. A full replace would clear
// it, so the key needs a PATCH Update.
func applyImmutable(r *model.Resource, file *overrides.File) error {
	for _, line := range file.Lines() {
		if !file.Field(line.Component, line.Field).Immutable {
			continue
		}
		path := overrides.FileName + ":" + line.String() + ".immutable"
		i := slices.IndexFunc(r.Fields, func(f *model.ResourceField) bool { return f.Name == line.Field })
		switch {
		case i < 0:
			return &shapeError{code: codeOverrideUnused, path: path, msg: "the resource has no field " + line.Field}
		case r.Replace:
			return &shapeError{code: codeOverrideInvalid, path: path, msg: "a full-replace Update would clear a field that it leaves out; immutable needs a PATCH Update"}
		case r.Fields[i].Create == nil:
			return &shapeError{code: codeOverrideInvalid, path: path, msg: "Create does not send the field"}
		case r.Fields[i].Update == nil:
			return &shapeError{code: codeOverrideUnused, path: path, msg: "Update already leaves the field out, so the contract makes it immutable"}
		}
		r.Fields[i].Update = nil
		r.Fields[i].Behavior = model.Immutable
	}
	return nil
}

// overwriteIssues drops the issues that the one write of a new overwrite resource always has: Create,
// Update, and Delete are one operation, so Update reuses the Create request schema, and the write
// answers with its own response component instead of the resource. The shared model checks that
// the response has the fields of the resource (api.overwrite.writeReturnsResource), so only the
// wrapper issue of the write is dropped, never the one of Get.
func overwriteIssues(report issue.Report, file *overrides.File) issue.Report {
	if file == nil || file.Mode != overrides.ModeNew || file.API.Overwrite == nil || !file.API.Overwrite.WriteReturnsResource {
		return report
	}
	return slices.DeleteFunc(report, func(i issue.Issue) bool {
		switch i.Code {
		case "REQUEST_SCHEMA_REUSED":
			return strings.HasPrefix(i.Location, "paths.update.")
		case "RESPONSE_WRAPPER_UNSUPPORTED":
			return strings.HasPrefix(i.Location, "paths.create.") || strings.HasPrefix(i.Location, "paths.update.")
		}
		return false
	})
}

// maskIssues drops the update-mask issues that updateMask: omit settles. Update then sends no mask,
// and the server replaces the whole value of each field in the body, a nested oneOf included, so
// the mask paths that the shared module checks are never sent.
func maskIssues(report issue.Report, file *overrides.File) issue.Report {
	if file.OmitsUpdateMask() {
		return slices.DeleteFunc(report, func(i issue.Issue) bool {
			return i.Code == "UPDATE_MASK_NESTED_ONEOF_UNSUPPORTED" || i.Code == "UPDATE_MASK_CONTRACT_INVALID"
		})
	}
	if file != nil {
		return report
	}
	// A new kind has no overrides file. A mask pattern that rejects dotted paths states that the API
	// takes only top-level names and replaces the whole value of each listed field, the arms of a
	// oneOf included. Update then names the top-level field, and the old arm leaves with the old
	// value. A server that merges the new value into the old one breaks this rule: the e2e sweep,
	// which switches arms between steps, finds that server. A released kind states its behavior in
	// its overrides file (updateMask: omit), not by the pattern.
	return slices.DeleteFunc(report, func(i issue.Issue) bool {
		return i.Code == "UPDATE_MASK_NESTED_ONEOF_UNSUPPORTED"
	})
}

// hookFieldIssues drops the REQUIRED_VALUE_CAN_BE_EMPTY issues of a value below a field that a hook
// sets (setByHook). The generator renders nothing for such a field: the hook builds it, and the
// CR keeps its released type. A required string that the API accepts empty is then no rule of
// the generated CR, and a line cannot state it: it would change no generated code.
func hookFieldIssues(report issue.Report, entry kindEntry, file *overrides.File) issue.Report {
	if file == nil {
		return report
	}
	var prefixes []string
	for _, line := range file.Lines() {
		if line.Component == entry.Resource && file.Field(line.Component, line.Field).SetByHook {
			prefixes = append(prefixes, "components.schemas."+entry.Resource+"."+line.Field+".")
		}
	}
	if len(prefixes) == 0 {
		return report
	}
	return slices.DeleteFunc(report, func(i issue.Issue) bool {
		return i.Code == "REQUIRED_VALUE_CAN_BE_EMPTY" && slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(i.Location, prefix) })
	})
}

// emptyAcceptedIssues drops the REQUIRED_VALUE_CAN_BE_EMPTY issues that a requiredMayBeEmpty entry
// names: the released CR accepts the empty string and sends it as it is. An entry that names no
// issue is reported, so a stale line cannot stay.
func emptyAcceptedIssues(report issue.Report, file *overrides.File) issue.Report {
	if file == nil || len(file.RequiredMayBeEmpty) == 0 {
		return report
	}
	used := map[string]bool{}
	report = slices.DeleteFunc(report, func(i issue.Issue) bool {
		if i.Code != "REQUIRED_VALUE_CAN_BE_EMPTY" {
			return false
		}
		for _, entry := range file.RequiredMayBeEmpty {
			if strings.HasSuffix(i.Location, "."+entry.Path) {
				used[entry.Path] = true
				return true
			}
		}
		return false
	})
	for i, entry := range file.RequiredMayBeEmpty {
		if !used[entry.Path] && !entry.Derived {
			report = append(report, issue.Issue{
				Code:        "OVERRIDE_UNUSED",
				Location:    fmt.Sprintf("behavior-overrides.yaml:requiredMayBeEmpty[%d]", i),
				Message:     fmt.Sprintf("no required string of the contract ends with %q", entry.Path),
				Remediation: "Delete the entry, or fix its path.",
			})
		}
	}
	return report
}

// withFoldKept exempts the folded properties of a createAs line from the requiredness check of the
// shared module. Create takes the value flat and optional, and Update requires it inside the
// object, so the module cannot tell what a client sends when it leaves the value out. The
// generated Update builds the object only when a flat field is set, and the API keeps its stored
// value otherwise. That is what the module accepts for a property that the resource response
// requires and that a client keeps from state: computed and keepState. The property stays
// required in Update, so the SDK type is the one of the contract.
func withFoldKept(doc docType, entry kindEntry, file *overrides.File, policy model.Policy) model.Policy {
	if file == nil || doc.Components == nil || doc.Components.Schemas == nil {
		return policy
	}
	resource := doc.Components.Schemas.GetOrZero(entry.Resource)
	if resource == nil || resource.Schema() == nil || resource.Schema().Properties == nil {
		return policy
	}
	policy.Computed, policy.KeepState = slices.Clone(policy.Computed), slices.Clone(policy.KeepState)
	for _, line := range file.Lines() {
		fold := file.Field(line.Component, line.Field).CreateAs
		if len(fold) == 0 || line.Component != entry.Resource {
			continue
		}
		property := resource.Schema().Properties.GetOrZero(line.Field)
		if property == nil || componentName(property) == "" {
			continue // an inline object has no component name for the policy
		}
		for nested := range fold {
			key := componentName(property) + "." + nested
			policy.Computed = append(policy.Computed, key)
			policy.KeepState = append(policy.KeepState, key)
		}
	}
	return policy
}

// componentName is the component that a schema proxy references, or "" for an inline schema.
func componentName(proxy *base.SchemaProxy) string {
	return strings.TrimPrefix(proxy.GetReference(), "#/components/schemas/")
}

// nestedSkipIssues checks the skip lines of nested components. A skipped field is never sent, so
// the resource must have a type of the component with that field, a request must send the field,
// and no request may require it. The checks read a model without the nested skips: the shared
// model prunes a skipped field, and a request can name its own component for the same object, so
// the component name of the line is the one of the merged type.
func nestedSkipIssues(doc docType, entry kindEntry, file *overrides.File, policy model.Policy) error {
	if file == nil {
		return nil
	}
	var lines []overrides.Line
	for _, line := range file.Lines() {
		if line.Component != entry.Resource && file.Field(line.Component, line.Field).Skip {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	policy.Skip = slices.DeleteFunc(slices.Clone(policy.Skip), func(skipped string) bool {
		return !strings.HasPrefix(skipped, entry.Resource+".")
	})
	full, err := model.BuildWithPolicy(doc, entry.Resource, model.OperationIDs{}, policy)
	if err != nil {
		return fmt.Errorf("%s: build the resource without nested skips: %w", entry.Kind, err)
	}
	for _, line := range lines {
		path := overrides.FileName + ":" + line.String() + ".skip"
		fields := componentFields(full, line.Component, line.Field)
		if len(fields) == 0 {
			return &shapeError{code: codeOverrideUnused, path: path, msg: "the resource has no type of this component with this field"}
		}
		sent := false
		for _, field := range fields {
			for _, attrs := range []*model.Attrs{field.Create, field.Update} {
				if attrs == nil || attrs.ReadOnly {
					continue
				}
				sent = true
				if attrs.Required {
					return &shapeError{code: codeOverrideInvalid, path: path, msg: "a request requires this field, so the CR must send it"}
				}
			}
		}
		if !sent {
			return &shapeError{code: codeOverrideUnused, path: path, msg: "Create and Update do not send this field"}
		}
	}
	return nil
}

// componentFields returns the fields with the given name of the types that come from the component.
func componentFields(r *model.Resource, component, name string) []*model.Field {
	var out []*model.Field
	seen := map[*model.Type]bool{}
	var walk func(*model.Type)
	walk = func(t *model.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		walk(t.Elem)
		if t.Schema == component {
			for _, f := range t.Fields {
				if f.Name == name {
					out = append(out, f)
				}
			}
		}
		for _, f := range t.Fields {
			walk(f.Type)
		}
	}
	for _, f := range r.Fields {
		walk(f.Type)
	}
	return out
}

// getOnlySkipIssues checks each skip of a resource field that only Get has. Create and Update
// already omit such a field, so the skip changes no request. It is used only when the contract
// checks fail under the field without it, such as for a response enum that has no zero value.
func getOnlySkipIssues(doc docType, entry kindEntry, file *overrides.File, policy model.Policy) error {
	for _, line := range file.Lines() {
		if line.Component != entry.Resource || !file.Field(line.Component, line.Field).Skip ||
			slices.Contains(file.PrunedArms, line.Field) || requestHasField(doc, entry.Resource, file, line.Field) {
			continue
		}
		// A field of an inlined object is in the request inside that object, and the skip leaves it out.
		if _, inlined := file.Inlined[line.Field]; inlined {
			continue
		}
		name := entry.Resource + "." + line.Field
		without := policy
		without.Skip = slices.DeleteFunc(slices.Clone(policy.Skip), func(s string) bool { return s == name })
		used := false
		for _, i := range model.ValidateWithPolicy(doc, entry.Resource, model.OperationIDs{}, without) {
			if strings.HasPrefix(i.Location, name+".") || i.Location == name || strings.Contains(i.Message, entry.Resource+": "+line.Field+".") {
				used = true
			}
		}
		if !used {
			return &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":" + line.String() + ".skip",
				msg: "Create and Update already omit this field, and the contract checks pass without the skip"}
		}
	}
	return nil
}

// undeclaredServerOwned stops the run for an overwrite resource whose items have a field that the
// server owns, when the kind's file does not say so (serverOwned). Get marks the field readOnly and
// the write requires it, as for the id of a tag that only a write by id can rename. Without the
// line the CR asks the user for the value, and Delete sends an empty list that the API rejects or
// takes as a removal. The shape must never come out wrong without a word.
func undeclaredServerOwned(r *model.Resource, file *overrides.File) error {
	if !r.Overwrite || file.HasServerOwned() {
		return nil
	}
	for _, f := range r.Fields {
		if f.Create == nil || f.Type == nil || f.Type.Kind != model.List || f.Type.Elem == nil {
			continue
		}
		for _, item := range f.Type.Elem.Fields {
			if item.Attrs.ReadOnly && item.Update != nil && item.Update.Required {
				return &shapeError{code: "SERVER_OWNED_FIELD_UNDECLARED", path: "resource." + f.Name + "." + item.Name,
					msg: fmt.Sprintf("Get marks %s of an item of %s readOnly, and the write requires it: the server owns it. Without a line the CR asks for the value, and Delete sends an empty list. Add types.%s.fields.%s: {serverOwned: true} to behavior-overrides.yaml", item.Name, f.Name, f.Type.Elem.Schema, item.Name)}
			}
		}
	}
	return nil
}

// withUpdateIDFromContract reads where the Update of a released kind takes the id. The contract
// decides: an Update path with no id parameter takes the id in the body. A file never says it, so
// an API that moves the id from the body (PUT /things) to the path (PATCH /things/{id}) generates
// with no edit. A new kind has no file that sets it and always takes the id in the path.
func withUpdateIDFromContract(doc docType, entry kindEntry, file *overrides.File) (*overrides.File, error) {
	if file == nil || file.Mode != overrides.ModeExisting {
		return file, nil
	}
	policy := withFoldKept(doc, entry, file, withHookEnums(doc, entry, file, file.Policy()))
	inBody := slices.ContainsFunc(model.ValidateWithPolicy(doc, entry.Resource, model.OperationIDs{}, policy), func(i issue.Issue) bool {
		return i.Code == "UPDATE_ID_IN_BODY_UNSUPPORTED"
	})
	if err := file.CheckUpdateID(inBody); err != nil {
		return nil, &shapeError{code: codeOverrideInvalid, path: overrides.FileName + ":api", msg: err.Error()}
	}
	if !inBody {
		return file, nil
	}
	inferred := *file
	inferred.API.UpdateIDInBody = true
	return &inferred, nil
}

// withUpdateIDPlacement tells the shared model that Update sends the id beside its request
// wrapper, when the contract says so: the Update body has the id property, and the wrapper does
// not. The shared model reads this only from its own api key; opgen reads it from the contract.
func withUpdateIDPlacement(doc docType, entry kindEntry, policy model.Policy) model.Policy {
	if policy.RequestWrapper == "" || !policy.UpdateIDInBody || policy.UpdateIDOutsideWrapper {
		return policy
	}
	probe := policy
	probe.UpdateIDOutsideWrapper = true
	r, err := model.BuildWithPolicy(doc, entry.Resource, model.OperationIDs{}, probe)
	if err != nil {
		return policy // validation reports the problem with the policy as it is
	}
	body := requestBodySchema(doc, r.Update)
	wrapper := requestProperties(body)[policy.RequestWrapper]
	if wrapper == nil || hasRequestProperty(wrapper.Schema(), r.ID()) || !hasRequestProperty(body, r.ID()) {
		return policy
	}
	return probe
}

// updateIDOutsideWrapper checks whether Update has the id beside its resource wrapper.
// The shared model describes the resource inside the wrapper but not sibling fields.
func updateIDOutsideWrapper(doc docType, r *model.Resource) bool {
	if !r.Policy.UpdateIDInBody || r.Policy.WrapperOf(false) == "" || doc.Paths == nil || doc.Paths.PathItems == nil {
		return false
	}
	return hasRequestProperty(requestBodySchema(doc, r.Update), r.ID())
}

func requestBodySchema(doc docType, operation model.Operation) *base.Schema {
	if doc.Paths == nil || doc.Paths.PathItems == nil {
		return nil
	}
	item, ok := doc.Paths.PathItems.Get(operation.Path)
	if !ok || item == nil {
		return nil
	}
	op, ok := item.GetOperations().Get(strings.ToLower(operation.Method))
	if !ok || op == nil || op.RequestBody == nil || op.RequestBody.Content == nil {
		return nil
	}
	media := op.RequestBody.Content.GetOrZero("application/json")
	if media == nil || media.Schema == nil {
		return nil
	}
	schema := media.Schema.Schema()
	if operation.BodyItems && schema != nil && schema.Items != nil && schema.Items.IsA() {
		// A batch write sends an array of one request item: the item has the fields.
		return schema.Items.A.Schema()
	}
	return schema
}

func checkRequestValues(doc docType, r *model.Resource, file *overrides.File) error {
	if r.Policy.RequestWrapper == "" {
		return nil
	}
	for _, request := range []struct {
		name string
		op   model.Operation
	}{{"create", r.Create}, {"update", r.Update}} {
		if r.Policy.WrapperOf(request.name == "create") == "" {
			continue // the body is the resource: it has no field beside a wrapper
		}
		properties := requestProperties(requestBodySchema(doc, request.op))
		values := map[string]overrides.RequestValue{}
		if file != nil {
			values = file.API.RequestValues[request.name]
		}
		for _, name := range sortedKeys(values) {
			if _, ok := properties[name]; !ok {
				return &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":api.requestValues." + request.name + "." + name,
					msg: "the request body has no such sibling field"}
			}
		}
		for _, name := range sortedKeys(properties) {
			property := properties[name]
			if name == r.Policy.RequestWrapper || (request.name == "create" && r.CreateRequestIDIn == model.RequestInBody && name == r.CreateRequestID) ||
				isValidateOnlyFlag(r, request.name, name) ||
				(request.name == "update" && r.Policy.UpdateIDInBody && name == r.ID()) ||
				(request.name == "update" && r.MaskInBody && name == r.UpdateMask) ||
				(property.Schema() != nil && property.Schema().ReadOnly != nil && *property.Schema().ReadOnly) {
				continue
			}
			if _, ok := values[name]; !ok && !(request.name == "create" && slices.ContainsFunc(r.CreateValues, func(v model.QueryValue) bool { return v.Name == name })) {
				return unsupported("api."+request.name+"."+name, "the request field beside the wrapper needs api.requestValues.%s.%s", request.name, name)
			}
		}
	}
	return nil
}

func requestProperties(schema *base.Schema) map[string]*base.SchemaProxy {
	out := map[string]*base.SchemaProxy{}
	if schema == nil {
		return out
	}
	if schema.Properties != nil {
		for name, property := range schema.Properties.FromOldest() {
			out[name] = property
		}
	}
	for _, part := range schema.AllOf {
		for name, property := range requestProperties(part.Schema()) {
			out[name] = property
		}
	}
	return out
}

func hasRequestProperty(schema *base.Schema, name string) bool {
	if schema == nil {
		return false
	}
	if schema.Properties != nil {
		if _, ok := schema.Properties.Get(name); ok {
			return true
		}
	}
	for _, part := range schema.AllOf {
		if hasRequestProperty(part.Schema(), name) {
			return true
		}
	}
	return false
}

// checkSDK checks that the pinned SDK has every name that the generated code uses. It sets the
// SDK names that the code uses, for example a value type in place of a pointer.
func checkSDK(all []*validated, input source.Input, loadDir string) error {
	var refs []sdkcheck.Ref
	for _, v := range all {
		refs = append(refs, v.refs...)
	}
	if len(refs) == 0 {
		return nil
	}
	loaded, err := sdkcheck.Load(refs, loadDir)
	if err != nil {
		return err
	}
	var report issue.Report
	for _, v := range all {
		report = append(report, located(v.entry, sdkIssues(v.refs, loaded, input))...)
	}
	if len(report) != 0 {
		return &EligibilityError{Report: report.Normalize()}
	}
	return nil
}

func sdkIssues(refs []sdkcheck.Ref, loaded map[string]*packages.Package, input source.Input) issue.Report {
	return sdkcheck.Issues(refs, loaded, func(sdkcheck.Ref) sdkcheck.Source {
		return sdkcheck.Source{Module: input.SDKModule, Version: input.SDKVersion, Dir: input.SDKDir,
			Remediation: "Load the Go SDK and the OpenAPI of the version that the operator go.mod pins."}
	})
}

// renderAll renders every kind and the files that list them.
func renderAll(all []*validated, sdkModule, module string) (output, error) {
	return renderEverything(all, nil, sdkModule, module)
}

// renderEverything renders every kind, the collection kinds too, and the files that list them.
func renderEverything(all []*validated, collections []*collectionKind, sdkModule, module string) (output, error) {
	linkPrerequisites(all)
	out := output{files: map[string][]byte{}}
	var kinds []*kindData
	var report issue.Report
	for _, v := range all {
		files, d, err := renderOne(v, module)
		if err != nil {
			report = append(report, eligibility(v.entry, err).Report...)
			continue
		}
		kinds = append(kinds, d)
		for path, data := range files {
			out.files[path] = data
		}
		if d.NoManifest != "" {
			out.notes = append(out.notes, fmt.Sprintf("no manifest for %s: %s", d.Kind, d.NoManifest))
		}
		if d.ValidateOnlyNote != "" {
			out.notes = append(out.notes, fmt.Sprintf("%s: %s", d.Kind, d.ValidateOnlyNote))
		}
	}
	for _, c := range collections {
		files, err := renderCollection(c)
		if err != nil {
			report = append(report, eligibility(c.entry, err).Report...)
			continue
		}
		kinds = append(kinds, c.kindData(sdkModule))
		for path, data := range files {
			out.files[path] = data
		}
	}
	if len(report) != 0 {
		return output{}, &EligibilityError{Report: report.Normalize()}
	}
	slices.SortStableFunc(kinds, func(a, b *kindData) int { return strings.Compare(a.Kind, b.Kind) })
	shared, err := renderShared(module, sdkModule+"/go/openapi/cxsdk", kinds)
	if err != nil {
		return output{}, err
	}
	for path, data := range shared.files {
		out.files[path] = data
	}
	out.blocks = shared.blocks
	out.entries = shared.entries
	return out, nil
}

func renderOne(v *validated, module string) (map[string][]byte, *kindData, error) {
	d, err := buildKind(v.resource, v.refs, v.entry, module, v.file, v.updateIDOutsideWrapper, v.wrapperFields, v.plain)
	if err != nil {
		return nil, nil, err
	}
	ix, err := indexRefs(v.refs)
	if err != nil {
		return nil, nil, err
	}
	full, _, e2e, err := buildValues(d, ix, v.e2e)
	if err != nil {
		return nil, nil, err
	}
	d.E2E = e2e
	if v.requires != nil {
		d.Requires = v.requires.entry.Kind
	}
	if v.switchRequired {
		if d.Switch, err = switchOf(d, ix); err != nil {
			return nil, nil, err
		}
	}
	files, err := renderKind(d, full)
	if err != nil {
		return nil, nil, &shapeError{code: "RENDERER_OUTPUT_INVALID", path: "renderer.output", msg: err.Error()}
	}
	data, reason, err := renderManifest(v, d)
	if err != nil {
		return nil, nil, err
	}
	if data != nil {
		files[manifestPath(d.Kind)] = data
	}
	d.NoManifest = reason
	return files, d, nil
}

// readOverrides reads the behavior-overrides file of a kind. It returns nil when path is "" or the
// file does not exist: the kind follows the contract alone.
func readOverrides(path string) (*overrides.File, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	file, err := overrides.Parse(data)
	if err != nil {
		return nil, &shapeError{code: codeOverrideInvalid, path: overrides.FileName, msg: err.Error()}
	}
	return file, nil
}

// overrideIssues checks that the file is for the resource of the kind, and that each line names a
// property of a component of the contract. The renderer then checks that each line changes the
// output.
func overrideIssues(doc docType, entry kindEntry, file *overrides.File) error {
	if file == nil {
		return nil
	}
	if file.Resource != entry.Resource {
		return &shapeError{code: "OVERRIDE_RESOURCE_MISMATCH", path: overrides.FileName,
			msg: fmt.Sprintf("the file is for resource %q, but the kind is resource %q", file.Resource, entry.Resource)}
	}
	for _, line := range file.Lines() {
		if line.Component == entry.Resource && file.Field(line.Component, line.Field).Inline {
			continue // reshape moved the fields of the object into the resource, and checked the line
		}
		ok := false
		if doc.Components != nil && doc.Components.Schemas != nil {
			if proxy, found := doc.Components.Schemas.Get(line.Component); found && proxy.Schema() != nil && proxy.Schema().Properties != nil {
				property, found := proxy.Schema().Properties.Get(line.Field)
				ok = found
				change := file.Field(line.Component, line.Field)
				if found && change.Skip && property.Schema() != nil && property.Schema().ReadOnly != nil && *property.Schema().ReadOnly {
					return &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":" + line.String() + ".skip", msg: "the contract already marks this field read-only"}
				}
				// A skipped arm of a oneOf group of the response is used even when the requests omit it: the
				// skip removes the arm, so the groups of Get and the requests agree. A skip of another field
				// that only Get has is checked against the contract in getOnlySkipIssues.
				if found && change.ReadOnly && property.Schema() != nil && property.Schema().ReadOnly != nil && *property.Schema().ReadOnly {
					return &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":" + line.String() + ".readOnly", msg: "the contract already marks this field read-only"}
				}
				if found && change.Optional &&
					((line.Component == entry.Resource && !requestRequiresField(doc, entry.Resource, file, line.Field, change.RequestAs)) ||
						(line.Component != entry.Resource && !slices.Contains(proxy.Schema().Required, line.Field))) {
					return &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":" + line.String() + ".optional", msg: "the contract already makes this field optional"}
				}
			}
		}
		if !ok && line.Component == entry.Resource && file.Field(line.Component, line.Field).Skip {
			// A field that only the requests have has no property in the resource component.
			requestOnly, err := requestOnlyField(doc, entry, file, line.Field)
			if err != nil {
				return err
			}
			ok = requestOnly
		}
		if !ok {
			return &shapeError{code: codeOverrideUnused, path: overrides.FileName + ":" + line.String(), msg: "the contract has no such property"}
		}
	}
	for name, enum := range file.Enums {
		location := overrides.FileName + ":enums." + name
		if doc.Components == nil || doc.Components.Schemas == nil {
			return &shapeError{code: codeOverrideUnused, path: location, msg: "the contract has no component schemas"}
		}
		proxy := doc.Components.Schemas.GetOrZero(name)
		if proxy == nil || proxy.Schema() == nil || len(proxy.Schema().Enum) == 0 {
			return &shapeError{code: codeOverrideUnused, path: location, msg: "the contract has no such enum"}
		}
		var contract []string
		for _, value := range proxy.Schema().Enum {
			contract = append(contract, value.Value)
		}
		for _, value := range enum.RejectedAPIValues() {
			if !slices.Contains(contract, value) {
				return &shapeError{code: codeOverrideInvalid, path: location, msg: fmt.Sprintf("the API enum has no value %q", value)}
			}
		}
		hasZero := len(contract) != 0 && strings.HasSuffix(contract[0], "_UNSPECIFIED")
		if hasZero != (enum.Zero != "") {
			return &shapeError{code: codeOverrideInvalid, path: location + ".zero", msg: "zero must name the *_UNSPECIFIED value, and only that value"}
		}
		if hasZero && enum.IsRejected(contract[0]) {
			return &shapeError{code: codeOverrideInvalid, path: location, msg: "the zero API value belongs only in zero"}
		}
		var accepted []string
		for i, value := range contract {
			if (i == 0 && hasZero) || enum.IsRejected(value) {
				continue
			}
			accepted = append(accepted, value)
		}
		// An enum with only the zero value, such as a condition type with one operator, accepts it
		// unless rejectZero says that the API refuses it.
		if len(accepted) == 0 && (!hasZero || enum.RejectZero) {
			return &shapeError{code: codeOverrideInvalid, path: location, msg: "every API value is rejected"}
		}
		for value := range enum.Names {
			if !slices.Contains(accepted, value) {
				return &shapeError{code: codeOverrideInvalid, path: location + ".names." + value, msg: "name an accepted API value"}
			}
		}
		for _, value := range enum.Order {
			// An accepted zero value can be placed in the order, as the released enum has it.
			if !slices.Contains(accepted, value) && (!hasZero || enum.RejectZero || value != contract[0]) {
				return &shapeError{code: codeOverrideInvalid, path: location + ".order", msg: fmt.Sprintf("%q is not an accepted API value", value)}
			}
		}
		if enum.TrimPrefix != "" && !slices.ContainsFunc(accepted, func(value string) bool { return strings.HasPrefix(value, enum.TrimPrefix) }) {
			return &shapeError{code: codeOverrideInvalid, path: location + ".trimPrefix", msg: fmt.Sprintf("%q is not a prefix of an accepted API value", enum.TrimPrefix)}
		}
	}
	return nil
}

// requestOnlyField reports whether Create or Update has a top-level field that the resource
// component does not have, such as a teamId that the API reads only on write. A skip line can name it.
func requestOnlyField(doc docType, entry kindEntry, file *overrides.File, field string) (bool, error) {
	fields, err := model.RequestOnlyFields(doc, entry.Resource, model.OperationIDs{}, file.Policy())
	if err != nil {
		return false, &shapeError{code: codeOverrideInvalid, path: overrides.FileName, msg: err.Error()}
	}
	return slices.Contains(fields, field), nil
}

// requestRequiresField reports whether Create or Update requires a top-level API property. The
// requests can hold the field at another path (requestAs): it is required when every segment of
// the path is required in its parent.
func requestRequiresField(doc docType, resource string, file *overrides.File, field, requestAs string) bool {
	path := []string{field}
	if requestAs != "" {
		path = strings.Split(requestAs, ".")
	}
	for _, body := range requestBodies(doc, resource, file) {
		if requiresPath(body, path) {
			return true
		}
	}
	return false
}

// requiresPath reports whether every segment of path is required in its parent object.
func requiresPath(schema *base.Schema, path []string) bool {
	for _, segment := range path {
		if !schemaRequiresProperty(schema, segment) {
			return false
		}
		proxy := requestProperties(schema)[segment]
		if proxy == nil {
			return true // a required property that the schema does not describe
		}
		schema = proxy.Schema()
	}
	return true
}

// requestHasField reports whether Create or Update can send a top-level API property.
func requestHasField(doc docType, resource string, file *overrides.File, field string) bool {
	return requestField(doc, resource, file, field, hasRequestProperty)
}

func requestField(doc docType, resource string, file *overrides.File, field string, matches func(*base.Schema, string) bool) bool {
	for _, body := range requestBodies(doc, resource, file) {
		if matches(body, field) {
			return true
		}
	}
	return false
}

// requestBodies returns the schemas of the Create and Update request bodies. With a request
// wrapper, the schema of the wrapper property is a body too.
func requestBodies(doc docType, resource string, file *overrides.File) []*base.Schema {
	if doc.Paths == nil || doc.Paths.PathItems == nil {
		return nil
	}
	var bodies []*base.Schema
	for _, item := range doc.Paths.PathItems.FromOldest() {
		for _, operation := range item.GetOperations().FromOldest() {
			id := operation.OperationId
			selected := strings.HasSuffix(id, "_Create"+resource) || strings.HasSuffix(id, "_Update"+resource) || strings.HasSuffix(id, "_Replace"+resource)
			if file.API.Operations != nil {
				selected = selected || id == file.API.Operations.Create || id == file.API.Operations.Update
			}
			if !selected || operation.RequestBody == nil || operation.RequestBody.Content == nil {
				continue
			}
			media := operation.RequestBody.Content.GetOrZero("application/json")
			if media == nil || media.Schema == nil {
				continue
			}
			body := media.Schema.Schema()
			if body == nil {
				continue
			}
			bodies = append(bodies, body)
			if wrapper := file.API.RequestWrapper; wrapper != "" && body.Properties != nil {
				if property := body.Properties.GetOrZero(wrapper); property != nil && property.Schema() != nil {
					bodies = append(bodies, property.Schema())
				}
			}
		}
	}
	return bodies
}

func schemaRequiresProperty(schema *base.Schema, property string) bool {
	if schema == nil {
		return false
	}
	if slices.Contains(schema.Required, property) {
		return true
	}
	for _, part := range schema.AllOf {
		if schemaRequiresProperty(part.Schema(), property) {
			return true
		}
	}
	return false
}

// refKindIssues checks that each ref line names a kind of the operator: a generated kind, or a kind
// whose types file exists in the API version of the ref (v1alpha1 when the ref has no version).
func refKindIssues(root string, kinds []kindEntry, file *overrides.File) error {
	for _, line := range file.Lines() {
		ref := file.Ref(line.Component, line.Field)
		if ref == nil || ref.Form == "namedBackendOnly" {
			// A backend-only reference has no resourceRef arm: its kind only names the API resource.
			continue
		}
		kind := ref.Kind
		// A listed kind is generated in its own API version. It may have no types file yet, because
		// the run writes the files only after this check.
		refVersion := ref.Version
		if refVersion == "" {
			refVersion = defaultAPIVersion
		}
		if slices.ContainsFunc(kinds, func(k kindEntry) bool {
			kindVersion := k.Version
			if kindVersion == "" {
				kindVersion = defaultAPIVersion
			}
			return k.Kind == kind && kindVersion == refVersion
		}) {
			continue
		}
		// A handwritten kind has its types file in the API directory of the version of the ref.
		dir := filepath.Join(filepath.Dir(apiDir), refVersion)
		if _, err := os.Stat(filepath.Join(root, dir, strings.ToLower(kind)+"_types.go")); err != nil {
			return &shapeError{code: codeOverrideInvalid, path: overrides.FileName + ":" + line.String() + ".ref.kind",
				msg: fmt.Sprintf("the operator has no kind %s", kind)}
		}
	}
	return nil
}

// eligibility turns an error of one kind into a report.
func eligibility(entry kindEntry, err error) *EligibilityError {
	var e *EligibilityError
	if errors.As(err, &e) {
		return e
	}
	return asEligibility(entry, err)
}

func asEligibility(entry kindEntry, err error) *EligibilityError {
	code, location := codeShapeUnsupported, "renderer"
	if s, ok := isShapeError(err); ok {
		code, location = s.code, s.path
	}
	remediation := map[string]string{
		codeShapeUnsupported:         "Use a contract shape that the operator renderer supports, or extend the renderer.",
		codeNameCollision:            "Rename the component or the field in the API contract.",
		codeUpdateOnlyField:          "Add `skip: true` for the field to " + overrides.FileName + " to leave it out of the CR and the requests, or extend the renderer to send an Update-only field.",
		codeE2EInvalid:               "Fix " + e2eFileName + ".",
		codeE2ERequired:              "Set the value in " + e2eFileName + ".",
		codeE2EUnused:                "Delete the line from " + e2eFileName + ", or fix the field path.",
		"OPERATION_TAG_INCOMPATIBLE": "Give every lifecycle operation exactly one matching SDK package tag.",
		"SDK_SHAPE_UNSUPPORTED":      "Use OpenAPI shapes that have deterministic generated Go SDK names and types.",
		"RENDERER_OUTPUT_INVALID":    "Use names and shapes that render as valid formatted Go code.",
	}[code]
	return &EligibilityError{Report: located(entry, issue.Report{{Code: code, Location: location, Message: err.Error(), Remediation: remediation}})}
}

// located prefixes each location with the kind, so a report of several kinds stays readable.
func located(entry kindEntry, report issue.Report) issue.Report {
	out := make(issue.Report, len(report))
	for i, is := range report {
		if !strings.HasPrefix(is.Location, entry.Kind+":") {
			is.Location = entry.Kind + ":" + is.Location
		}
		out[i] = is
	}
	return out.Normalize()
}

// notEnabled reads the feature from "<feature> is not enabled ...".
var notEnabled = regexp.MustCompile(`^(.+?) is not enabled`)

// disabledFeature returns the feature that the 412 response of the Create operation says is off,
// or "". The contract states such a precondition in the description of the response, for example
// "Product Analytics is not enabled for this team".
func disabledFeature(doc docType, r *model.Resource) string {
	if doc.Paths == nil || doc.Paths.PathItems == nil || r.Create.Path == "" {
		return ""
	}
	item, ok := doc.Paths.PathItems.Get(r.Create.Path)
	if !ok || item == nil {
		return ""
	}
	op, ok := item.GetOperations().Get(strings.ToLower(r.Create.Method))
	if !ok || op == nil || op.Responses == nil || op.Responses.Codes == nil {
		return ""
	}
	response := op.Responses.Codes.GetOrZero("412")
	if response == nil {
		return ""
	}
	match := notEnabled.FindStringSubmatch(response.Description)
	if match == nil {
		return ""
	}
	return match[1]
}

// enableSwitchText returns the description of the enabled field of a singleton that the API cannot
// remove, or "". Such a resource is the switch of a feature: its enabled field turns the feature on
// or off for the team.
func enableSwitchText(r *model.Resource) string {
	if !r.AlwaysExists {
		return ""
	}
	for _, f := range r.Fields {
		if f.Name == "enabled" && f.Type != nil && f.Type.Kind == model.Bool {
			return f.Description
		}
	}
	return ""
}

// linkPrerequisites connects a kind whose API answers 412 "<feature> is not enabled" to the
// singleton whose enabled field describes the same feature. The e2e test of the first kind then
// calls a helper that the e2e test of the second kind defines. Without it, a test account that has
// the feature off fails every spec of the first kind.
func linkPrerequisites(all []*validated) {
	for _, v := range all {
		v.requires, v.switchRequired = nil, false
	}
	for _, v := range all {
		if v.feature == "" {
			continue
		}
		for _, other := range all {
			if other != v && other.switchText != "" && strings.Contains(strings.ToLower(other.switchText), strings.ToLower(v.feature)) {
				v.requires, other.switchRequired = other, true
				break
			}
		}
	}
}

// switchOf reads the SDK names that the helper of an enable switch uses.
func switchOf(d *kindData, ix *refIndex) (*switchData, error) {
	if d.GetResponseField != "" {
		return nil, unsupported("get.response", "an enable switch needs a Get that returns the resource directly")
	}
	resource, err := ix.typeRef("fields")
	if err != nil {
		return nil, err
	}
	get, err := ix.field(resource.Name, "enabled")
	if err != nil {
		return nil, err
	}
	set, err := ix.field(d.UpdateBody, "enabled")
	if err != nil {
		return nil, err
	}
	return &switchData{GetField: get.Name, GetValue: !strings.HasPrefix(get.Want, "*"), SetField: set.Name, SetValue: !strings.HasPrefix(set.Want, "*")}, nil
}
