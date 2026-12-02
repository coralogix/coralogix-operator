// Package bulk_things_service is a small stand-in for an SDK package that openapi-generator writes.
// Its API creates, replaces, and deletes many things in one call.
package bulk_things_service

import (
	"context"
	"errors"
	"net/http"
)

type BulkThing struct {
	Id   *string `json:"id,omitempty"`
	Name string  `json:"name"`
}

type ThingToCreate struct {
	Name      string  `json:"name"`
	Kind      string  `json:"kind"`
	RequestId *string `json:"requestId,omitempty"`
}

type ThingToReplace struct {
	Id   *string `json:"id,omitempty"`
	Name string  `json:"name"`
	Kind string  `json:"kind"`
}

type FailedToCreateThing struct {
	Index  int32  `json:"index"`
	Reason string `json:"reason"`
}

type FailedToReplaceThing struct {
	Id     *string `json:"id,omitempty"`
	Reason *string `json:"reason,omitempty"`
}

type BulkCreateThingsRequest struct {
	ThingsToCreate []ThingToCreate `json:"thingsToCreate"`
}

type BulkCreateThingsResponse struct {
	Things         []BulkThing           `json:"things,omitempty"`
	FailedToCreate []FailedToCreateThing `json:"failedToCreate,omitempty"`
}

type BulkReplaceThingsRequest struct {
	ThingsToReplace []ThingToReplace `json:"thingsToReplace,omitempty"`
}

type BulkReplaceThingsResponse struct {
	Things          []BulkThing            `json:"things,omitempty"`
	FailedToReplace []FailedToReplaceThing `json:"failedToReplace,omitempty"`
	NotFoundIds     []string               `json:"notFoundIds,omitempty"`
	SkippedIds      []string               `json:"skippedIds,omitempty"`
}

type BulkDeleteThingsRequest struct {
	Ids []string `json:"ids,omitempty"`
}

type BulkDeleteThingsResponse struct {
	DeletedIds  []string `json:"deletedIds,omitempty"`
	NotFoundIds []string `json:"notFoundIds,omitempty"`
}

type GetBulkThingResponse struct {
	Thing BulkThing `json:"thing"`
}

var errFake = errors.New("the stand-in SDK sends no request")

type BulkThingsServiceAPIService struct{}

func NewBulkThingsServiceAPIService() *BulkThingsServiceAPIService {
	return &BulkThingsServiceAPIService{}
}

type ApiBulkThingsServiceBulkCreateThingsRequest struct {
	ctx  context.Context
	body *BulkCreateThingsRequest
}

func (a *BulkThingsServiceAPIService) BulkThingsServiceBulkCreateThings(ctx context.Context) ApiBulkThingsServiceBulkCreateThingsRequest {
	return ApiBulkThingsServiceBulkCreateThingsRequest{ctx: ctx}
}

func (r ApiBulkThingsServiceBulkCreateThingsRequest) BulkCreateThingsRequest(bulkCreateThingsRequest BulkCreateThingsRequest) ApiBulkThingsServiceBulkCreateThingsRequest {
	r.body = &bulkCreateThingsRequest
	return r
}

func (r ApiBulkThingsServiceBulkCreateThingsRequest) Execute() (*BulkCreateThingsResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiBulkThingsServiceBulkReplaceThingsRequest struct {
	ctx  context.Context
	body *BulkReplaceThingsRequest
}

func (a *BulkThingsServiceAPIService) BulkThingsServiceBulkReplaceThings(ctx context.Context) ApiBulkThingsServiceBulkReplaceThingsRequest {
	return ApiBulkThingsServiceBulkReplaceThingsRequest{ctx: ctx}
}

func (r ApiBulkThingsServiceBulkReplaceThingsRequest) BulkReplaceThingsRequest(bulkReplaceThingsRequest BulkReplaceThingsRequest) ApiBulkThingsServiceBulkReplaceThingsRequest {
	r.body = &bulkReplaceThingsRequest
	return r
}

func (r ApiBulkThingsServiceBulkReplaceThingsRequest) Execute() (*BulkReplaceThingsResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiBulkThingsServiceBulkDeleteThingsRequest struct {
	ctx  context.Context
	body *BulkDeleteThingsRequest
}

func (a *BulkThingsServiceAPIService) BulkThingsServiceBulkDeleteThings(ctx context.Context) ApiBulkThingsServiceBulkDeleteThingsRequest {
	return ApiBulkThingsServiceBulkDeleteThingsRequest{ctx: ctx}
}

func (r ApiBulkThingsServiceBulkDeleteThingsRequest) BulkDeleteThingsRequest(bulkDeleteThingsRequest BulkDeleteThingsRequest) ApiBulkThingsServiceBulkDeleteThingsRequest {
	r.body = &bulkDeleteThingsRequest
	return r
}

func (r ApiBulkThingsServiceBulkDeleteThingsRequest) Execute() (*BulkDeleteThingsResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiBulkThingsServiceGetBulkThingRequest struct {
	ctx context.Context
	id  string
}

func (a *BulkThingsServiceAPIService) BulkThingsServiceGetBulkThing(ctx context.Context, id string) ApiBulkThingsServiceGetBulkThingRequest {
	return ApiBulkThingsServiceGetBulkThingRequest{ctx: ctx, id: id}
}

func (r ApiBulkThingsServiceGetBulkThingRequest) Execute() (*GetBulkThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiBulkThingsServiceDeleteBulkThingRequest struct {
	ctx context.Context
	id  string
}

func (a *BulkThingsServiceAPIService) BulkThingsServiceDeleteBulkThing(ctx context.Context, id string) ApiBulkThingsServiceDeleteBulkThingRequest {
	return ApiBulkThingsServiceDeleteBulkThingRequest{ctx: ctx, id: id}
}

func (r ApiBulkThingsServiceDeleteBulkThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}
