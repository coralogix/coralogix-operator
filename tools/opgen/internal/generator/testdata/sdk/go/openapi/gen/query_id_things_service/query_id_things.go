// Package query_id_things_service is a small stand-in for an SDK package that openapi-generator writes.
package query_id_things_service

import (
	"context"
	"errors"
	"net/http"
)

type QueryIdEntry struct {
	Address *string `json:"address,omitempty"`
	Label   *string `json:"label,omitempty"`
}

type QueryIdThingLevel string

const (
	QUERYIDTHINGLEVEL_QUERY_ID_THING_LEVEL_UNSPECIFIED QueryIdThingLevel = "QUERY_ID_THING_LEVEL_UNSPECIFIED"
	QUERYIDTHINGLEVEL_QUERY_ID_THING_LEVEL_LOW         QueryIdThingLevel = "QUERY_ID_THING_LEVEL_LOW"
	QUERYIDTHINGLEVEL_QUERY_ID_THING_LEVEL_HIGH        QueryIdThingLevel = "QUERY_ID_THING_LEVEL_HIGH"
)

type QueryIdThing struct {
	Id      *string                 `json:"id,omitempty"`
	Name    *string                 `json:"name,omitempty"`
	Entries map[string]QueryIdEntry `json:"entries,omitempty"`
	Level   *QueryIdThingLevel      `json:"level,omitempty"`
}

type CreateQueryIdThingRequest struct {
	Name    *string            `json:"name,omitempty"`
	Entries []QueryIdEntry     `json:"entries,omitempty"`
	Level   *QueryIdThingLevel `json:"level,omitempty"`
}

type ReplaceQueryIdThingRequest struct {
	Id      *string            `json:"id,omitempty"`
	Name    *string            `json:"name,omitempty"`
	Entries []QueryIdEntry     `json:"entries,omitempty"`
	Level   *QueryIdThingLevel `json:"level,omitempty"`
}

type GetQueryIdThingResponse struct {
	Thing *QueryIdThing `json:"thing,omitempty"`
}

type CreateQueryIdThingResponse struct {
	Thing *QueryIdThing `json:"thing,omitempty"`
}

type ReplaceQueryIdThingResponse struct {
	Thing *QueryIdThing `json:"thing,omitempty"`
}

var errFake = errors.New("the stand-in SDK sends no request")

type QueryIdThingsServiceAPIService struct{}

func NewQueryIdThingsServiceAPIService() *QueryIdThingsServiceAPIService {
	return &QueryIdThingsServiceAPIService{}
}

type ApiQueryIdThingsServiceCreateQueryIdThingRequest struct {
	ctx  context.Context
	body *CreateQueryIdThingRequest
}

func (a *QueryIdThingsServiceAPIService) QueryIdThingsServiceCreateQueryIdThing(ctx context.Context) ApiQueryIdThingsServiceCreateQueryIdThingRequest {
	return ApiQueryIdThingsServiceCreateQueryIdThingRequest{ctx: ctx}
}

func (r ApiQueryIdThingsServiceCreateQueryIdThingRequest) CreateQueryIdThingRequest(createQueryIdThingRequest CreateQueryIdThingRequest) ApiQueryIdThingsServiceCreateQueryIdThingRequest {
	r.body = &createQueryIdThingRequest
	return r
}

func (r ApiQueryIdThingsServiceCreateQueryIdThingRequest) Execute() (*CreateQueryIdThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiQueryIdThingsServiceGetQueryIdThingRequest struct {
	ctx context.Context
	id  *string
}

func (a *QueryIdThingsServiceAPIService) QueryIdThingsServiceGetQueryIdThing(ctx context.Context) ApiQueryIdThingsServiceGetQueryIdThingRequest {
	return ApiQueryIdThingsServiceGetQueryIdThingRequest{ctx: ctx}
}

func (r ApiQueryIdThingsServiceGetQueryIdThingRequest) Id(id string) ApiQueryIdThingsServiceGetQueryIdThingRequest {
	r.id = &id
	return r
}

func (r ApiQueryIdThingsServiceGetQueryIdThingRequest) Execute() (*GetQueryIdThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiQueryIdThingsServiceReplaceQueryIdThingRequest struct {
	ctx  context.Context
	body *ReplaceQueryIdThingRequest
}

func (a *QueryIdThingsServiceAPIService) QueryIdThingsServiceReplaceQueryIdThing(ctx context.Context) ApiQueryIdThingsServiceReplaceQueryIdThingRequest {
	return ApiQueryIdThingsServiceReplaceQueryIdThingRequest{ctx: ctx}
}

func (r ApiQueryIdThingsServiceReplaceQueryIdThingRequest) ReplaceQueryIdThingRequest(replaceQueryIdThingRequest ReplaceQueryIdThingRequest) ApiQueryIdThingsServiceReplaceQueryIdThingRequest {
	r.body = &replaceQueryIdThingRequest
	return r
}

func (r ApiQueryIdThingsServiceReplaceQueryIdThingRequest) Execute() (*ReplaceQueryIdThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiQueryIdThingsServiceDeleteQueryIdThingRequest struct {
	ctx context.Context
	id  *string
}

func (a *QueryIdThingsServiceAPIService) QueryIdThingsServiceDeleteQueryIdThing(ctx context.Context) ApiQueryIdThingsServiceDeleteQueryIdThingRequest {
	return ApiQueryIdThingsServiceDeleteQueryIdThingRequest{ctx: ctx}
}

func (r ApiQueryIdThingsServiceDeleteQueryIdThingRequest) Id(id string) ApiQueryIdThingsServiceDeleteQueryIdThingRequest {
	r.id = &id
	return r
}

func (r ApiQueryIdThingsServiceDeleteQueryIdThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}
