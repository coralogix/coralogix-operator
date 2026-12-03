// Package thing_tags_service is a small stand-in for an SDK package that openapi-generator writes.
package thing_tags_service

import (
	"context"
	"errors"
	"net/http"
)

type GetThingTagsResponse struct {
	Tags []ThingTag `json:"tags"`
}

type UpdateThingTagsResponse struct {
	Tags []ThingTag `json:"tags"`
}

type ThingTag struct {
	Editable             bool   `json:"editable"`
	Id                   string `json:"id"`
	Name                 string `json:"name"`
	Order                int32  `json:"order"`
	AdditionalProperties map[string]interface{}
}

type UpdateThingTagsRequest struct {
	TagUpdates []ThingTagUpdate `json:"tagUpdates"`
}

type ThingTagUpdate struct {
	Id                   string `json:"id"`
	Name                 string `json:"name"`
	AdditionalProperties map[string]interface{}
}

var errFake = errors.New("the stand-in SDK sends no request")

type ThingTagsServiceAPIService struct{}

func NewThingTagsServiceAPIService() *ThingTagsServiceAPIService {
	return &ThingTagsServiceAPIService{}
}

type ApiThingTagsServiceGetThingTagsRequest struct {
	ctx context.Context
}

func (a *ThingTagsServiceAPIService) ThingTagsServiceGetThingTags(ctx context.Context) ApiThingTagsServiceGetThingTagsRequest {
	return ApiThingTagsServiceGetThingTagsRequest{ctx: ctx}
}

func (r ApiThingTagsServiceGetThingTagsRequest) Execute() (*GetThingTagsResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiThingTagsServiceUpdateThingTagsRequest struct {
	ctx  context.Context
	body *UpdateThingTagsRequest
}

func (a *ThingTagsServiceAPIService) ThingTagsServiceUpdateThingTags(ctx context.Context) ApiThingTagsServiceUpdateThingTagsRequest {
	return ApiThingTagsServiceUpdateThingTagsRequest{ctx: ctx}
}

func (r ApiThingTagsServiceUpdateThingTagsRequest) UpdateThingTagsRequest(updateThingTagsRequest UpdateThingTagsRequest) ApiThingTagsServiceUpdateThingTagsRequest {
	r.body = &updateThingTagsRequest
	return r
}

func (r ApiThingTagsServiceUpdateThingTagsRequest) Execute() (*UpdateThingTagsResponse, *http.Response, error) {
	return nil, nil, errFake
}
