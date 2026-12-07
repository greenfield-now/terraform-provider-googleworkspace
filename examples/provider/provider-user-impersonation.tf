# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

# Auth method: Domain-wide delegation and user impersonation
provider "googleworkspace" {
  credentials             = "/path/to/service-account-key.json"
  customer_id             = "C01234567"
  impersonated_user_email = "impersonated@example.com"
  oauth_scopes = [
    "https://www.googleapis.com/auth/admin.directory.rolemanagement",
    "https://www.googleapis.com/auth/apps.groups.settings",
    # include scopes as needed
  ]
}