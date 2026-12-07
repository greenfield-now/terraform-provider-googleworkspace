# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

# Auth method: Application Default Credentials for a user who holds the admin roles itself, such as
# `gcloud auth application-default login --scopes=...` with the scopes below.
provider "googleworkspace" {
  customer_id = "C01234567"
  oauth_scopes = [
    "https://www.googleapis.com/auth/cloud-platform",
    "https://www.googleapis.com/auth/admin.directory.rolemanagement",
    "https://www.googleapis.com/auth/admin.directory.user.readonly",
    "https://www.googleapis.com/auth/apps.groups.settings",
  ]
}
