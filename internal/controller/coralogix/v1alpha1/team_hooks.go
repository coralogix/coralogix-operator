// Copyright 2026 Coralogix Ltd.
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

package v1alpha1

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/go-logr/logr"
	"k8s.io/utils/ptr"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	teamsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/teams_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	coralogixreconciler "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/coralogix-reconciler"
)

// The Teams API moves the daily quota between a team and the default team of the organization, and
// it answers a few cases in a way that the generated lifecycle does not expect. The hooks of the
// Team kind cover them. Each was found with a live probe.
//
//   - A quota change of 0.01 or less is rejected with a 400, and lowering the quota keeps 0.01 on
//     the team: a team set to 0.03 reads back 0.04. Resending the spec every interval would then
//     fail for ever. beforeUpdate leaves the quota out of the request when the team is within the
//     step of the spec. A quota of 0.01 or less (0, or a negative value, that Create accepts) is
//     left out as well: Create ignores it and stores 0.02, and Update answers 400 for it.
//   - A team that has a quota above 0.01 and below 0.03 cannot be deleted: the API refuses to move
//     that little quota back (400). delete raises the quota first. A team created with a quota
//     of 0 or 0.01 is stored with 0.02, so it is in that range; a stored 0.01 deletes fine.
//   - A team that is gone answers a Get with a 400 ("not found"), not a 404, and a second Delete
//     with another 400 whose message is about the quota, not about a missing team, so the
//     generated DELETE cannot read it as gone. That is why this is a delete hook and not a
//     beforeDelete: it reads the team first and makes no Delete call for a gone team. An Update of
//     a gone team changes nothing (it answered 200 right after the delete, and 412 later), so
//     beforeUpdate reports the team as gone and the shared reconciler creates it again.

const (
	// teamQuotaStep is the smallest quota change that the API accepts: a change of this size or
	// less is rejected. The tolerance covers that the API stores the quota as a 32-bit float.
	teamQuotaStep = 0.01 + 1e-6
	// teamUndeletableBelow is the quota below which a team (above the minimum) cannot be deleted.
	teamUndeletableBelow = 0.0299
	// teamDeletableQuota is the quota that delete sets on a team that cannot be deleted.
	teamDeletableQuota = 0.1
)

var errTeamGone = errors.New("the remote Team does not exist")

func teamBackendID(cr *coralogixv1alpha1.Team) (int64, error) {
	id := ptr.Deref(cr.Status.ID, "")
	parsed, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid status id of Team %q: %w", id, err)
	}
	return parsed, nil
}

// readTeam returns the remote team, or errTeamGone.
func (r *TeamReconciler) readTeam(ctx context.Context, id int64) (*teamsservice.GetTeamResponse, error) {
	got, httpResp, err := r.Client.TeamServiceGetTeam(ctx, id).Execute()
	if err != nil {
		apiErr := cxsdk.NewAPIError(httpResp, err)
		if teamGone(apiErr) {
			return nil, errTeamGone
		}
		return nil, fmt.Errorf("error reading the remote Team %d: %w", id, apiErr)
	}
	return got, nil
}

// beforeUpdate leaves the daily quota out of the request when the team is within the step of the
// spec. Reading the team is the only way to know: the API rejects that change, and after a lowered
// quota the team keeps 0.01 more than the spec. The hook builds the whole field from the current
// state, so a second run gives the same body.
func (r *TeamReconciler) beforeUpdate(ctx context.Context, _ logr.Logger, cr *coralogixv1alpha1.Team, body *teamsservice.TeamServiceUpdateTeamRequest) error {
	id, err := teamBackendID(cr)
	if err != nil {
		return err
	}
	got, err := r.readTeam(ctx, id)
	if err != nil {
		if errors.Is(err, errTeamGone) {
			// The shared reconciler reads this as a missing remote resource: it removes status.id, and
			// the next run creates the Team again. An Update of a deleted team answers 200 and changes
			// nothing, so without this check the CR would look synced.
			return fmt.Errorf("the remote Team %d no longer exists: %w", id, coralogixreconciler.ErrRemoteResourceGone)
		}
		return err
	}
	if body.DailyQuota != nil && (*body.DailyQuota <= teamQuotaStep || math.Abs(got.DailyQuota-*body.DailyQuota) <= teamQuotaStep) {
		body.DailyQuota = nil
	}
	return nil
}

// delete deletes the team. A team that is gone is deleted. A team with a quota that the API cannot
// move back gets a quota that it can, so the deletion never waits for ever. A second run, after a
// failure, reads the team again and does what is left.
func (r *TeamReconciler) delete(ctx context.Context, log logr.Logger, cr *coralogixv1alpha1.Team) error {
	id, err := teamBackendID(cr)
	if err != nil {
		return err
	}
	got, err := r.readTeam(ctx, id)
	if errors.Is(err, errTeamGone) {
		log.Info("The remote Team is already gone", "id", id)
		return nil
	}
	if err != nil {
		return err
	}
	if got.DailyQuota > teamQuotaStep && got.DailyQuota < teamUndeletableBelow {
		log.Info("Raising the quota of the remote Team so that it can be deleted", "id", id)
		body := teamsservice.TeamServiceUpdateTeamRequest{DailyQuota: ptr.To(teamDeletableQuota)}
		if _, httpResp, err := r.Client.TeamServiceUpdateTeam(ctx, id).TeamServiceUpdateTeamRequest(body).Execute(); err != nil {
			return fmt.Errorf("error raising the quota of the remote Team %d: %w", id, cxsdk.NewAPIError(httpResp, err))
		}
	}
	log.Info("Deleting remote Team", "id", id)
	_, httpResp, err := r.Client.TeamServiceDeleteTeam(ctx, id).Execute()
	if err != nil {
		apiErr := cxsdk.NewAPIError(httpResp, err)
		if teamGone(apiErr) {
			return nil
		}
		return fmt.Errorf("error on deleting remote Team %d: %w", id, apiErr)
	}
	log.Info("Remote Team deleted", "id", id)
	return nil
}
