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

// TestResourceTeamUserDelete checks that deleting a rollbar_team_user only
// succeeds when the user is no longer on the team.
func TestResourceTeamUserDelete(t *testing.T) {
	const id = "676971:user@example.com"
	tests := map[string]struct {
		status  int
		message string
		deleted bool
	}{
		"removed":           {http.StatusOK, "", true},
		"already gone":      {http.StatusNotFound, "User not found for this team", true},
		"refused":           {http.StatusForbidden, "forbidden", false},
		"could not process": {http.StatusUnprocessableEntity, "could not process request", false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			c := client.NewTestClient(client.DefaultBaseURL, "token")
			httpmock.ActivateNonDefault(c.Resty.GetClient())
			defer httpmock.DeactivateAndReset()
			httpmock.RegisterResponder("DELETE", client.DefaultBaseURL+"/api/1/team/676971/user/238101",
				httpmock.NewJsonResponderOrPanic(tc.status, client.ErrorResult{Message: tc.message}))

			d := schema.TestResourceDataRaw(t, resourceTeamUser().Schema, map[string]interface{}{
				"team_id": 676971,
				"email":   "user@example.com",
			})
			mustSet(d, "user_id", 238101)
			d.SetId(id)
			meta := map[string]*client.RollbarAPIClient{schemaKeyToken: c}

			diags := resourceTeamUserDelete(context.Background(), d, meta)

			assert.Equal(t, 1, httpmock.GetTotalCallCount())
			if tc.deleted {
				assert.False(t, diags.HasError())
				assert.Empty(t, d.Id())
				return
			}
			if assert.True(t, diags.HasError()) {
				assert.Contains(t, diags[0].Summary, tc.message)
			}
			assert.Equal(t, id, d.Id())
		})
	}
}

// TestResourceTeamUserOldUserID checks that refreshing and then destroying a
// rollbar_team_user takes away the access of the person who has the email now,
// when state holds the ID of a user who is not on the team.
func TestResourceTeamUserOldUserID(t *testing.T) {
	const (
		email          = "jane@example.com"
		oldMembership  = client.DefaultBaseURL + "/api/1/team/676971/user/111"
		teamInvitesURL = client.DefaultBaseURL + "/api/1/team/676971/invites"
		inviteURL      = client.DefaultBaseURL + "/api/1/invite/7"
	)
	notFound := httpmock.NewStringResponder(http.StatusNotFound, "")
	noUsers := jsonResult(map[string]interface{}{"users": []client.User{}})
	pending := []client.Invitation{{ID: 7, TeamID: testTeamID, ToEmail: email, Status: "pending"}}

	tests := map[string]struct {
		users       httpmock.Responder // default: the email has a new user
		membership  httpmock.Responder // of the new user
		invitations []client.Invitation
		removed     string // request that takes the access away
		fails       bool
	}{
		"registered again, on the team":     {membership: jsonResult(nil), removed: "DELETE " + membershipURL},
		"registered again, not on the team": {membership: notFound},
		"invited again":                     {users: noUsers, invitations: pending, removed: "DELETE " + inviteURL},
		"gone":                              {users: noUsers},
		"user lookup fails":                 {users: failure(), fails: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			meta := mockUserAPI(t)
			if tc.users != nil {
				httpmock.RegisterResponder("GET", usersURL, tc.users)
			}
			if tc.membership != nil {
				httpmock.RegisterResponder("GET", membershipURL, tc.membership)
			}
			httpmock.RegisterResponder("GET", oldMembership, notFound)
			httpmock.RegisterResponderWithQuery("GET", teamInvitesURL, "page=1", jsonResult(tc.invitations))
			httpmock.RegisterResponderWithQuery("GET", teamInvitesURL, "page=2", jsonResult([]client.Invitation{}))
			httpmock.RegisterResponder("DELETE", inviteURL, jsonResult(nil))

			d := schema.TestResourceDataRaw(t, resourceTeamUser().Schema, map[string]interface{}{
				"team_id": testTeamID,
				"email":   email,
			})
			mustSet(d, "user_id", oldUserID)
			d.SetId(teamUserID(testTeamID, email))

			diags := resourceTeamUserRead(context.Background(), d, meta)

			assert.Equal(t, tc.fails, diags.HasError())
			if tc.fails {
				assert.NotEmpty(t, d.Id())
				return
			}
			if tc.removed == "" {
				assert.Empty(t, d.Id())
				return
			}
			assert.NotEmpty(t, d.Id())
			assert.False(t, resourceTeamUserDelete(context.Background(), d, meta).HasError())
			assert.Equal(t, 1, httpmock.GetCallCountInfo()[tc.removed])
		})
	}
}

// TestResourceTeamUserReadInvited checks that refreshing a rollbar_team_user
// leaves user_id unset for a person who has not registered.
func TestResourceTeamUserReadInvited(t *testing.T) {
	const teamInvitesURL = client.DefaultBaseURL + "/api/1/team/676971/invites"
	meta := mockUserAPI(t)
	httpmock.RegisterResponder("GET", usersURL, jsonResult(map[string]interface{}{"users": []client.User{}}))
	httpmock.RegisterResponder("GET", teamInvitesURL, jsonResult([]client.Invitation{}))
	d := schema.TestResourceDataRaw(t, resourceTeamUser().Schema, map[string]interface{}{
		"team_id": testTeamID,
		"email":   "jane@example.com",
	})
	d.SetId(teamUserID(testTeamID, "jane@example.com"))

	assert.False(t, resourceTeamUserRead(context.Background(), d, meta).HasError())

	assert.NotEmpty(t, d.Id())
	assert.NotContains(t, d.State().Attributes, "user_id")
}

// TestResourceTeamUserReadTeamDeleted checks that refreshing a
// rollbar_team_user drops it from state when its team no longer exists, and that
// other errors from the invitation list stay visible.
func TestResourceTeamUserReadTeamDeleted(t *testing.T) {
	notFound := httpmock.NewStringResponder(http.StatusNotFound, "")
	tests := map[string]struct {
		userID      int
		invitations httpmock.Responder
		fails       bool
	}{
		"team deleted, had a user":        {userID: oldUserID, invitations: notFound},
		"team deleted, had an invitation": {invitations: notFound},
		"invitation list fails":           {userID: oldUserID, invitations: failure(), fails: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			meta := mockUserAPI(t)
			httpmock.RegisterResponder("GET", usersURL, jsonResult(map[string]interface{}{"users": []client.User{}}))
			httpmock.RegisterResponder("GET", client.DefaultBaseURL+"/api/1/team/676971/user/111", notFound)
			httpmock.RegisterResponder("GET", client.DefaultBaseURL+"/api/1/team/676971/invites", tc.invitations)
			d := schema.TestResourceDataRaw(t, resourceTeamUser().Schema, map[string]interface{}{
				"team_id": testTeamID,
				"email":   "jane@example.com",
			})
			mustSet(d, "user_id", tc.userID)
			d.SetId(teamUserID(testTeamID, "jane@example.com"))

			diags := resourceTeamUserRead(context.Background(), d, meta)

			assert.Equal(t, tc.fails, diags.HasError())
			assert.Equal(t, tc.fails, d.Id() != "")
		})
	}
}
