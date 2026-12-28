package test2

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// TestAccResourceTeamUser_createRegistered tests creating, importing and destroying a new rollbar_team_user
// resource with a registered user. It is here, and not parallel, because the
// rollbar_user tests move the same registered user between teams.
func (s *AccSuite) TestAccResourceTeamUser_createRegistered() {
	rn := "rollbar_team_user.test_team_user"
	// language=hcl
	tmpl := `
		resource "rollbar_team" "test_team" {
			name = "%s-team-0"
		}

		resource "rollbar_team_user" "test_team_user" {
			team_id = rollbar_team.test_team.id
			# This email already has an account.  
			# https://github.com/rollbar/terraform-provider-rollbar/issues/91
			email = "terraform-provider-test@rollbar.com"
		}
	`
	config := fmt.Sprintf(tmpl, s.randName)
	resource.Test(s.T(), resource.TestCase{
		PreCheck:     func() { s.preCheck() },
		Providers:    s.providers,
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					s.checkResourceStateSanity(rn),
					resource.TestCheckResourceAttrSet(rn, "team_id"),
					resource.TestCheckResourceAttr(rn, "email", "terraform-provider-test@rollbar.com"),
					resource.TestCheckResourceAttr(rn, "invite_id", "0"),
					resource.TestCheckResourceAttrSet(rn, "user_id"),
				),
			},
			{
				ResourceName:      rn,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
