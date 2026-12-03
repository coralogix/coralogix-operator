// Package boxed_id_things_service is a small stand-in for an SDK package that openapi-generator writes.
package boxed_id_things_service

import (
	"context"
	"errors"
	"net/http"
)

type BoxedId struct {
	Id *int64 `json:"id,omitempty"`
}

type BoxedIdThing struct {
	ThingId BoxedId `json:"thingId"`
	Name    string  `json:"name"`
}

type CreateBoxedIdThingResponse struct {
	ThingId BoxedId `json:"thingId"`
}

type CreateBoxedIdThingRequest struct {
	Name      string  `json:"name"`
	RequestId *string `json:"requestId,omitempty"`
}

type UpdateBoxedIdThingRequest struct {
	Name *string `json:"name,omitempty"`
}

var errFake = errors.New("the stand-in SDK sends no request")

type BoxedIdThingsServiceAPIService struct{}

func NewBoxedIdThingsServiceAPIService() *BoxedIdThingsServiceAPIService {
	return &BoxedIdThingsServiceAPIService{}
}

type ApiBoxedIdThingsServiceCreateBoxedIdThingRequest struct {
	body *CreateBoxedIdThingRequest
}

func (a *BoxedIdThingsServiceAPIService) BoxedIdThingsServiceCreateBoxedIdThing(ctx context.Context) ApiBoxedIdThingsServiceCreateBoxedIdThingRequest {
	return ApiBoxedIdThingsServiceCreateBoxedIdThingRequest{}
}

func (r ApiBoxedIdThingsServiceCreateBoxedIdThingRequest) CreateBoxedIdThingRequest(createBoxedIdThingRequest CreateBoxedIdThingRequest) ApiBoxedIdThingsServiceCreateBoxedIdThingRequest {
	r.body = &createBoxedIdThingRequest
	return r
}

func (r ApiBoxedIdThingsServiceCreateBoxedIdThingRequest) Execute() (*CreateBoxedIdThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiBoxedIdThingsServiceGetBoxedIdThingRequest struct{}

func (a *BoxedIdThingsServiceAPIService) BoxedIdThingsServiceGetBoxedIdThing(ctx context.Context, thingId int64) ApiBoxedIdThingsServiceGetBoxedIdThingRequest {
	return ApiBoxedIdThingsServiceGetBoxedIdThingRequest{}
}

func (r ApiBoxedIdThingsServiceGetBoxedIdThingRequest) Execute() (*BoxedIdThing, *http.Response, error) {
	return nil, nil, errFake
}

type ApiBoxedIdThingsServiceUpdateBoxedIdThingRequest struct {
	body *UpdateBoxedIdThingRequest
}

func (a *BoxedIdThingsServiceAPIService) BoxedIdThingsServiceUpdateBoxedIdThing(ctx context.Context, thingId int64) ApiBoxedIdThingsServiceUpdateBoxedIdThingRequest {
	return ApiBoxedIdThingsServiceUpdateBoxedIdThingRequest{}
}

func (r ApiBoxedIdThingsServiceUpdateBoxedIdThingRequest) UpdateBoxedIdThingRequest(updateBoxedIdThingRequest UpdateBoxedIdThingRequest) ApiBoxedIdThingsServiceUpdateBoxedIdThingRequest {
	r.body = &updateBoxedIdThingRequest
	return r
}

func (r ApiBoxedIdThingsServiceUpdateBoxedIdThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}

type ApiBoxedIdThingsServiceDeleteBoxedIdThingRequest struct{}

func (a *BoxedIdThingsServiceAPIService) BoxedIdThingsServiceDeleteBoxedIdThing(ctx context.Context, thingId int64) ApiBoxedIdThingsServiceDeleteBoxedIdThingRequest {
	return ApiBoxedIdThingsServiceDeleteBoxedIdThingRequest{}
}

func (r ApiBoxedIdThingsServiceDeleteBoxedIdThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}
