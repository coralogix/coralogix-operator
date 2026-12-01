// Package disable_things_service is a small stand-in for an SDK package that openapi-generator writes.
package disable_things_service

import (
	"context"
	"errors"
	"net/http"
)

type DisableThingBucket struct {
	Name   *string `json:"name,omitempty"`
	Region *string `json:"region,omitempty"`
}

type DisableThingEndpoint struct {
	Url *string `json:"url,omitempty"`
}

type DisableThing struct {
	Bucket   *DisableThingBucket   `json:"bucket,omitempty"`
	Endpoint *DisableThingEndpoint `json:"endpoint,omitempty"`
	Limit    *int64                `json:"limit,omitempty"`
	Disabled *bool                 `json:"disabled,omitempty"`
}

type ConfigureDisableThingRequest struct {
	Bucket   *DisableThingBucket   `json:"bucket,omitempty"`
	Endpoint *DisableThingEndpoint `json:"endpoint,omitempty"`
	Limit    *int64                `json:"limit,omitempty"`
}

type UpdateDisableThingRequest struct {
	Bucket   *DisableThingBucket   `json:"bucket,omitempty"`
	Endpoint *DisableThingEndpoint `json:"endpoint,omitempty"`
	Days     *int64                `json:"days,omitempty"`
}

type GetDisableThingResponse struct {
	Thing *DisableThing `json:"thing,omitempty"`
}

var errFake = errors.New("the stand-in SDK sends no request")

type DisableThingsServiceAPIService struct{}

func NewDisableThingsServiceAPIService() *DisableThingsServiceAPIService {
	return &DisableThingsServiceAPIService{}
}

type ApiDisableThingsServiceConfigureDisableThingRequest struct {
	ctx  context.Context
	body *ConfigureDisableThingRequest
}

func (a *DisableThingsServiceAPIService) DisableThingsServiceConfigureDisableThing(ctx context.Context) ApiDisableThingsServiceConfigureDisableThingRequest {
	return ApiDisableThingsServiceConfigureDisableThingRequest{ctx: ctx}
}

func (r ApiDisableThingsServiceConfigureDisableThingRequest) ConfigureDisableThingRequest(configureDisableThingRequest ConfigureDisableThingRequest) ApiDisableThingsServiceConfigureDisableThingRequest {
	r.body = &configureDisableThingRequest
	return r
}

func (r ApiDisableThingsServiceConfigureDisableThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}

type ApiDisableThingsServiceGetDisableThingRequest struct {
	ctx context.Context
}

func (a *DisableThingsServiceAPIService) DisableThingsServiceGetDisableThing(ctx context.Context) ApiDisableThingsServiceGetDisableThingRequest {
	return ApiDisableThingsServiceGetDisableThingRequest{ctx: ctx}
}

func (r ApiDisableThingsServiceGetDisableThingRequest) Execute() (*GetDisableThingResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiDisableThingsServiceUpdateDisableThingRequest struct {
	ctx  context.Context
	body *UpdateDisableThingRequest
}

func (a *DisableThingsServiceAPIService) DisableThingsServiceUpdateDisableThing(ctx context.Context) ApiDisableThingsServiceUpdateDisableThingRequest {
	return ApiDisableThingsServiceUpdateDisableThingRequest{ctx: ctx}
}

func (r ApiDisableThingsServiceUpdateDisableThingRequest) UpdateDisableThingRequest(updateDisableThingRequest UpdateDisableThingRequest) ApiDisableThingsServiceUpdateDisableThingRequest {
	r.body = &updateDisableThingRequest
	return r
}

func (r ApiDisableThingsServiceUpdateDisableThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}

type ApiDisableThingsServiceSwitchOffDisableThingRequest struct {
	ctx context.Context
}

func (a *DisableThingsServiceAPIService) DisableThingsServiceSwitchOffDisableThing(ctx context.Context) ApiDisableThingsServiceSwitchOffDisableThingRequest {
	return ApiDisableThingsServiceSwitchOffDisableThingRequest{ctx: ctx}
}

func (r ApiDisableThingsServiceSwitchOffDisableThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return nil, nil, errFake
}
