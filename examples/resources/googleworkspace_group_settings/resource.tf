# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

resource "google_cloud_identity_group" "sales" {
  parent = "customers/C01234567"
  labels = { "cloudidentity.googleapis.com/groups.discussion_forum" = "" }

  group_key {
    id = "sales@example.com"
  }
}

resource "googleworkspace_group_settings" "sales" {
  email = google_cloud_identity_group.sales.group_key[0].id

  allow_external_members = false

  who_can_join            = "INVITED_CAN_JOIN"
  who_can_view_membership = "ALL_MANAGERS_CAN_VIEW"
  who_can_post_message    = "ALL_MEMBERS_CAN_POST"
}
