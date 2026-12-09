// Package query_key_things_service is a small stand-in for an SDK package that openapi-generator
// writes for an API that binds only the resource to the body (gRPC body: "thing"). The idempotency
// key and the validate-only flag are query parameters, which the request builders set, as
// openapi-generator writes them. A service made with NewQueryKeyThingsServiceAPIServiceAt sends real
// HTTP requests, so a test can check what the reconcile and the validation webhook send.
package query_key_things_service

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

type QueryKeyThing struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type CreateQueryKeyThingRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type ReplaceQueryKeyThingRequest struct {
	Name        string  `json:"name"`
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

type QueryKeyThingsServiceAPIService struct {
	baseURL string
}

func NewQueryKeyThingsServiceAPIService() *QueryKeyThingsServiceAPIService {
	return &QueryKeyThingsServiceAPIService{}
}

// NewQueryKeyThingsServiceAPIServiceAt returns a service that sends its requests to baseURL.
func NewQueryKeyThingsServiceAPIServiceAt(baseURL string) *QueryKeyThingsServiceAPIService {
	return &QueryKeyThingsServiceAPIService{baseURL: baseURL}
}

// send sends one request and decodes a 2xx answer into out.
func (a *QueryKeyThingsServiceAPIService) send(ctx context.Context, method, path string, query url.Values, body, out any) (*http.Response, error) {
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

type ApiQueryKeyThingsServiceCreateQueryKeyThingRequest struct {
	ctx          context.Context
	a            *QueryKeyThingsServiceAPIService
	body         *CreateQueryKeyThingRequest
	requestId    *string
	validateOnly *bool
}

func (a *QueryKeyThingsServiceAPIService) QueryKeyThingsServiceCreateQueryKeyThing(ctx context.Context) ApiQueryKeyThingsServiceCreateQueryKeyThingRequest {
	return ApiQueryKeyThingsServiceCreateQueryKeyThingRequest{ctx: ctx, a: a}
}

func (r ApiQueryKeyThingsServiceCreateQueryKeyThingRequest) CreateQueryKeyThingRequest(createQueryKeyThingRequest CreateQueryKeyThingRequest) ApiQueryKeyThingsServiceCreateQueryKeyThingRequest {
	r.body = &createQueryKeyThingRequest
	return r
}

// The idempotency key of the create.
func (r ApiQueryKeyThingsServiceCreateQueryKeyThingRequest) RequestId(requestId string) ApiQueryKeyThingsServiceCreateQueryKeyThingRequest {
	r.requestId = &requestId
	return r
}

// Check the request, and store nothing.
func (r ApiQueryKeyThingsServiceCreateQueryKeyThingRequest) ValidateOnly(validateOnly bool) ApiQueryKeyThingsServiceCreateQueryKeyThingRequest {
	r.validateOnly = &validateOnly
	return r
}

func (r ApiQueryKeyThingsServiceCreateQueryKeyThingRequest) Execute() (*QueryKeyThing, *http.Response, error) {
	query := url.Values{}
	if r.requestId != nil {
		query.Set("request_id", *r.requestId)
	}
	if r.validateOnly != nil {
		query.Set("validate_only", strconv.FormatBool(*r.validateOnly))
	}
	out := &QueryKeyThing{}
	resp, err := r.a.send(r.ctx, http.MethodPost, "/query-key-things", query, r.body, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiQueryKeyThingsServiceGetQueryKeyThingRequest struct {
	ctx context.Context
	a   *QueryKeyThingsServiceAPIService
	id  string
}

func (a *QueryKeyThingsServiceAPIService) QueryKeyThingsServiceGetQueryKeyThing(ctx context.Context, id string) ApiQueryKeyThingsServiceGetQueryKeyThingRequest {
	return ApiQueryKeyThingsServiceGetQueryKeyThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiQueryKeyThingsServiceGetQueryKeyThingRequest) Execute() (*QueryKeyThing, *http.Response, error) {
	out := &QueryKeyThing{}
	resp, err := r.a.send(r.ctx, http.MethodGet, "/query-key-things/"+url.PathEscape(r.id), url.Values{}, nil, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiQueryKeyThingsServiceReplaceQueryKeyThingRequest struct {
	ctx          context.Context
	a            *QueryKeyThingsServiceAPIService
	id           string
	body         *ReplaceQueryKeyThingRequest
	validateOnly *bool
}

func (a *QueryKeyThingsServiceAPIService) QueryKeyThingsServiceReplaceQueryKeyThing(ctx context.Context, id string) ApiQueryKeyThingsServiceReplaceQueryKeyThingRequest {
	return ApiQueryKeyThingsServiceReplaceQueryKeyThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiQueryKeyThingsServiceReplaceQueryKeyThingRequest) ReplaceQueryKeyThingRequest(replaceQueryKeyThingRequest ReplaceQueryKeyThingRequest) ApiQueryKeyThingsServiceReplaceQueryKeyThingRequest {
	r.body = &replaceQueryKeyThingRequest
	return r
}

// Check the request, and store nothing.
func (r ApiQueryKeyThingsServiceReplaceQueryKeyThingRequest) ValidateOnly(validateOnly bool) ApiQueryKeyThingsServiceReplaceQueryKeyThingRequest {
	r.validateOnly = &validateOnly
	return r
}

func (r ApiQueryKeyThingsServiceReplaceQueryKeyThingRequest) Execute() (*QueryKeyThing, *http.Response, error) {
	query := url.Values{}
	if r.validateOnly != nil {
		query.Set("validate_only", strconv.FormatBool(*r.validateOnly))
	}
	out := &QueryKeyThing{}
	resp, err := r.a.send(r.ctx, http.MethodPut, "/query-key-things/"+url.PathEscape(r.id), query, r.body, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

type ApiQueryKeyThingsServiceDeleteQueryKeyThingRequest struct {
	ctx context.Context
	a   *QueryKeyThingsServiceAPIService
	id  string
}

func (a *QueryKeyThingsServiceAPIService) QueryKeyThingsServiceDeleteQueryKeyThing(ctx context.Context, id string) ApiQueryKeyThingsServiceDeleteQueryKeyThingRequest {
	return ApiQueryKeyThingsServiceDeleteQueryKeyThingRequest{ctx: ctx, a: a, id: id}
}

func (r ApiQueryKeyThingsServiceDeleteQueryKeyThingRequest) Execute() (map[string]interface{}, *http.Response, error) {
	out := map[string]interface{}{}
	resp, err := r.a.send(r.ctx, http.MethodDelete, "/query-key-things/"+url.PathEscape(r.id), url.Values{}, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}
