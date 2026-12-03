// Package member_things_service is a small stand-in for an SDK package that openapi-generator writes.
package member_things_service

import (
	"context"
	"errors"
	"net/http"
)

type MemberThingStatus string

const (
	MEMBERTHINGSTATUS_MEMBER_THING_STATUS_UNSPECIFIED MemberThingStatus = "MEMBER_THING_STATUS_UNSPECIFIED"
	MEMBERTHINGSTATUS_MEMBER_THING_STATUS_ACTIVE      MemberThingStatus = "MEMBER_THING_STATUS_ACTIVE"
	MEMBERTHINGSTATUS_MEMBER_THING_STATUS_INACTIVE    MemberThingStatus = "MEMBER_THING_STATUS_INACTIVE"
)

type MemberOnboardingMode string

const (
	MEMBERONBOARDINGMODE_MEMBER_ONBOARDING_MODE_UNSPECIFIED MemberOnboardingMode = "MEMBER_ONBOARDING_MODE_UNSPECIFIED"
	MEMBERONBOARDINGMODE_MEMBER_ONBOARDING_MODE_INVITE      MemberOnboardingMode = "MEMBER_ONBOARDING_MODE_INVITE"
	MEMBERONBOARDINGMODE_MEMBER_ONBOARDING_MODE_NO_INVITE   MemberOnboardingMode = "MEMBER_ONBOARDING_MODE_NO_INVITE"
)

type CreateMemberThingStatus string

const (
	CREATEMEMBERTHINGSTATUS_CREATE_MEMBER_THING_STATUS_UNSPECIFIED    CreateMemberThingStatus = "CREATE_MEMBER_THING_STATUS_UNSPECIFIED"
	CREATEMEMBERTHINGSTATUS_CREATE_MEMBER_THING_STATUS_CREATED        CreateMemberThingStatus = "CREATE_MEMBER_THING_STATUS_CREATED"
	CREATEMEMBERTHINGSTATUS_CREATE_MEMBER_THING_STATUS_ALREADY_EXISTS CreateMemberThingStatus = "CREATE_MEMBER_THING_STATUS_ALREADY_EXISTS"
	CREATEMEMBERTHINGSTATUS_CREATE_MEMBER_THING_STATUS_INVITED        CreateMemberThingStatus = "CREATE_MEMBER_THING_STATUS_INVITED"
)

type MemberThing struct {
	MemberId    string             `json:"memberId"`
	Login       string             `json:"login"`
	DisplayName *string            `json:"displayName,omitempty"`
	Status      *MemberThingStatus `json:"status,omitempty"`
	Tags        []string           `json:"tags,omitempty"`
}

type MemberThingTemplate struct {
	Login       *string            `json:"login,omitempty"`
	DisplayName *string            `json:"displayName,omitempty"`
	Status      *MemberThingStatus `json:"status,omitempty"`
	Tags        []string           `json:"tags,omitempty"`
}

type CreateMemberThingRequest struct {
	Template       *MemberThingTemplate  `json:"template,omitempty"`
	OnboardingMode *MemberOnboardingMode `json:"onboardingMode,omitempty"`
}

type UpdateMemberThingRequest struct {
	MemberId *string              `json:"memberId,omitempty"`
	Template *MemberThingTemplate `json:"template,omitempty"`
}

type CreateMemberThingResult struct {
	Status  *CreateMemberThingStatus `json:"status,omitempty"`
	Message *string                  `json:"message,omitempty"`
	Login   string                   `json:"login"`
	Member  *MemberThing             `json:"member,omitempty"`
}

type CreateMemberThingsResponse struct {
	Results []CreateMemberThingResult `json:"results,omitempty"`
}

type UpdateMemberThingsResponse struct {
	Members []MemberThing `json:"members,omitempty"`
}

type UpdateMemberThingStatusRequest struct {
	Status    *MemberThingStatus `json:"status,omitempty"`
	MemberIds []string           `json:"memberIds,omitempty"`
}

type UpdateMemberThingStatusesResponse struct {
	MemberIds []string `json:"memberIds,omitempty"`
}

type SearchMemberThingsResponse struct {
	Members       []MemberThing `json:"members,omitempty"`
	NextPageToken *int64        `json:"nextPageToken,omitempty"`
	TotalCount    *int64        `json:"totalCount,omitempty"`
}

