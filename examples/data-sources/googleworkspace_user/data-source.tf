# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

data "googleworkspace_user" "iac" {
  primary_email = "iac-admin@example.com"
}

output "iac_user_id" {
  value = data.googleworkspace_user.iac.id
}
