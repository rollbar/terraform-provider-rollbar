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
