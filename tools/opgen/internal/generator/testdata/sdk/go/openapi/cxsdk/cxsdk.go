// Package cxsdk is a small stand-in for the client set of the management SDK.
package cxsdk

import (
	"errors"
	batchthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/batch_things_service"
	bulkthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/bulk_things_service"
	disablethings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/disable_things_service"
	listthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/list_things_service"
	memberthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/member_things_service"
	mixedthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/mixed_things_service"
	ownpaththings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/own_path_things_service"
	queryidthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/query_id_things_service"
	querykeythings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/query_key_things_service"
	querypatchthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/query_patch_things_service"
	"net/http"

	armthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/arm_things_service"
	bodyflagthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/body_flag_things_service"
	bodyidthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/body_id_things_service"
	boxedidthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/boxed_id_things_service"
	contentthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/content_things_service"
	hookdeletethings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/hook_delete_things_service"
	hookthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/hook_things_service"
	itemthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/item_things_service"
	keythings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/key_things_service"
	maskthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/mask_things_service"
	patchthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/patch_things_service"
	refthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/ref_things_service"
	secretthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/secret_things_service"
	settingthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/setting_things_service"
	thingpolicies "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/thing_policies_service"
	thingtags "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/thing_tags_service"
	things "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/things_service"
	validatethings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/validate_things_service"
	wrappedthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/wrapped_things_service"
)

// ClientSet holds the API clients.
type ClientSet struct{}

// Things returns the client of the things API.
func (c *ClientSet) Things() *things.ThingsServiceAPIService {
	return things.NewThingsServiceAPIService()
}

// ValidateThings returns the client of the validate things API.
func (c *ClientSet) ValidateThings() *validatethings.ValidateThingsServiceAPIService {
	return validatethings.NewValidateThingsServiceAPIService()
}

// BodyFlagThings returns the client of the body flag things API.
func (c *ClientSet) BodyFlagThings() *bodyflagthings.BodyFlagThingsServiceAPIService {
	return bodyflagthings.NewBodyFlagThingsServiceAPIService()
}

// QueryKeyThings returns the client of the query key things API.
func (c *ClientSet) QueryKeyThings() *querykeythings.QueryKeyThingsServiceAPIService {
	return querykeythings.NewQueryKeyThingsServiceAPIService()
}

// PatchThings returns the client of the patch things API.
func (c *ClientSet) PatchThings() *patchthings.PatchThingsServiceAPIService {
	return patchthings.NewPatchThingsServiceAPIService()
}

// ItemThings returns the client of the item things API.
func (c *ClientSet) ItemThings() *itemthings.ItemThingsServiceAPIService {
	return itemthings.NewItemThingsServiceAPIService()
}

// MaskThings returns the client of the mask things API.
func (c *ClientSet) MaskThings() *maskthings.MaskThingsServiceAPIService {
	return maskthings.NewMaskThingsServiceAPIService()
}

// RefThings returns the client of the ref things API.
func (c *ClientSet) RefThings() *refthings.RefThingsServiceAPIService {
	return refthings.NewRefThingsServiceAPIService()
}

// ArmThings returns the client of the arm things API.
func (c *ClientSet) ArmThings() *armthings.ArmThingsServiceAPIService {
	return armthings.NewArmThingsServiceAPIService()
}

// BodyIDThings returns the client of the body id things API.
func (c *ClientSet) BodyIDThings() *bodyidthings.BodyIDThingsServiceAPIService {
	return bodyidthings.NewBodyIDThingsServiceAPIService()
}

func (c *ClientSet) ContentThings() *contentthings.ContentThingsServiceAPIService {
	return contentthings.NewContentThingsServiceAPIService()
}

func (c *ClientSet) SecretThings() *secretthings.SecretThingsServiceAPIService {
	return secretthings.NewSecretThingsServiceAPIService()
}

func (c *ClientSet) WrappedThings() *wrappedthings.WrappedThingsServiceAPIService {
	return wrappedthings.NewWrappedThingsServiceAPIService()
}

// BulkThings returns the client of the bulk things API.
func (c *ClientSet) BulkThings() *bulkthings.BulkThingsServiceAPIService {
	return bulkthings.NewBulkThingsServiceAPIService()
}

// APIError is an error with an HTTP status.
type APIError struct {
	StatusCode int
	Err        error
}

func (e *APIError) Error() string { return e.Err.Error() }

// NewAPIError returns err with the status of resp, or nil when err is nil.
func NewAPIError(resp *http.Response, err error) error {
	if err == nil {
		return nil
	}
	apiErr := &APIError{Err: err}
	if resp != nil {
		apiErr.StatusCode = resp.StatusCode
	}
	return apiErr
}

// IsNotFound reports whether err is a 404.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// Code returns the HTTP status of an API error, 0 for another error. The shared SDK check asks for it
// when a Create has an idempotency key.
func Code(err error) int {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}

func (c *ClientSet) HookThings() *hookthings.HookThingsServiceAPIService {
	return hookthings.NewHookThingsServiceAPIService()
}

func (c *ClientSet) HookDeleteThings() *hookdeletethings.HookDeleteThingsServiceAPIService {
	return hookdeletethings.NewHookDeleteThingsServiceAPIService()
}

func (c *ClientSet) KeyThings() *keythings.KeyThingsServiceAPIService {
	return keythings.NewKeyThingsServiceAPIService()
}

func (c *ClientSet) BatchThings() *batchthings.BatchThingsServiceAPIService {
	return batchthings.NewBatchThingsServiceAPIService()
}

func (c *ClientSet) ListThings() *listthings.ListThingsServiceAPIService {
	return listthings.NewListThingsServiceAPIService()
}

func (c *ClientSet) SettingThings() *settingthings.SettingThingsServiceAPIService {
	return settingthings.NewSettingThingsServiceAPIService()
}

func (c *ClientSet) ThingPolicies() *thingpolicies.ThingPoliciesServiceAPIService {
	return thingpolicies.NewThingPoliciesServiceAPIService()
}

func (c *ClientSet) ThingTags() *thingtags.ThingTagsServiceAPIService {
	return thingtags.NewThingTagsServiceAPIService()
}

func (c *ClientSet) OwnPathThings() *ownpaththings.OwnPathThingsServiceAPIService {
	return ownpaththings.NewOwnPathThingsServiceAPIService()
}

func (c *ClientSet) QueryIdThings() *queryidthings.QueryIdThingsServiceAPIService {
	return queryidthings.NewQueryIdThingsServiceAPIService()
}

func (c *ClientSet) QueryPatchThings() *querypatchthings.QueryPatchThingsServiceAPIService {
	return querypatchthings.NewQueryPatchThingsServiceAPIService()
}

func (c *ClientSet) DisableThings() *disablethings.DisableThingsServiceAPIService {
	return disablethings.NewDisableThingsServiceAPIService()
}

func (c *ClientSet) MemberThings() *memberthings.MemberThingsServiceAPIService {
	return memberthings.NewMemberThingsServiceAPIService()
}

func (c *ClientSet) MixedThings() *mixedthings.MixedThingsServiceAPIService {
	return mixedthings.NewMixedThingsServiceAPIService()
}

func (c *ClientSet) BoxedIdThings() *boxedidthings.BoxedIdThingsServiceAPIService {
	return boxedidthings.NewBoxedIdThingsServiceAPIService()
}
