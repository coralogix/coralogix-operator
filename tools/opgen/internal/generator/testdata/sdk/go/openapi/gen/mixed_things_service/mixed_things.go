// Package mixed_things_service is a small stand-in for an SDK package that openapi-generator writes.
package mixed_things_service

import (
	"context"
	"errors"
	"net/http"
)

type MixedThingKind string

const (
	MIXEDTHINGKIND_MIXED_THING_KIND_UNSPECIFIED MixedThingKind = "MIXED_THING_KIND_UNSPECIFIED"
	MIXEDTHINGKIND_MIXED_THING_KIND_ONE         MixedThingKind = "MIXED_THING_KIND_ONE"
	MIXEDTHINGKIND_MIXED_THING_KIND_TWO         MixedThingKind = "MIXED_THING_KIND_TWO"
)

type MixedThingLevel string

const (
	MIXEDTHINGLEVEL_MIXED_THING_LEVEL_UNSPECIFIED MixedThingLevel = "MIXED_THING_LEVEL_UNSPECIFIED"
	MIXEDTHINGLEVEL_MIXED_THING_LEVEL_LOW         MixedThingLevel = "MIXED_THING_LEVEL_LOW"
	MIXEDTHINGLEVEL_MIXED_THING_LEVEL_HIGH        MixedThingLevel = "MIXED_THING_LEVEL_HIGH"
)

type MixedThing struct {
	Id      string            `json:"id"`
	Name    string            `json:"name"`
	Note    *string           `json:"note,omitempty"`
	Enabled *bool             `json:"enabled,omitempty"`
	Kind    MixedThingKind    `json:"kind"`
	Target  *MixedThingTarget `json:"target,omitempty"`
	Entries []MixedThingEntry `json:"entries,omitempty"`
}

type MixedThingUpdate struct {
	Name    *string           `json:"name,omitempty"`
	Note    *string           `json:"note,omitempty"`
	Enabled *bool             `json:"enabled,omitempty"`
	Target  *MixedThingTarget `json:"target,omitempty"`
	Entries []MixedThingEntry `json:"entries,omitempty"`
}

type MixedThingEntry struct {
	Label  string            `json:"label"`
	Level  *MixedThingLevel  `json:"level,omitempty"`
	Target *MixedThingTarget `json:"target,omitempty"`
}

type MixedThingTarget struct {
	Some   *MixedThingSome   `json:"some,omitempty"`
	Prefix *MixedThingPrefix `json:"prefix,omitempty"`
}

type MixedThingSome struct {
	Ids []string `json:"ids"`
}

type MixedThingPrefix struct {
	Value string `json:"value"`
}

type CreateMixedThingRequest struct {
	Thing MixedThing `json:"thing"`
}

var errFake = errors.New("the stand-in SDK sends no request")

type MixedThingsServiceAPIService struct{}

func NewMixedThingsServiceAPIService() *MixedThingsServiceAPIService {
	return &MixedThingsServiceAPIService{}
}

type ApiMixedThingsServiceCreateMixedThingRequest struct {
	ctx  context.Context
	body *CreateMixedThingRequest
}

func (a *MixedThingsServiceAPIService) MixedThingsServiceCreateMixedThing(ctx context.Context) ApiMixedThingsServiceCreateMixedThingRequest {
	return ApiMixedThingsServiceCreateMixedThingRequest{ctx: ctx}
}

func (r ApiMixedThingsServiceCreateMixedThingRequest) CreateMixedThingRequest(createMixedThingRequest CreateMixedThingRequest) ApiMixedThingsServiceCreateMixedThingRequest {
	r.body = &createMixedThingRequest
	return r
}

func (r ApiMixedThingsServiceCreateMixedThingRequest) Execute() (*MixedThing, *http.Response, error) {
	return nil, nil, errFake
}

type ApiMixedThingsServiceGetMixedThingRequest struct {
	ctx context.Context
	id  string
}

func (a *MixedThingsServiceAPIService) MixedThingsServiceGetMixedThing(ctx context.Context, id string) ApiMixedThingsServiceGetMixedThingRequest {
	return ApiMixedThingsServiceGetMixedThingRequest{ctx: ctx, id: id}
}

func (r ApiMixedThingsServiceGetMixedThingRequest) Execute() (*MixedThing, *http.Response, error) {
	return nil, nil, errFake
}

type ApiMixedThingsServiceUpdateMixedThingRequest struct {
	ctx        context.Context
	id         string
	body       *MixedThingUpdate
	updateMask *string
}

func (a *MixedThingsServiceAPIService) MixedThingsServiceUpdateMixedThing(ctx context.Context, id string) ApiMixedThingsServiceUpdateMixedThingRequest {
	return ApiMixedThingsServiceUpdateMixedThingRequest{ctx: ctx, id: id}
}

func (r ApiMixedThingsServiceUpdateMixedThingRequest) MixedThingUpdate(mixedThingUpdate MixedThingUpdate) ApiMixedThingsServiceUpdateMixedThingRequest {
	r.body = &mixedThingUpdate
	return r
}

func (r ApiMixedThingsServiceUpdateMixedThingRequest) UpdateMask(updateMask string) ApiMixedThingsServiceUpdateMixedThingRequest {
	r.updateMask = &updateMask
	return r
}

func (r ApiMixedThingsServiceUpdateMixedThingRequest) Execute() (*MixedThing, *http.Response, error) {
	return nil, nil, errFake
}

type ApiMixedThingsServiceDeleteMixedThingRequest struct {
	ctx context.Context
	id  string
}

func (a *MixedThingsServiceAPIService) MixedThingsServiceDeleteMixedThing(ctx context.Context, id string) ApiMixedThingsServiceDeleteMixedThingRequest {
	return ApiMixedThingsServiceDeleteMixedThingRequest{ctx: ctx, id: id}
}

func (r ApiMixedThingsServiceDeleteMixedThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}
