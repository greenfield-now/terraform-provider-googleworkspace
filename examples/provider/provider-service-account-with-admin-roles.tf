# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

# Auth method: Admin roles applied directly to a service account
provider "googleworkspace" {
  credentials = "/path/to/service-account-key.json"
  customer_id = "C01234567"
  oauth_scopes = [
    "https://www.googleapis.com/auth/admin.directory.rolemanagement",
    "https://www.googleapis.com/auth/apps.groups.settings",
    # include scopes as needed
  ]
}