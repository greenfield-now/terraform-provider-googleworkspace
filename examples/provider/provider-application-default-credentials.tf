# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

# Auth method: Application Default Credentials for a user who holds the admin roles. A user token carries only the
# scopes chosen at login, and the provider ignores oauth_scopes for it, so log in with the scopes you need:
#
#   gcloud auth application-default login --scopes=openid,https://www.googleapis.com/auth/userinfo.email,\
#     https://www.googleapis.com/auth/admin.directory.rolemanagement,\
#     https://www.googleapis.com/auth/admin.directory.user.readonly,\
#     https://www.googleapis.com/auth/apps.groups.settings
#   gcloud auth application-default set-quota-project my-quota-project
provider "googleworkspace" {
  customer_id = "C01234567"
}
