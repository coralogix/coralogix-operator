// Package thing_tags_service is a small stand-in for an SDK package that openapi-generator writes.
package thing_tags_service

import (
	"context"
	"errors"
	"net/http"
)

type GetThingTagsResponse struct {
	Notes []string   `json:"notes,omitempty"`
	Title *string    `json:"title,omitempty"`
	Tags  []ThingTag `json:"tags"`
}

type UpdateThingTagsResponse struct {
	Notes []string   `json:"notes,omitempty"`
	Title *string    `json:"title,omitempty"`
	Tags  []ThingTag `json:"tags"`
}

type ThingTagColor string

const (
	THINGTAGCOLOR_THING_TAG_COLOR_UNSPECIFIED ThingTagColor = "THING_TAG_COLOR_UNSPECIFIED"
	THINGTAGCOLOR_THING_TAG_COLOR_RED         ThingTagColor = "THING_TAG_COLOR_RED"
	THINGTAGCOLOR_THING_TAG_COLOR_BLUE        ThingTagColor = "THING_TAG_COLOR_BLUE"
)

type ThingTagLabels struct {
	Values []string `json:"values"`
}

type ThingTagPrefix struct {
	Value string `json:"value"`
}

type ThingTag struct {
	Color                *ThingTagColor  `json:"color,omitempty"`
	Labels               *ThingTagLabels `json:"labels,omitempty"`
	Prefix               *ThingTagPrefix `json:"prefix,omitempty"`
	Editable             bool            `json:"editable"`
	Id                   string          `json:"id"`
	Name                 string          `json:"name"`
	Order                int32           `json:"order"`
	AdditionalProperties map[string]interface{}
}

type UpdateThingTagsRequest struct {
	Notes      []string         `json:"notes,omitempty"`
	Title      *string          `json:"title,omitempty"`
	TagUpdates []ThingTagUpdate `json:"tagUpdates"`
}

type ThingTagUpdate struct {
	Color                *ThingTagColor  `json:"color,omitempty"`
	Labels               *ThingTagLabels `json:"labels,omitempty"`
	Prefix               *ThingTagPrefix `json:"prefix,omitempty"`
	Id                   string          `json:"id"`
	Name                 string          `json:"name"`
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
	ctx          context.Context
	body         *UpdateThingTagsRequest
	validateOnly *bool
}

func (a *ThingTagsServiceAPIService) ThingTagsServiceUpdateThingTags(ctx context.Context) ApiThingTagsServiceUpdateThingTagsRequest {
	return ApiThingTagsServiceUpdateThingTagsRequest{ctx: ctx}
}

func (r ApiThingTagsServiceUpdateThingTagsRequest) UpdateThingTagsRequest(updateThingTagsRequest UpdateThingTagsRequest) ApiThingTagsServiceUpdateThingTagsRequest {
	r.body = &updateThingTagsRequest
	return r
}

func (r ApiThingTagsServiceUpdateThingTagsRequest) ValidateOnly(validateOnly bool) ApiThingTagsServiceUpdateThingTagsRequest {
	r.validateOnly = &validateOnly
	return r
}

func (r ApiThingTagsServiceUpdateThingTagsRequest) Execute() (*UpdateThingTagsResponse, *http.Response, error) {
	return nil, nil, errFake
}
