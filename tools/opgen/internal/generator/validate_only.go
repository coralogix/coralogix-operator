package generator

import (
	"fmt"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// validateOnly reads the SDK setters of the AIP-163 validate_only parameter of the calls that a
// reconcile sends. The validation webhook of the operator (internal/validateonly) sends the same
// call with the parameter set to true, so the API checks the write before Kubernetes stores the
// resource.
//
// The check uses the call of the reconcile: Create for a CR without status.id, and Update for a CR
// with one. A kind that always takes the Update path (an overwrite resource, or a singleton without
// a status id) never sends Create, so only its Update counts. A call without the parameter is not
// checked: the webhook allows that write, and ValidateOnlyNote says so. A kind with no checked call
// generates the same code as before the parameter existed.
func (b *builder) validateOnly(r *model.Resource, d *kindData) error {
	updateOnly := d.Overwrite || d.StatuslessSingleton
	for _, call := range []struct {
		name string
		has  bool
		out  *string
	}{
		{"create", r.CreateValidateOnly && !updateOnly, &d.CreateValidateOnly},
		{"update", r.UpdateValidateOnly, &d.UpdateValidateOnly},
	} {
		if !call.has {
			continue
		}
		builderType, err := b.ix.typeRef(call.name)
		if err != nil {
			return err
		}
		setter, err := b.ix.method(call.name+".validateOnly", builderType.Name)
		if err != nil {
			return err
		}
		*call.out = setter.Name
	}
	d.ValidateOnlyNote = validateOnlyNote(r, d, updateOnly)
	return nil
}

// validateOnlyNote says which write of the kind the validation webhook does not check, although the
// contract has validate_only on a call of the kind. It is "" when the webhook checks every write, or
// when the contract has no validate_only.
func validateOnlyNote(r *model.Resource, d *kindData, updateOnly bool) string {
	switch {
	case !r.CreateValidateOnly && !r.UpdateValidateOnly:
		return ""
	case updateOnly && d.UpdateValidateOnly == "":
		return "no validate-only check: a reconcile sends only Update, and Update has no validate_only"
	case updateOnly:
		return ""
	case d.CreateValidateOnly == "":
		return "the validate-only check covers Update only: Create has no validate_only"
	case d.UpdateValidateOnly == "":
		return "the validate-only check covers Create only: Update has no validate_only"
	}
	return ""
}

// ChecksWrites is true when the validation webhook checks a write of the kind.
func (d *kindData) ChecksWrites() bool {
	return d.CreateValidateOnly != "" || d.UpdateValidateOnly != ""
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
