// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceUser looks up a user's ID by email (or confirms an ID), so that a role assignment can name its user by
// email. It reads only identifying fields, unlike upstream's full user schema.
func dataSourceUser() *schema.Resource {
	return &schema.Resource{
		Description: "Looks up a user by primary email or ID. Needs the " +
			"`https://www.googleapis.com/auth/admin.directory.user.readonly` scope (or a broader user scope).",

		ReadContext: dataSourceUserRead,

		Schema: map[string]*schema.Schema{
			"id": {
				Description:  "The user's unique ID.",
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"id", "primary_email"},
			},
			"primary_email": {
				Description:  "The user's primary email address.",
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"id", "primary_email"},
			},
			"is_admin": {
				Description: "Whether the user is a super admin.",
				Type:        schema.TypeBool,
				Computed:    true,
			},
			"suspended": {
				Description: "Whether the user is suspended.",
				Type:        schema.TypeBool,
				Computed:    true,
			},
		},
	}
}

func dataSourceUserRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient)

	directoryService, diags := client.NewDirectoryService()
	if diags.HasError() {
		return diags
	}

	usersService, diags := GetUsersService(directoryService)
	if diags.HasError() {
		return diags
	}

	key := d.Get("id").(string)
	if key == "" {
		key = d.Get("primary_email").(string)
	}

	user, err := usersService.Get(key).Fields("id", "primaryEmail", "isAdmin", "suspended").Context(ctx).Do()
	if err != nil {
		return diag.FromErr(err)
	}
	if user == nil {
		return diag.Errorf("No user was returned for %s.", key)
	}

	d.SetId(user.Id)
	d.Set("id", user.Id)
	d.Set("primary_email", user.PrimaryEmail)
	d.Set("is_admin", user.IsAdmin)
	d.Set("suspended", user.Suspended)

	return diags
}