var errFake = errors.New("the stand-in SDK sends no request")

type MemberThingsServiceAPIService struct{}

func NewMemberThingsServiceAPIService() *MemberThingsServiceAPIService {
	return &MemberThingsServiceAPIService{}
}

type ApiMemberThingsServiceSearchMemberThingsRequest struct {
	ctx context.Context
}

func (a *MemberThingsServiceAPIService) MemberThingsServiceSearchMemberThings(ctx context.Context) ApiMemberThingsServiceSearchMemberThingsRequest {
	return ApiMemberThingsServiceSearchMemberThingsRequest{ctx: ctx}
}

func (r ApiMemberThingsServiceSearchMemberThingsRequest) Login(login string) ApiMemberThingsServiceSearchMemberThingsRequest {
	return r
}

func (r ApiMemberThingsServiceSearchMemberThingsRequest) Status(status MemberThingStatus) ApiMemberThingsServiceSearchMemberThingsRequest {
	return r
}

func (r ApiMemberThingsServiceSearchMemberThingsRequest) PageSize(pageSize int64) ApiMemberThingsServiceSearchMemberThingsRequest {
	return r
}

func (r ApiMemberThingsServiceSearchMemberThingsRequest) PageToken(pageToken int64) ApiMemberThingsServiceSearchMemberThingsRequest {
	return r
}

func (r ApiMemberThingsServiceSearchMemberThingsRequest) Execute() (*SearchMemberThingsResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiMemberThingsServiceCreateMemberThingsRequest struct {
	ctx  context.Context
	body []CreateMemberThingRequest
}

func (a *MemberThingsServiceAPIService) MemberThingsServiceCreateMemberThings(ctx context.Context) ApiMemberThingsServiceCreateMemberThingsRequest {
	return ApiMemberThingsServiceCreateMemberThingsRequest{ctx: ctx}
}

func (r ApiMemberThingsServiceCreateMemberThingsRequest) CreateMemberThingRequest(createMemberThingRequest []CreateMemberThingRequest) ApiMemberThingsServiceCreateMemberThingsRequest {
	r.body = createMemberThingRequest
	return r
}

func (r ApiMemberThingsServiceCreateMemberThingsRequest) Execute() (*CreateMemberThingsResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiMemberThingsServiceUpdateMemberThingsRequest struct {
	ctx  context.Context
	body []UpdateMemberThingRequest
}

func (a *MemberThingsServiceAPIService) MemberThingsServiceUpdateMemberThings(ctx context.Context) ApiMemberThingsServiceUpdateMemberThingsRequest {
	return ApiMemberThingsServiceUpdateMemberThingsRequest{ctx: ctx}
}

func (r ApiMemberThingsServiceUpdateMemberThingsRequest) UpdateMemberThingRequest(updateMemberThingRequest []UpdateMemberThingRequest) ApiMemberThingsServiceUpdateMemberThingsRequest {
	r.body = updateMemberThingRequest
	return r
}

func (r ApiMemberThingsServiceUpdateMemberThingsRequest) Execute() (*UpdateMemberThingsResponse, *http.Response, error) {
	return nil, nil, errFake
}

type ApiMemberThingsServiceUpdateMemberThingStatusesRequest struct {
	ctx  context.Context
	body *UpdateMemberThingStatusRequest
}

func (a *MemberThingsServiceAPIService) MemberThingsServiceUpdateMemberThingStatuses(ctx context.Context) ApiMemberThingsServiceUpdateMemberThingStatusesRequest {
	return ApiMemberThingsServiceUpdateMemberThingStatusesRequest{ctx: ctx}
}

func (r ApiMemberThingsServiceUpdateMemberThingStatusesRequest) UpdateMemberThingStatusRequest(updateMemberThingStatusRequest UpdateMemberThingStatusRequest) ApiMemberThingsServiceUpdateMemberThingStatusesRequest {
	r.body = &updateMemberThingStatusRequest
	return r
}

func (r ApiMemberThingsServiceUpdateMemberThingStatusesRequest) Execute() (*UpdateMemberThingStatusesResponse, *http.Response, error) {
	return nil, nil, errFake
}
