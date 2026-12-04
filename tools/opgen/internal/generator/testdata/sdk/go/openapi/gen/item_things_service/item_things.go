// Package item_things_service is a small stand-in for an SDK package that openapi-generator writes.
package item_things_service

import (
	"context"
	"errors"
	"net/http"
)

type ItemThingMode string

const (
	ITEMTHINGMODE_ITEM_THING_MODE_UNSPECIFIED ItemThingMode = "ITEM_THING_MODE_UNSPECIFIED"
	ITEMTHINGMODE_ITEM_THING_MODE_LOW         ItemThingMode = "ITEM_THING_MODE_LOW"
	ITEMTHINGMODE_ITEM_THING_MODE_HIGH        ItemThingMode = "ITEM_THING_MODE_HIGH"
)

type ItemThingPriority string

const (
	ITEMTHINGPRIORITY_ITEM_THING_PRIORITY_UNSPECIFIED ItemThingPriority = "ITEM_THING_PRIORITY_UNSPECIFIED"
	ITEMTHINGPRIORITY_ITEM_THING_PRIORITY_LOW         ItemThingPriority = "ITEM_THING_PRIORITY_LOW"
	ITEMTHINGPRIORITY_ITEM_THING_PRIORITY_HIGH        ItemThingPriority = "ITEM_THING_PRIORITY_HIGH"
)

type ItemThingTarget struct {
	Some   *ItemThingSome   `json:"some,omitempty"`
	Prefix *ItemThingPrefix `json:"prefix,omitempty"`
}

type ItemThingSome struct {
	Ids []string `json:"ids"`
}

type ItemThingPrefix struct {
	Value string `json:"value"`
}

type ItemThingTrigger struct {
	After *ItemThingAfter `json:"after,omitempty"`
	Every *ItemThingEvery `json:"every,omitempty"`
}

type ItemThingAfter struct {
	Seconds int32 `json:"seconds"`
}

type ItemThingEvery struct {
	Value string `json:"value"`
}

type ItemThing struct {
	Mode   *ItemThingMode   `json:"mode,omitempty"`
	Target *ItemThingTarget `json:"target,omitempty"`
	Id     string           `json:"id"`
	Name   string           `json:"name"`
	Items  []ItemThingItem  `json:"items,omitempty"`
}

type ItemThingItem struct {
	Priority *ItemThingPriority `json:"priority,omitempty"`
	Trigger  *ItemThingTrigger  `json:"trigger,omitempty"`
	Id       string             `json:"id"`
	Label    ItemThingLabel     `json:"label"`
	Note     *string            `json:"note,omitempty"`
}

type ItemThingLabel struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type CreateItemThingItem struct {
	Priority *ItemThingPriority `json:"priority,omitempty"`
	Trigger  *ItemThingTrigger  `json:"trigger,omitempty"`
	Label    ItemThingLabel     `json:"label"`
	Note     *string            `json:"note,omitempty"`
}

type UpdateItemThingItem struct {
	Priority *ItemThingPriority `json:"priority,omitempty"`
	Trigger  *ItemThingTrigger  `json:"trigger,omitempty"`
	Id       *string            `json:"id,omitempty"`
	Label    ItemThingLabel     `json:"label"`
	Note     *string            `json:"note,omitempty"`
}

type CreateItemThingRequest struct {
	Mode   *ItemThingMode        `json:"mode,omitempty"`
	Target *ItemThingTarget      `json:"target,omitempty"`
	Name   string                `json:"name"`
	Items  []CreateItemThingItem `json:"items,omitempty"`
}

type UpdateItemThingRequest struct {
	Mode   *ItemThingMode        `json:"mode,omitempty"`
	Target *ItemThingTarget      `json:"target,omitempty"`
	Name   *string               `json:"name,omitempty"`
	Items  []UpdateItemThingItem `json:"items,omitempty"`
}

var errFake = errors.New("the stand-in SDK sends no request")

type ItemThingsServiceAPIService struct{}

func NewItemThingsServiceAPIService() *ItemThingsServiceAPIService {
	return &ItemThingsServiceAPIService{}
}

type ApiItemThingsServiceCreateItemThingRequest struct {
	ctx  context.Context
	body *CreateItemThingRequest
}

func (a *ItemThingsServiceAPIService) ItemThingsServiceCreateItemThing(ctx context.Context) ApiItemThingsServiceCreateItemThingRequest {
	return ApiItemThingsServiceCreateItemThingRequest{ctx: ctx}
}

func (r ApiItemThingsServiceCreateItemThingRequest) CreateItemThingRequest(createItemThingRequest CreateItemThingRequest) ApiItemThingsServiceCreateItemThingRequest {
	r.body = &createItemThingRequest
	return r
}

func (r ApiItemThingsServiceCreateItemThingRequest) Execute() (*ItemThing, *http.Response, error) {
	return nil, nil, errFake
}

type ApiItemThingsServiceGetItemThingRequest struct {
	ctx context.Context
	id  string
}

func (a *ItemThingsServiceAPIService) ItemThingsServiceGetItemThing(ctx context.Context, id string) ApiItemThingsServiceGetItemThingRequest {
	return ApiItemThingsServiceGetItemThingRequest{ctx: ctx, id: id}
}

func (r ApiItemThingsServiceGetItemThingRequest) Execute() (*ItemThing, *http.Response, error) {
	return nil, nil, errFake
}

type ApiItemThingsServiceUpdateItemThingRequest struct {
	ctx        context.Context
	id         string
	body       *UpdateItemThingRequest
	updateMask *string
}

func (a *ItemThingsServiceAPIService) ItemThingsServiceUpdateItemThing(ctx context.Context, id string) ApiItemThingsServiceUpdateItemThingRequest {
	return ApiItemThingsServiceUpdateItemThingRequest{ctx: ctx, id: id}
}

func (r ApiItemThingsServiceUpdateItemThingRequest) UpdateItemThingRequest(updateItemThingRequest UpdateItemThingRequest) ApiItemThingsServiceUpdateItemThingRequest {
	r.body = &updateItemThingRequest
	return r
}

func (r ApiItemThingsServiceUpdateItemThingRequest) UpdateMask(updateMask string) ApiItemThingsServiceUpdateItemThingRequest {
	r.updateMask = &updateMask
	return r
}

func (r ApiItemThingsServiceUpdateItemThingRequest) Execute() (*ItemThing, *http.Response, error) {
	return nil, nil, errFake
}

type ApiItemThingsServiceDeleteItemThingRequest struct {
	ctx context.Context
	id  string
}

func (a *ItemThingsServiceAPIService) ItemThingsServiceDeleteItemThing(ctx context.Context, id string) ApiItemThingsServiceDeleteItemThingRequest {
	return ApiItemThingsServiceDeleteItemThingRequest{ctx: ctx, id: id}
}

func (r ApiItemThingsServiceDeleteItemThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}
