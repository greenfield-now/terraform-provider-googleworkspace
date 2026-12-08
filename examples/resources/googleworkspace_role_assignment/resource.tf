# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

data "googleworkspace_user" "iac" {
  primary_email = "iac-admin@example.com"
}

data "googleworkspace_role" "groups_admin" {
  name = "_GROUPS_ADMIN_ROLE"
}

# Groups Admin across the whole customer, so iac-admin can manage every group and its members.
resource "googleworkspace_role_assignment" "iac_groups_admin" {
  role_id     = data.googleworkspace_role.groups_admin.id
  assigned_to = data.googleworkspace_user.iac.id
}
