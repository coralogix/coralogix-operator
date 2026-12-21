package generator

import (
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	iacoverrides "github.com/coralogix/coralogix-management-sdk/iac/overrides"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// codeRedundantOperationPin is the issue code of an api.operations block that names the operations
// that the contract already gives by name.
const codeRedundantOperationPin = "REDUNDANT_OPERATION_PIN"

// The shared module finds the lifecycle operations of a resource by the operationId suffix:
// _Create<Resource>, _Get<Resource>, _Update<Resource> or _Replace<Resource>, and _Delete<Resource>.
// When two operations match one step and only one is not deprecated, it takes that one, so an API
// that moves its Update from a PUT to a PATCH needs no change here. api.operations pins the
// operations for a contract whose ids do not follow the names. A pin of the same operations is
// redundant, and it breaks when the API drops or renames a pinned operation. opgen therefore
// states the operations only where the names fail, and reads the others from the contract, as the
// Terraform generator does.

// discoveredOperations returns the operationId that the contract names for each lifecycle step of
// the resource by suffix. A step with no match, or with several that preferCurrent cannot settle,
// has an empty id.
func discoveredOperations(doc docType, resource string) iacoverrides.Operations {
	return iacoverrides.Operations{
		Create: discoveredOperation(doc, resource, "Create"),
		Get:    discoveredOperation(doc, resource, "Get"),
		Update: discoveredOperation(doc, resource, "Update", "Replace"),
		Delete: discoveredOperation(doc, resource, "Delete"),
	}
}

// discoveredOperation returns the one operationId that ends in _<verb><resource> for one of the
// verbs. Several matches settle on the one that is not deprecated, as the shared module does.
func discoveredOperation(doc docType, resource string, verbs ...string) string {
	if doc == nil || doc.Paths == nil || doc.Paths.PathItems == nil {
		return ""
	}
	var current, deprecated []string
	for _, item := range doc.Paths.PathItems.FromOldest() {
		for _, operation := range item.GetOperations().FromOldest() {
			for _, verb := range verbs {
				if !strings.HasSuffix(operation.OperationId, "_"+verb+resource) {
					continue
				}
				if operation.Deprecated != nil && *operation.Deprecated {
					deprecated = append(deprecated, operation.OperationId)
				} else {
					current = append(current, operation.OperationId)
				}
			}
		}
	}
	switch {
	case len(current) == 1:
		return current[0]
	case len(current) == 0 && len(deprecated) == 1:
		return deprecated[0]
	}
	return ""
}

func completeOperations(o iacoverrides.Operations) bool {
	return o.Create != "" && o.Get != "" && o.Update != "" && o.Delete != ""
}

// resolveOperations gives a released kind the lifecycle operations that the reshape of the contract
// and the renderer read from the file: the ones that api.operations pins, or the four that the
// contract names by suffix when the file pins none. It runs once for a file.
func (d *documents) resolveOperations(entry kindEntry, file *overrides.File) error {
	if file == nil || file.Mode != overrides.ModeExisting || file.OperationsResolved {
		return nil
	}
	file.OperationsResolved = true
	file.OperationsPinned = file.API.Operations != nil
	if file.OperationsPinned {
		return nil
	}
	doc, err := d.sharedDocument()
	if err != nil {
		return err
	}
	if found := discoveredOperations(doc, entry.Resource); completeOperations(found) {
		file.API.Operations = &found
	}
	if file.API.Operations == nil && (file.API.GetAtOwnPath || file.API.IDInQuery != "") {
		return &shapeError{code: codeOverrideInvalid, path: overrides.FileName + ":api",
			msg: "api.getAtOwnPath and api.idInQuery need the lifecycle operations, and the contract has no unique _Create, _Get, _Update or _Replace, and _Delete operation for " + entry.Resource + ". Pin them with api.operations"}
	}
	return nil
}

// redundantOperationPin stops a kind whose api.operations name the operations that the shared
// module finds by itself. It builds the resource again with no pinned operation, and compares the
// operations. A build that fails, or finds other operations, means the pin is needed.
func redundantOperationPin(doc docType, entry kindEntry, file *overrides.File, policy model.Policy, r *model.Resource) error {
	if file == nil || !file.OperationsPinned || policy.Operations == (model.OperationIDs{}) {
		return nil
	}
	probe := policy
	probe.Operations = model.OperationIDs{}
	// A build without the pin that fails means that the pin is needed, so its error is not an issue.
	found, buildErr := model.BuildWithPolicy(doc, entry.Resource, model.OperationIDs{}, probe)
	same := buildErr == nil &&
		found.Create.OperationID == r.Create.OperationID && found.Get.OperationID == r.Get.OperationID &&
		found.Update.OperationID == r.Update.OperationID && found.Delete.OperationID == r.Delete.OperationID
	if !same || policy.Operations.List != "" {
		return nil
	}
	// The reshape of the contract reads the operations of the file before the shared module runs, so
	// it can name them only by suffix. A kind with a reshape keeps a pin that the suffix does not give.
	if needsReshape(file) || len(file.UnsupportedArms()) != 0 {
		byName := discoveredOperations(doc, entry.Resource)
		if byName != (iacoverrides.Operations{Create: r.Create.OperationID, Get: r.Get.OperationID, Update: r.Update.OperationID, Delete: r.Delete.OperationID}) {
			return nil
		}
	}
	return &shapeError{code: codeRedundantOperationPin, path: overrides.FileName + ":api.operations",
		msg: "the contract gives these operations by name (_Create, _Get, _Update or _Replace, _Delete plus the resource name), so the pin adds nothing, and it breaks when the API replaces one of them. Remove api.operations"}
}
