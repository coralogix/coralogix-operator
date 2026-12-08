// Package validate_things_service is a small stand-in for an SDK package that openapi-generator
// writes. Unlike the other stand-ins, a service made with NewValidateThingsServiceAPIServiceAt sends
// real HTTP requests, so a test can check what the validation webhook sends.
package validate_things_service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

type ValidateThing struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type CreateValidateThingRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type UpdateValidateThingRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

var errFake = errors.New("the stand-in SDK sends no request")

// GenericOpenAPIError is the error of an answer that is not 2xx, as openapi-generator writes it.
type GenericOpenAPIError struct {
	body  []byte
	error string
}

func (e GenericOpenAPIError) Error() string { return e.error }

func (e GenericOpenAPIError) Body() []byte { return e.body }

func (e GenericOpenAPIError) Model() interface{} { return nil }

type ValidateThingsServiceAPIService struct {
	baseURL string
}

func NewValidateThingsServiceAPIService() *ValidateThingsServiceAPIService {
	return &ValidateThingsServiceAPIService{}
}

// NewValidateThingsServiceAPIServiceAt returns a service that sends its requests to baseURL.
func NewValidateThingsServiceAPIServiceAt(baseURL string) *ValidateThingsServiceAPIService {
	return &ValidateThingsServiceAPIService{baseURL: baseURL}
}

// send sends one request and decodes a 2xx answer into out.
func (a *ValidateThingsServiceAPIService) send(ctx context.Context, method, path string, query url.Values, body, out any) (*http.Response, error) {
	if a.baseURL == "" {
		return nil, errFake
	}
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path+"?"+query.Encode(), reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return resp, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, err
	}
	if resp.StatusCode >= 300 {
		return resp, GenericOpenAPIError{body: data, error: resp.Status}
	}
	return resp, json.Unmarshal(data, out)
}

type ApiValidateThingsServiceCreateValidateThingRequest struct {
	ctx          context.Context
	a            *ValidateThingsServiceAPIService
	body         *CreateValidateThingRequest
	validateOnly *bool
}

func (a *ValidateThingsServiceAPIService) ValidateThingsServiceCreateValidateThing(ctx context.Context) ApiValidateThingsServiceCreateValidateThingRequest {
	return ApiValidateThingsServiceCreateValidateThingRequest{ctx: ctx, a: a}
}

func (r ApiValidateThingsServiceCreateValidateThingRequest) CreateValidateThingRequest(createValidateThingRequest CreateValidateThingRequest) ApiValidateThingsServiceCreateValidateThingRequest {
	r.body = &createValidateThingRequest
	return r
}

func (r ApiValidateThingsServiceCreateValidateThingRequest) ValidateOnly(validateOnly bool) ApiValidateThingsServiceCreateValidateThingRequest {
	r.validateOnly = &validateOnly
	return r
}

func (r ApiValidateThingsServiceCreateValidateThingRequest) Execute() (*ValidateThing, *http.Response, error) {
	query := url.Values{}
	if r.validateOnly != nil {
		query.Set("validateOnly", strconv.FormatBool(*r.validateOnly))
	}
	out := &ValidateThing{}
	resp, err := r.a.send(r.ctx, http.MethodPost, "/validate-things", query, r.body, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiValidateThingsServiceGetValidateThingRequest struct {
	ctx context.Context
	a   *ValidateThingsServiceAPIService
	id  string
}

func (a *ValidateThingsServiceAPIService) ValidateThingsServiceGetValidateThing(ctx context.Context, id string) ApiValidateThingsServiceGetValidateThingRequest {
	return ApiValidateThingsServiceGetValidateThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiValidateThingsServiceGetValidateThingRequest) Execute() (*ValidateThing, *http.Response, error) {
	out := &ValidateThing{}
	resp, err := r.a.send(r.ctx, http.MethodGet, "/validate-things/"+url.PathEscape(r.id), url.Values{}, nil, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiValidateThingsServiceUpdateValidateThingRequest struct {
	ctx          context.Context
	a            *ValidateThingsServiceAPIService
	id           string
	body         *UpdateValidateThingRequest
	updateMask   *string
	validateOnly *bool
}

func (a *ValidateThingsServiceAPIService) ValidateThingsServiceUpdateValidateThing(ctx context.Context, id string) ApiValidateThingsServiceUpdateValidateThingRequest {
	return ApiValidateThingsServiceUpdateValidateThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiValidateThingsServiceUpdateValidateThingRequest) UpdateValidateThingRequest(updateValidateThingRequest UpdateValidateThingRequest) ApiValidateThingsServiceUpdateValidateThingRequest {
	r.body = &updateValidateThingRequest
	return r
}

func (r ApiValidateThingsServiceUpdateValidateThingRequest) UpdateMask(updateMask string) ApiValidateThingsServiceUpdateValidateThingRequest {
	r.updateMask = &updateMask
	return r
}

func (r ApiValidateThingsServiceUpdateValidateThingRequest) ValidateOnly(validateOnly bool) ApiValidateThingsServiceUpdateValidateThingRequest {
	r.validateOnly = &validateOnly
	return r
}

func (r ApiValidateThingsServiceUpdateValidateThingRequest) Execute() (*ValidateThing, *http.Response, error) {
	query := url.Values{}
	if r.updateMask != nil {
		query.Set("updateMask", *r.updateMask)
	}
	if r.validateOnly != nil {
		query.Set("validate_only", strconv.FormatBool(*r.validateOnly))
	}
	out := &ValidateThing{}
	resp, err := r.a.send(r.ctx, http.MethodPatch, "/validate-things/"+url.PathEscape(r.id), query, r.body, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiValidateThingsServiceDeleteValidateThingRequest struct {
	ctx context.Context
	a   *ValidateThingsServiceAPIService
	id  string
}

func (a *ValidateThingsServiceAPIService) ValidateThingsServiceDeleteValidateThing(ctx context.Context, id string) ApiValidateThingsServiceDeleteValidateThingRequest {
	return ApiValidateThingsServiceDeleteValidateThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiValidateThingsServiceDeleteValidateThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	out := map[string]interface{}{}
	resp, err := r.a.send(r.ctx, http.MethodDelete, "/validate-things/"+url.PathEscape(r.id), url.Values{}, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}
