// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"context"
	"errors"
	"strconv"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	directory "google.golang.org/api/admin/directory/v1"
)

// errRoleFound stops role pagination once the named role turns up.
var errRoleFound = errors.New("role was found")

func dataSourceRole() *schema.Resource {
	return &schema.Resource{
		Description: "Looks up an admin role, such as a pre-defined one like `_GROUPS_ADMIN_ROLE`, by name. Needs the " +
			"`https://www.googleapis.com/auth/admin.directory.rolemanagement` scope.",

		ReadContext: dataSourceRoleRead,

		Schema: map[string]*schema.Schema{
			"name": {
				Description: "Name of the role.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"id": {
				Description: "ID of the role.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"description": {
				Description: "A short description of the role.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"privileges": {
				Description: "The set of privileges that are granted to this role.",
				Type:        schema.TypeSet,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"service_id": {
							Description: "The obfuscated ID of the service this privilege is for.",
							Type:        schema.TypeString,
							Computed:    true,
						},
						"privilege_name": {
							Description: "The name of the privilege.",
							Type:        schema.TypeString,
							Computed:    true,
						},
					},
				},
			},
			"is_system_role": {
				Description: "Returns true if this is a pre-defined system role.",
				Type:        schema.TypeBool,
				Computed:    true,
			},
			"is_super_admin_role": {
				Description: "Returns true if the role is a super admin role.",
				Type:        schema.TypeBool,
				Computed:    true,
			},
			"etag": {
				Description: "ETag of the resource.",
				Type:        schema.TypeString,
				Computed:    true,
			},
		},
	}
}

func dataSourceRoleRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient)

	directoryService, diags := client.NewDirectoryService()
	if diags.HasError() {
		return diags
	}

	rolesService, diags := GetRolesService(directoryService)
	if diags.HasError() {
		return diags
	}

	name := d.Get("name").(string)
	var role *directory.Role
	if err := rolesService.List(client.Customer).Pages(ctx, func(roles *directory.Roles) error {
		for _, r := range roles.Items {
			if r.RoleName == name {
				role = r
				return errRoleFound
			}
		}
		return nil
	}); err != nil && !errors.Is(err, errRoleFound) {
		return diag.FromErr(err)
	}

	if role == nil {
		return diag.Errorf("No role with name %q", name)
	}

	return setRole(d, role)
}

func setRole(d *schema.ResourceData, role *directory.Role) diag.Diagnostics {
	var diags diag.Diagnostics

	d.SetId(strconv.FormatInt(role.RoleId, 10))
	d.Set("name", role.RoleName)
	d.Set("description", role.RoleDescription)
	d.Set("is_system_role", role.IsSystemRole)
	d.Set("is_super_admin_role", role.IsSuperAdminRole)
	d.Set("etag", role.Etag)

	privileges := make([]interface{}, len(role.RolePrivileges))
	for i, priv := range role.RolePrivileges {
		privileges[i] = map[string]interface{}{
			"service_id":     priv.ServiceId,
			"privilege_name": priv.PrivilegeName,
		}
	}
	if err := d.Set("privileges", privileges); err != nil {
		diags = append(diags, diag.Diagnostic{
			Severity:      diag.Error,
			Summary:       "Error setting attribute",
			Detail:        err.Error(),
			AttributePath: cty.IndexStringPath("privileges"),
		})
	}

	return diags
}
