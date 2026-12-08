// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mitchellh/go-homedir"

	googleoauth "golang.org/x/oauth2/google"
)

// DefaultClientScopes are the scopes the provider's resources and data sources need, and no more.
var DefaultClientScopes = []string{
	"https://www.googleapis.com/auth/admin.directory.rolemanagement",
	"https://www.googleapis.com/auth/admin.directory.user.readonly",
	"https://www.googleapis.com/auth/apps.groups.settings",
}

func init() {
	// Set descriptions to support markdown syntax, this will be used in document generation
	// and the language server.
	schema.DescriptionKind = schema.StringMarkdown

	// Customize the content of descriptions when output. For example you can add defaults on
	// to the exported descriptions if present.
	schema.SchemaDescriptionBuilder = func(s *schema.Schema) string {
		desc := s.Description
		if s.Default != nil {
			desc = fmt.Sprintf("Defaults to `%v`. ", s.Default) + desc
		}
		return strings.TrimSpace(desc)
	}
}

func New(version string) func() *schema.Provider {
	return func() *schema.Provider {
		p := &schema.Provider{
			Schema: map[string]*schema.Schema{
				"access_token": {
					Description: "A temporary [OAuth 2.0 access token] obtained from " +
						"the Google Authorization server, i.e. the `Authorization: Bearer` token used to " +
						"authenticate HTTP requests to Google Admin SDK APIs. This is an alternative to `credentials`, " +
						"and ignores the `oauth_scopes` field. If both are specified, `access_token` will be " +
						"used over the `credentials` field.",
					Type: schema.TypeString,
					DefaultFunc: schema.MultiEnvDefaultFunc([]string{
						"GOOGLE_OAUTH_ACCESS_TOKEN",
					}, nil),
					Optional: true,
				},

				"credentials": {
					Description: "Either the path to or the contents of a service account key file in JSON format " +
						"you can manage key files using the Cloud Console).  If not provided, the application default " +
						"credentials will be used.",
					Type:     schema.TypeString,
					Optional: true,
					DefaultFunc: schema.MultiEnvDefaultFunc([]string{
						"GOOGLEWORKSPACE_CREDENTIALS",
						"GOOGLEWORKSPACE_CLOUD_KEYFILE_JSON",
						"GOOGLE_CREDENTIALS",
					}, nil),
					ValidateDiagFunc: validateCredentials,
				},

				"customer_id": {
					Description: "The Workspace customer ID, such as `C01234567`, found in the Admin console under " +
						"Account settings. Defaults to `my_customer`, the API's alias for the customer of whoever the " +
						"credentials belong to. Role assignments and lookups use it; group settings don't.",
					Type: schema.TypeString,
					DefaultFunc: schema.MultiEnvDefaultFunc([]string{
						"GOOGLEWORKSPACE_CUSTOMER_ID",
					}, nil),
					Optional: true,
				},

				"impersonated_user_email": {
					Description: "An admin user for a service account to impersonate through domain-wide delegation. Leave " +
						"it unset when the credentials' own identity holds the admin roles, as with user credentials or a " +
						"service account assigned roles directly.",
					Type: schema.TypeString,
					DefaultFunc: schema.MultiEnvDefaultFunc([]string{
						"GOOGLEWORKSPACE_IMPERSONATED_USER_EMAIL",
					}, nil),
					Optional: true,
				},

				"oauth_scopes": {
					Description: "The scopes to request for a service account, with or without domain-wide delegation. " +
						"Defaults to the scopes this provider's resources need. User credentials (an `authorized_user` " +
						"ADC file) and `access_token` ignore it: their token has only the scopes chosen when it was issued.",
					Type:     schema.TypeList,
					Optional: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},

				"service_account": {
					Description: "The service account used to create the provided `access_token` if authenticating using " +
						"the `access_token` method and needing to impersonate a user. This service account will require the " +
						"GCP role `Service Account Token Creator` if needing to impersonate a user.",
					Type:     schema.TypeString,
					Optional: true,
				},
			},
			DataSourcesMap: map[string]*schema.Resource{
				"googleworkspace_role": dataSourceRole(),
				"googleworkspace_user": dataSourceUser(),
			},
			ResourcesMap: map[string]*schema.Resource{
				"googleworkspace_group_settings":  resourceGroupSettings(),
				"googleworkspace_role_assignment": resourceRoleAssignment(),
			},
		}

		p.ConfigureContextFunc = configure(version, p)

		return p
	}
}

func configure(version string, p *schema.Provider) func(context.Context, *schema.ResourceData) (interface{}, diag.Diagnostics) {
	return func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
		var diags diag.Diagnostics
		config := apiClient{}

		// Get access token
		if v, ok := d.GetOk("access_token"); ok {
			config.AccessToken = v.(string)
		}

		// Get credentials
		if v, ok := d.GetOk("credentials"); ok {
			config.Credentials = v.(string)
		}

		config.Customer = customerID(d)

		// Get impersonated user email
		if v, ok := d.GetOk("impersonated_user_email"); ok {
			config.ImpersonatedUserEmail = v.(string)
		}

		// Get scopes
		scopes := d.Get("oauth_scopes").([]interface{})
		if len(scopes) > 0 {
			config.ClientScopes = make([]string, len(scopes))
		}
		for i, scope := range scopes {
			config.ClientScopes[i] = scope.(string)
		}

		// Get service account
		if v, ok := d.GetOk("service_account"); ok {
			config.ServiceAccount = v.(string)
		}

		config.UserAgent = p.UserAgent("terraform-provider-googleworkspace", version)

		// nolint
		newCtx, _ := schema.StopContext(ctx)
		diags = config.loadAndValidate(newCtx)

		return &config, diags
	}
}

// myCustomer is the Directory API's alias for the customer of whoever the credentials belong to.
const myCustomer = "my_customer"

// customerID is the configured customer_id, or my_customer when none is set.
func customerID(d *schema.ResourceData) string {
	if v, ok := d.GetOk("customer_id"); ok {
		return v.(string)
	}
	return myCustomer
}

func validateCredentials(v interface{}, p cty.Path) diag.Diagnostics {
	var diags diag.Diagnostics

	if v == nil || v.(string) == "" {
		return diags
	}
	creds := v.(string)
	path, err := homedir.Expand(creds)
	if err != nil {
		return diag.FromErr(err)
	}
	// if this is a path and we can stat it, assume it's ok
	if _, err := os.Stat(path); err == nil {
		return diags
	}
	if _, err := googleoauth.CredentialsFromJSON(context.Background(), []byte(creds)); err != nil {
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Error,
			// Never echo the value: it's a service account key.
			Summary:       fmt.Sprintf("credentials is neither a readable file nor valid JSON credentials: %s", err),
			AttributePath: p,
		})
	}

	return diags
}
