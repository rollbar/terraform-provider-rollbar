/*
 * Copyright (c) 2026 Rollbar, Inc.
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */

package rollbar

import (
	"context"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/jarcoal/httpmock"
	"github.com/rollbar/terraform-provider-rollbar/client"
	"github.com/stretchr/testify/assert"
)

const (
	testUserID     = 238101
	testTeamID     = 676971
	oldUserID      = 111
	oldTeamsURL    = client.DefaultBaseURL + "/api/1/user/111/teams"
	usersURL       = client.DefaultBaseURL + "/api/1/users"
	userTeamsURL   = client.DefaultBaseURL + "/api/1/user/238101/teams"
	invitationsURL = client.DefaultBaseURL + "/api/1/invites"
	membershipURL  = client.DefaultBaseURL + "/api/1/team/676971/user/238101"
)

// mockUserAPI fakes a Rollbar account where jane@example.com is on one team and
// has no invitations.
func mockUserAPI(t *testing.T) map[string]*client.RollbarAPIClient {
	c := client.NewTestClient(client.DefaultBaseURL, "token")
	httpmock.ActivateNonDefault(c.Resty.GetClient())
	t.Cleanup(httpmock.DeactivateAndReset)

	httpmock.RegisterResponder("GET", usersURL, jsonResult(map[string]interface{}{
		"users": []client.User{{ID: testUserID, Email: "jane@example.com"}},
	}))
	httpmock.RegisterResponder("GET", userTeamsURL, userTeamsResponder())
	httpmock.RegisterResponder("GET", invitationsURL, jsonResult([]client.Invitation{}))
	httpmock.RegisterResponder("DELETE", membershipURL, jsonResult(nil))
	return map[string]*client.RollbarAPIClient{schemaKeyToken: c}
}

func userTeamsResponder() httpmock.Responder {
	return jsonResult(map[string]interface{}{
		"teams": []client.Team{{ID: testTeamID, Name: "developers"}},
	})
}

func jsonResult(result interface{}) httpmock.Responder {
	return httpmock.NewJsonResponderOrPanic(http.StatusOK, map[string]interface{}{"err": 0, "result": result})
}

func failure() httpmock.Responder {
	return httpmock.NewJsonResponderOrPanic(http.StatusForbidden, client.ErrorResult{Err: 1, Message: "refused"})
}

func userResourceData(t *testing.T, email string, userID int, teamIDs ...interface{}) *schema.ResourceData {
	d := schema.TestResourceDataRaw(t, resourceUser().Schema, map[string]interface{}{
		"email":    email,
		"team_ids": teamIDs,
	})
	mustSet(d, "user_id", userID)
	d.SetId(email)
	return d
}

func removals() int {
	return httpmock.GetCallCountInfo()["DELETE "+membershipURL]
}

// TestResourceUserDelete checks that deleting a rollbar_user only succeeds when
// the user is no longer on any team.
func TestResourceUserDelete(t *testing.T) {
	// The provider lists the teams twice: to find the current ones, and to leave them.
	secondTeamLookupFails := userTeamsResponder().Then(failure())

	tests := map[string]struct {
		email    string
		userID   int
		url      string
		response httpmock.Responder
		removals int
		deleted  bool
	}{
		"same email case":           {email: "jane@example.com", removals: 1, deleted: true},
		"different email case":      {email: "Jane@Example.com", removals: 1, deleted: true},
		"user already gone":         {email: "jane@example.com", url: usersURL, response: jsonResult(map[string]interface{}{"users": []client.User{}}), deleted: true},
		"user lookup fails":         {email: "jane@example.com", url: usersURL, response: failure()},
		"team lookup fails":         {email: "jane@example.com", userID: testUserID, url: userTeamsURL, response: failure()},
		"second team lookup fails":  {email: "jane@example.com", userID: testUserID, url: userTeamsURL, response: secondTeamLookupFails},
		"team lookup finds nothing": {email: "jane@example.com", userID: testUserID, url: userTeamsURL, response: httpmock.NewStringResponder(http.StatusNotFound, ""), deleted: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			meta := mockUserAPI(t)
			if tc.url != "" {
				httpmock.RegisterResponder("GET", tc.url, tc.response)
			}
			d := userResourceData(t, tc.email, tc.userID, testTeamID)

			diags := resourceUserDelete(context.Background(), d, meta)

			assert.Equal(t, tc.removals, removals())
			assert.Equal(t, !tc.deleted, diags.HasError())
			if tc.deleted {
				assert.Empty(t, d.Id())
			} else {
				assert.Equal(t, tc.email, d.Id())
			}
		})
	}
}

// TestResourceUserDeleteOldUserID checks that deleting a rollbar_user also
// removes the user that has the email now, when state holds another user's ID.
func TestResourceUserDeleteOldUserID(t *testing.T) {
	oldMembershipURL := client.DefaultBaseURL + "/api/1/team/676971/user/111"
	noTeams := jsonResult(map[string]interface{}{"teams": []client.Team{}})
	tests := map[string]struct {
		oldTeams    httpmock.Responder
		oldRemovals int
	}{
		"old user deleted":                   {oldTeams: noTeams},
		"old user still there, on that team": {oldTeams: userTeamsResponder(), oldRemovals: 1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			meta := mockUserAPI(t)
			httpmock.RegisterResponder("GET", oldTeamsURL, tc.oldTeams)
			httpmock.RegisterResponder("DELETE", oldMembershipURL, jsonResult(nil))
			d := userResourceData(t, "jane@example.com", oldUserID, testTeamID)

			diags := resourceUserDelete(context.Background(), d, meta)

			assert.False(t, diags.HasError())
			assert.Empty(t, d.Id())
			assert.Equal(t, 1, removals())
			assert.Equal(t, tc.oldRemovals, httpmock.GetCallCountInfo()["DELETE "+oldMembershipURL])
		})
	}
}

// TestResourceUserDeleteEmailChanged checks that deleting a rollbar_user removes
// the user in state when no user has the email any more.
func TestResourceUserDeleteEmailChanged(t *testing.T) {
	meta := mockUserAPI(t)
	httpmock.RegisterResponder("GET", usersURL, jsonResult(map[string]interface{}{"users": []client.User{}}))
	d := userResourceData(t, "old@example.com", testUserID, testTeamID)

	diags := resourceUserDelete(context.Background(), d, meta)

	assert.False(t, diags.HasError())
	assert.Equal(t, 1, removals())
}

// TestResourceUserUpdateTeamLookupFails checks that an update that removes a team
// fails when the provider can't find out which teams to leave.
func TestResourceUserUpdateTeamLookupFails(t *testing.T) {
	meta := mockUserAPI(t)
	httpmock.RegisterResponder("GET", userTeamsURL, userTeamsResponder().Then(failure()).Then(userTeamsResponder()))
	d := userResourceData(t, "jane@example.com", testUserID)

	diags := resourceUserUpdate(context.Background(), d, meta)

	assert.True(t, diags.HasError())
	assert.Zero(t, removals())
}
