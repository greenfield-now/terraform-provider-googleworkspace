# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

data "googleworkspace_role" "groups_admin" {
  name = "_GROUPS_ADMIN_ROLE"
}

output "groups_admin_role_id" {
  value = data.googleworkspace_role.groups_admin.id
}
