// Copyright 2024 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Command sweep deletes the remote objects that the KUTTL integration scenarios create.
//
// A cancelled or killed run deletes the Kind cluster before the operator removes its finalizers.
// The remote alerts and recording rule group sets then stay in the account. The next run fails
// with HTTP 400, because a recording rule group set name is unique in the account.
//
// The sweep deletes only objects with the exact names below. Run it before the scenarios, and
// only against an account that no other suite uses. It reads CORALOGIX_API_KEY and
// CORALOGIX_REGION (or CORALOGIX_DOMAIN) from the environment.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"time"

	oapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
	recordingrules "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/recording_rules_service"
)

// Remote names that the scenarios in tests/integration create. Keep them in sync with the
// manifests of the prometheusrules and alertsets scenarios.
var (
	alertNames = []string{
		// prometheusrules-basic: the alert rules of the PrometheusRule, before and after the update.
		"app-latency",
		"updated-app-latency",
		// alertsets/basic, install step
		"AlertSet integration first alert",
		"AlertSet integration second alert",
		// alertsets/basic, update step. A run cancelled after the update leaves these.
		"AlertSet integration first alert updated",
		"AlertSet integration third alert",
	}
	// The operator adds --recording-rule-group-set-suffix to the name. The Deployment sets none.
	recordingRuleGroupSetNames = []string{
		// prometheusrules-basic
		"prometheus-example-rules",
	}
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	builder := oapicxsdk.NewConfigBuilder().WithAPIKeyEnv()
	if domain := os.Getenv("CORALOGIX_DOMAIN"); domain != "" {
		builder = builder.WithDomain(domain)
	} else {
		builder = builder.WithRegionEnv()
	}
	clientSet := oapicxsdk.NewClientSet(builder.Build())

	err := errors.Join(
		sweepAlerts(ctx, clientSet.Alerts()),
		sweepRecordingRuleGroupSets(ctx, clientSet.RecordingRules()),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sweep failed:", err)
		os.Exit(1)
	}
}

// sweepAlerts deletes each remote alert whose name is in alertNames. The server ignores the name
// filter as the SDK encodes it, so the sweep lists every page and matches the names itself.
func sweepAlerts(ctx context.Context, svc *alerts.AlertDefinitionsServiceAPIService) error {
	var errs []error
	var pageToken *string
	for {
		req := svc.AlertDefsServiceListAlertDefs(ctx)
		if pageToken != nil {
			req = req.Pagination(alerts.AlertDefsServiceListAlertDefsPaginationParameter{PageToken: pageToken})
		}
		resp, httpResp, err := req.Execute()
		if err != nil {
			return errors.Join(append(errs, safeError("list alerts", oapicxsdk.NewAPIError(httpResp, err)))...)
		}
		for _, alertDef := range resp.GetAlertDefs() {
			id := alertDef.GetId()
			if id == "" || !slices.Contains(alertNames, alertDef.AlertDefProperties.GetName()) {
				continue
			}
			fmt.Println("deleting leftover alert", id)
			if err := ignoreNotFound(svc.AlertDefsServiceDeleteAlertDef(ctx, id).Execute()); err != nil {
				errs = append(errs, safeError("delete alert", err))
			}
		}
		pagination, ok := resp.GetPaginationOk()
		if !ok || pagination.GetNextPageToken() == "" {
			return errors.Join(errs...)
		}
		next := pagination.GetNextPageToken()
		pageToken = &next
	}
}

// sweepRecordingRuleGroupSets deletes each remote set whose name is in recordingRuleGroupSetNames.
func sweepRecordingRuleGroupSets(ctx context.Context, svc *recordingrules.RecordingRulesServiceAPIService) error {
	listing, httpResp, err := svc.RuleGroupSetsList(ctx).Execute()
	if err != nil {
		return safeError("list recording rule groups", oapicxsdk.NewAPIError(httpResp, err))
	}
	var errs []error
	for _, set := range listing.Sets {
		if !slices.Contains(recordingRuleGroupSetNames, set.Name) {
			continue
		}
		fmt.Println("deleting leftover recording rule group set", set.Id)
		if err := ignoreNotFound(svc.RuleGroupSetsDelete(ctx, set.Id).Execute()); err != nil {
			errs = append(errs, safeError("delete recording rule group set", err))
		}
	}
	return errors.Join(errs...)
}

// ignoreNotFound turns a not-found response into success, so a repeated sweep passes.
func ignoreNotFound[T any](_ T, httpResp *http.Response, err error) error {
	if err == nil {
		return nil
	}
	if apiErr := oapicxsdk.NewAPIError(httpResp, err); !oapicxsdk.IsNotFound(apiErr) {
		return apiErr
	}
	return nil
}

// safeError keeps a fixed operation label and the numeric HTTP status code, and drops the raw error
// text. An API error can hold a credential in its body or URL, and these logs are public.
func safeError(operation string, err error) error {
	if code := oapicxsdk.Code(err); code != 0 {
		return fmt.Errorf("%s failed (HTTP %d)", operation, code)
	}
	return fmt.Errorf("%s failed", operation)
}
