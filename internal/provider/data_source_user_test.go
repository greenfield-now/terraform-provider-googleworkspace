// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// Looks up the existing user in GOOGLEWORKSPACE_TEST_USER_EMAIL by email, then by the ID that lookup returned.
func TestAccDataSourceUser_byEmailAndId(t *testing.T) {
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
				Config: testAccDataSourceUser(map[string]interface{}{"userEmail": userEmail}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_user.by_email", "primary_email", userEmail),
					resource.TestCheckResourceAttrSet("data.googleworkspace_user.by_email", "id"),
					resource.TestCheckResourceAttrPair("data.googleworkspace_user.by_id", "primary_email", "data.googleworkspace_user.by_email", "primary_email"),
					resource.TestCheckResourceAttrPair("data.googleworkspace_user.by_id", "id", "data.googleworkspace_user.by_email", "id"),
				),
			},
		},
	})
}

func testAccDataSourceUser(data map[string]interface{}) string {
	return Nprintf(`
data "googleworkspace_user" "by_email" {
  primary_email = "%{userEmail}"
}

data "googleworkspace_user" "by_id" {
  id = data.googleworkspace_user.by_email.id
}
`, data)
}
