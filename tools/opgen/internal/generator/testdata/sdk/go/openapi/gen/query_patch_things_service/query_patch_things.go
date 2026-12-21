// Package query_patch_things_service is a small stand-in for an SDK package that openapi-generator writes.
package query_patch_things_service

import (
	"context"
	"errors"
	"net/http"
)

type QueryPatchThing struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	Enabled *bool   `json:"enabled,omitempty"`
}

type CreateQueryPatchThingRequest struct {
	Name    *string `json:"name,omitempty"`
	Enabled *bool   `json:"enabled,omitempty"`
}

type QueryPatchThingUpdate struct {
	Name    *string `json:"name,omitempty"`
	Enabled *bool   `json:"enabled,omitempty"`
}

type GetQueryPatchThingResponse struct {
	Thing *QueryPatchThing `json:"thing,omitempty"`
}

type CreateQueryPatchThingResponse struct {
	Thing *QueryPatchThing `json:"thing,omitempty"`
}

type UpdateQueryPatchThingResponse struct {
	Thing *QueryPatchThing `json:"thing,omitempty"`
}

var errFake = errors.New("the stand-in SDK sends no request")

type QueryPatchThingsServiceAPIService struct{}

func NewQueryPatchThingsServiceAPIService() *QueryPatchThingsServiceAPIService {
	return &QueryPatchThingsServiceAPIService{}
}

type ApiQueryPatchThingsServiceCreateQueryPatchThingRequest struct {
	ctx  context.Context
	body *CreateQueryPatchThingRequest
}

func (a *QueryPatchThingsServiceAPIService) QueryPatchThingsServiceCreateQueryPatchThing(ctx context.Context) ApiQueryPatchThingsServiceCreateQueryPatchThingRequest {
	return ApiQueryPatchThingsServiceCreateQueryPatchThingRequest{ctx: ctx}
}

func (r ApiQueryPatchThingsServiceCreateQueryPatchThingRequest) CreateQueryPatchThingRequest(createQueryPatchThingRequest CreateQueryPatchThingRequest) ApiQueryPatchThingsServiceCreateQueryPatchThingRequest {
	r.body = &createQueryPatchThingRequest
	return r
}

func (r ApiQueryPatchThingsServiceCreateQueryPatchThingRequest) Execute() (*CreateQueryPatchThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiQueryPatchThingsServiceGetQueryPatchThingRequest struct {
	ctx context.Context
	id  *string
}

func (a *QueryPatchThingsServiceAPIService) QueryPatchThingsServiceGetQueryPatchThing(ctx context.Context) ApiQueryPatchThingsServiceGetQueryPatchThingRequest {
	return ApiQueryPatchThingsServiceGetQueryPatchThingRequest{ctx: ctx}
}

func (r ApiQueryPatchThingsServiceGetQueryPatchThingRequest) Id(id string) ApiQueryPatchThingsServiceGetQueryPatchThingRequest {
	r.id = &id
	return r
}

func (r ApiQueryPatchThingsServiceGetQueryPatchThingRequest) Execute() (*GetQueryPatchThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest struct {
	ctx        context.Context
	body       *QueryPatchThingUpdate
	updateMask *string
	id         *string
}

func (a *QueryPatchThingsServiceAPIService) QueryPatchThingsServiceUpdateQueryPatchThing(ctx context.Context) ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest {
	return ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest{ctx: ctx}
}

func (r ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest) QueryPatchThingUpdate(queryPatchThingUpdate QueryPatchThingUpdate) ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest {
	r.body = &queryPatchThingUpdate
	return r
}

func (r ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest) UpdateMask(updateMask string) ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest {
	r.updateMask = &updateMask
	return r
}

func (r ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest) Id(id string) ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest {
	r.id = &id
	return r
}

func (r ApiQueryPatchThingsServiceUpdateQueryPatchThingRequest) Execute() (*UpdateQueryPatchThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiQueryPatchThingsServiceDeleteQueryPatchThingRequest struct {
	ctx context.Context
	id  *string
}

func (a *QueryPatchThingsServiceAPIService) QueryPatchThingsServiceDeleteQueryPatchThing(ctx context.Context) ApiQueryPatchThingsServiceDeleteQueryPatchThingRequest {
	return ApiQueryPatchThingsServiceDeleteQueryPatchThingRequest{ctx: ctx}
}

func (r ApiQueryPatchThingsServiceDeleteQueryPatchThingRequest) Id(id string) ApiQueryPatchThingsServiceDeleteQueryPatchThingRequest {
	r.id = &id
	return r
}

func (r ApiQueryPatchThingsServiceDeleteQueryPatchThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}
