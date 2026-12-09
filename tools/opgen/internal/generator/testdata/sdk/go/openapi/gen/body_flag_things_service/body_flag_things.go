// Package body_flag_things_service is a small stand-in for an SDK package that openapi-generator
// writes for an API that binds the whole request to the JSON body (gRPC body: "*"). The idempotency
// key and the validate-only flag are fields of the body types, as openapi-generator writes them. A
// service made with NewBodyFlagThingsServiceAPIServiceAt sends real HTTP requests, so a test can
// check what the reconcile and the validation webhook send.
package body_flag_things_service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
)

type BodyFlagThing struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type CreateBodyFlagThingRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	// The idempotency key of the create.
	RequestId *string `json:"requestId,omitempty"`
	// Check the request, and store nothing.
	ValidateOnly *bool `json:"validateOnly,omitempty"`
}

type ReplaceBodyFlagThingRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	// Check the request, and store nothing.
	ValidateOnly *bool `json:"validate_only,omitempty"`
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

type BodyFlagThingsServiceAPIService struct {
	baseURL string
}

func NewBodyFlagThingsServiceAPIService() *BodyFlagThingsServiceAPIService {
	return &BodyFlagThingsServiceAPIService{}
}

// NewBodyFlagThingsServiceAPIServiceAt returns a service that sends its requests to baseURL.
func NewBodyFlagThingsServiceAPIServiceAt(baseURL string) *BodyFlagThingsServiceAPIService {
	return &BodyFlagThingsServiceAPIService{baseURL: baseURL}
}

// send sends one request and decodes a 2xx answer into out.
func (a *BodyFlagThingsServiceAPIService) send(ctx context.Context, method, path string, body, out any) (*http.Response, error) {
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
	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path, reader)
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

type ApiBodyFlagThingsServiceCreateBodyFlagThingRequest struct {
	ctx  context.Context
	a    *BodyFlagThingsServiceAPIService
	body *CreateBodyFlagThingRequest
}

func (a *BodyFlagThingsServiceAPIService) BodyFlagThingsServiceCreateBodyFlagThing(ctx context.Context) ApiBodyFlagThingsServiceCreateBodyFlagThingRequest {
	return ApiBodyFlagThingsServiceCreateBodyFlagThingRequest{ctx: ctx, a: a}
}

func (r ApiBodyFlagThingsServiceCreateBodyFlagThingRequest) CreateBodyFlagThingRequest(createBodyFlagThingRequest CreateBodyFlagThingRequest) ApiBodyFlagThingsServiceCreateBodyFlagThingRequest {
	r.body = &createBodyFlagThingRequest
	return r
}

func (r ApiBodyFlagThingsServiceCreateBodyFlagThingRequest) Execute() (*BodyFlagThing, *http.Response, error) {
	out := &BodyFlagThing{}
	resp, err := r.a.send(r.ctx, http.MethodPost, "/body-flag-things", r.body, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiBodyFlagThingsServiceGetBodyFlagThingRequest struct {
	ctx context.Context
	a   *BodyFlagThingsServiceAPIService
	id  string
}

func (a *BodyFlagThingsServiceAPIService) BodyFlagThingsServiceGetBodyFlagThing(ctx context.Context, id string) ApiBodyFlagThingsServiceGetBodyFlagThingRequest {
	return ApiBodyFlagThingsServiceGetBodyFlagThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiBodyFlagThingsServiceGetBodyFlagThingRequest) Execute() (*BodyFlagThing, *http.Response, error) {
	out := &BodyFlagThing{}
	resp, err := r.a.send(r.ctx, http.MethodGet, "/body-flag-things/"+url.PathEscape(r.id), nil, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiBodyFlagThingsServiceReplaceBodyFlagThingRequest struct {
	ctx  context.Context
	a    *BodyFlagThingsServiceAPIService
	id   string
	body *ReplaceBodyFlagThingRequest
}

func (a *BodyFlagThingsServiceAPIService) BodyFlagThingsServiceReplaceBodyFlagThing(ctx context.Context, id string) ApiBodyFlagThingsServiceReplaceBodyFlagThingRequest {
	return ApiBodyFlagThingsServiceReplaceBodyFlagThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiBodyFlagThingsServiceReplaceBodyFlagThingRequest) ReplaceBodyFlagThingRequest(replaceBodyFlagThingRequest ReplaceBodyFlagThingRequest) ApiBodyFlagThingsServiceReplaceBodyFlagThingRequest {
	r.body = &replaceBodyFlagThingRequest
	return r
}

func (r ApiBodyFlagThingsServiceReplaceBodyFlagThingRequest) Execute() (*BodyFlagThing, *http.Response, error) {
	out := &BodyFlagThing{}
	resp, err := r.a.send(r.ctx, http.MethodPut, "/body-flag-things/"+url.PathEscape(r.id), r.body, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiBodyFlagThingsServiceDeleteBodyFlagThingRequest struct {
	ctx context.Context
	a   *BodyFlagThingsServiceAPIService
	id  string
}

func (a *BodyFlagThingsServiceAPIService) BodyFlagThingsServiceDeleteBodyFlagThing(ctx context.Context, id string) ApiBodyFlagThingsServiceDeleteBodyFlagThingRequest {
	return ApiBodyFlagThingsServiceDeleteBodyFlagThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiBodyFlagThingsServiceDeleteBodyFlagThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	out := map[string]interface{}{}
	resp, err := r.a.send(r.ctx, http.MethodDelete, "/body-flag-things/"+url.PathEscape(r.id), nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}
