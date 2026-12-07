// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// Assigns Groups Admin, customer-wide, to the existing user in GOOGLEWORKSPACE_TEST_USER_EMAIL, then removes it. Use a
// dedicated test user: the test grants it Groups Admin while it runs.
func TestAccResourceRoleAssignment_basic(t *testing.T) {
	t.Parallel()

	userEmail := getTestUserFromEnv()
	if userEmail == "" {
		t.Skip("GOOGLEWORKSPACE_TEST_USER_EMAIL needs to be set to run this test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRoleAssignment_basic(map[string]interface{}{"userEmail": userEmail}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_role_assignment.test", "scope_type", "CUSTOMER"),
					resource.TestCheckResourceAttrPair("googleworkspace_role_assignment.test", "assigned_to", "data.googleworkspace_user.test", "id"),
					resource.TestCheckResourceAttrPair("googleworkspace_role_assignment.test", "role_id", "data.googleworkspace_role.test", "id"),
				),
			},
			{
				ResourceName:            "googleworkspace_role_assignment.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}

func testAccRoleAssignment_basic(data map[string]interface{}) string {
	return Nprintf(`
data "googleworkspace_user" "test" {
  primary_email = "%{userEmail}"
}

data "googleworkspace_role" "test" {
  name = "_GROUPS_ADMIN_ROLE"
}

resource "googleworkspace_role_assignment" "test" {
  role_id     = data.googleworkspace_role.test.id
  assigned_to = data.googleworkspace_user.test.id
}
`, data)
}
