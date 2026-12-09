package generator

import (
	"fmt"

	"github.com/coralogix/coralogix-management-sdk/iac/model"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// validateOnly reads the SDK names of the AIP-163 validate-only flag of the calls that a reconcile
// sends. The validation webhook of the operator (internal/validateonly) sends the same call with the
// flag set to true, so the API checks the write before Kubernetes stores the resource. The flag is
// a query parameter (a gRPC binding of body: "<resource>"), which the check sets with the setter of
// the request builder, or a property at the top level of the JSON body (body: "*"), which the check
// sets in the body that it built. The reconcile never sends the flag.
//
// The check uses the call of the reconcile: Create for a CR without status.id, and Update for a CR
// with one. A kind that always takes the Update path (an overwrite resource, or a singleton without
// a status id) never sends Create, so only its Update counts. A call without the flag is not
// checked: the webhook allows that write, and ValidateOnlyNote says so. A kind with no checked call
// generates the same code as before the flag existed.
func (b *builder) validateOnly(r *model.Resource, d *kindData) error {
	updateOnly := d.Overwrite || d.StatuslessSingleton
	for _, call := range []struct {
		name   string
		in     model.RequestLocation
		body   string
		setter *string
		field  *string
	}{
		{"create", r.CreateValidateOnlyIn, d.CreateBody, &d.CreateValidateOnly, &d.CreateValidateOnlyField},
		{"update", r.UpdateValidateOnlyIn, d.UpdateBody, &d.UpdateValidateOnly, &d.UpdateValidateOnlyField},
	} {
		if call.name == "create" && updateOnly {
			continue
		}
		switch call.in {
		case model.RequestInQuery:
			builderType, err := b.ix.typeRef(call.name)
			if err != nil {
				return err
			}
			setter, err := b.ix.method(call.name+".validateOnly", builderType.Name)
			if err != nil {
				return err
			}
			*call.setter = setter.Name
		case model.RequestInBody:
			if err := b.validateOnlyRequestValue(call.name); err != nil {
				return err
			}
			// validate_only and validateOnly have one SDK field, ValidateOnly.
			ref, err := b.ix.field(call.body, "validateOnly")
			if err != nil {
				return unsupported(call.name+".body.validateOnly", "%s", err)
			}
			if ref.Want != "*bool" {
				// The shared SDK check asks for an optional bool, so this is a guard.
				return unsupported(call.name+".body.validateOnly", "the validate-only flag must be a *bool, not %s", ref.Want)
			}
			*call.field = ref.Name
		}
	}
	d.ValidateOnlyNote = validateOnlyNote(r, d, updateOnly)
	return nil
}

// validateOnlyRequestValue refuses an api.requestValues line for the validate-only flag of a body:
// only the check sends the flag, and the reconcile never does.
func (b *builder) validateOnlyRequestValue(request string) error {
	if b.file == nil {
		return nil
	}
	for _, name := range []string{"validateOnly", "validate_only"} {
		if _, ok := b.file.API.RequestValues[request][name]; ok {
			return &shapeError{code: codeOverrideInvalid, path: overrides.FileName + ":api.requestValues." + request + "." + name,
				msg: "the field is the validate-only flag, which only the check of the validation webhook sends; remove the line"}
		}
	}
	return nil
}

// isValidateOnlyFlag reports whether name is the validate-only flag in the body of the request
// (create or update) of r.
func isValidateOnlyFlag(r *model.Resource, request, name string) bool {
	in := r.CreateValidateOnlyIn
	if request == "update" {
		in = r.UpdateValidateOnlyIn
	}
	return in == model.RequestInBody && (name == "validateOnly" || name == "validate_only")
}

// validateOnlyNote says which write of the kind the validation webhook does not check, although the
// contract has validate_only on a call of the kind. It is "" when the webhook checks every write, or
// when the contract has no validate_only.
func validateOnlyNote(r *model.Resource, d *kindData, updateOnly bool) string {
	switch {
	case !r.CreateValidateOnly && !r.UpdateValidateOnly:
		return ""
	case updateOnly && !d.ChecksUpdate():
		return "no validate-only check: a reconcile sends only Update, and Update has no validate_only"
	case updateOnly:
		return ""
	case !d.ChecksCreate():
		return "the validate-only check covers Update only: Create has no validate_only"
	case !d.ChecksUpdate():
		return "the validate-only check covers Create only: Update has no validate_only"
	}
	return ""
}

// ChecksWrites is true when the validation webhook checks a write of the kind.
func (d *kindData) ChecksWrites() bool {
	return d.ChecksCreate() || d.ChecksUpdate()
}

// ChecksCreate is true when the validation webhook checks the Create of the kind.
func (d *kindData) ChecksCreate() bool {
	return d.CreateValidateOnly != "" || d.CreateValidateOnlyField != ""
}

// ChecksUpdate is true when the validation webhook checks the Update of the kind.
func (d *kindData) ChecksUpdate() bool {
	return d.UpdateValidateOnly != "" || d.UpdateValidateOnlyField != ""
}

// stepData is the data of a step of a write that the reconcile (HandleCreation or HandleUpdate) and
// the validate-only check share, so both build the same body. In the check (Check), a step returns
// only an error, and it writes no comment, log, or status.
type stepData struct {
	*kindData
	Check bool
}

// step returns the data of a shared step.
func step(d *kindData, check bool) stepData {
	return stepData{kindData: d, Check: check}
}

// CreateReturn is what a return statement of a Create step starts with, before the error. The check
// returns only the error.
func (s stepData) CreateReturn() string {
	if s.Check {
		return ""
	}
	return s.kindData.CreateReturn()
}

// validateOnlyRules returns the rules of the ValidatingWebhookConfiguration of the chart: one rule
// for each API version with a checked kind. The webhook checks a CREATE and an UPDATE; a DELETE is
// never checked.
func validateOnlyRules(kinds []*kindData) string {
	var versions []string
	resources := map[string][]string{}
	for _, k := range kinds {
		if !k.ChecksWrites() {
			continue
		}
		if _, ok := resources[k.APIVersion()]; !ok {
			versions = append(versions, k.APIVersion())
		}
		resources[k.APIVersion()] = append(resources[k.APIVersion()], k.Plural)
	}
	var out string
	for _, v := range versions {
		out += fmt.Sprintf("      - apiGroups:\n          - coralogix.com\n        apiVersions:\n          - %s\n        operations:\n          - CREATE\n          - UPDATE\n        resources:\n", v)
		for _, plural := range resources[v] {
			out += "          - " + plural + "\n"
		}
		out += "        scope: Namespaced\n"
	}
	return out
}
