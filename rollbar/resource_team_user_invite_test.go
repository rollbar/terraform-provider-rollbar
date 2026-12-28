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

// TestResourceTeamUserCancelInvitation checks that destroying a
// rollbar_team_user cancels a pending invitation, also when the email in the
// config has capital letters.
func TestResourceTeamUserCancelInvitation(t *testing.T) {
	const (
		teamID   = 676971
		api      = client.DefaultBaseURL + "/api/1"
		teamPath = api + "/team/676971/invites"
	)
	invitation := client.Invitation{ID: 7, TeamID: teamID, ToEmail: "jane@example.com", Status: "pending"}

	for _, email := range []string{"jane@example.com", "Jane@Example.com"} {
		t.Run(email, func(t *testing.T) {
			c := client.NewTestClient(client.DefaultBaseURL, "token")
			httpmock.ActivateNonDefault(c.Resty.GetClient())
			defer httpmock.DeactivateAndReset()
			httpmock.RegisterResponder("GET", api+"/users", okResponder(map[string]interface{}{"users": []client.User{}}))
			httpmock.RegisterResponderWithQuery("GET", teamPath, "page=1", okResponder([]client.Invitation{invitation}))
			httpmock.RegisterResponderWithQuery("GET", teamPath, "page=2", okResponder([]client.Invitation{}))
			httpmock.RegisterResponder("DELETE", api+"/invite/7", okResponder(nil))
			httpmock.RegisterResponder("DELETE", api+"/invite/0", httpmock.NewJsonResponderOrPanic(
				http.StatusBadRequest, client.ErrorResult{Err: 1, Message: "Invalid or missing invite id"}))

			d := schema.TestResourceDataRaw(t, resourceTeamUser().Schema, map[string]interface{}{
				"team_id": teamID,
				"email":   email,
			})
			mustSet(d, "invite_id", invitation.ID)
			d.SetId(teamUserID(teamID, email))
			meta := map[string]*client.RollbarAPIClient{schemaKeyToken: c}

			// Terraform refreshes the resource before it destroys it
			assert.False(t, resourceTeamUserRead(context.Background(), d, meta).HasError())
			assert.Equal(t, invitation.ID, d.Get("invite_id"))
			assert.False(t, resourceTeamUserDelete(context.Background(), d, meta).HasError())
			assert.Equal(t, 1, httpmock.GetCallCountInfo()["DELETE "+api+"/invite/7"])
		})
	}
}

func okResponder(result interface{}) httpmock.Responder {
	return httpmock.NewJsonResponderOrPanic(http.StatusOK, map[string]interface{}{"err": 0, "result": result})
}
