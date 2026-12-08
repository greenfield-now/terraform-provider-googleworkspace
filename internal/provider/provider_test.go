// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const testFakeCredentialsPath = "./test-data/fake-creds.json"

// providerFactories are used to instantiate a provider during acceptance testing.
// The factory function will be invoked for every Terraform CLI command executed
// to create a provider server to which the CLI can reattach.
var providerFactories = map[string]func() (*schema.Provider, error){
	"googleworkspace": func() (*schema.Provider, error) {
		return New("dev")(), nil
	},
}

var credsEnvVars = []string{
	"GOOGLEWORKSPACE_CREDENTIALS",
	"GOOGLEWORKSPACE_CLOUD_KEYFILE_JSON",
	"GOOGLEWORKSPACE_USE_DEFAULT_CREDENTIALS",
	"GOOGLE_CREDENTIALS",
}

func getTestCredsFromEnv() string {
	// Return empty string if GOOGLEWORKSPACE_USE_DEFAULT_CREDENTIALS is set to true.
	if os.Getenv("GOOGLEWORKSPACE_USE_DEFAULT_CREDENTIALS") == "true" {
		return ""
	}
	return multiEnvSearch(credsEnvVars)
}

func getTestCustomerFromEnv() string {
	return os.Getenv("GOOGLEWORKSPACE_CUSTOMER_ID")
}

func TestProvider(t *testing.T) {
	if err := New("dev")().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

// testAccPreCheck ensures at least one of the credentials env variables is set.
func testAccPreCheck(t *testing.T) {
	// You can add code here to run prior to any test case execution, for example assertions
	// about the appropriate environment variables being set are common to see in a pre-check
	// function.

	if v := multiEnvSearch(credsEnvVars); v == "" {
		t.Fatalf("One of %s must be set for acceptance tests", strings.Join(credsEnvVars, ", "))
	}
}

func multiEnvSearch(ks []string) string {
	for _, k := range ks {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

// checkDiags will check to see if any of the diags have type error, and if so, they will return the first
// error. It will print warnings until it hits an error.
func checkDiags(diags diag.Diagnostics) error {
	if diags.HasError() {
		for _, d := range diags {
			if d.Severity == diag.Error {
				return fmt.Errorf("Error: %s (%s)", d.Summary, d.Detail)
			}

			fmt.Println("Warning: ", d.Detail)
		}
	}

	return nil
}

// googleProviderForFixtures supplies the google provider, which creates the groups that acceptance tests configure. This
// provider no longer manages groups themselves: Greenfield creates them with google_cloud_identity_group. The google
// provider reads its own credentials and quota project (GOOGLE_APPLICATION_CREDENTIALS, GOOGLE_PROJECT and so on).
var googleProviderForFixtures = map[string]resource.ExternalProvider{
	"google": {Source: "hashicorp/google"},
}

// getTestUserFromEnv names an existing user that acceptance tests look up and assign roles to. This provider no longer
// manages users, so tests use one that already exists, ideally a dedicated test account with no other roles.
func getTestUserFromEnv() string {
	return os.Getenv("GOOGLEWORKSPACE_TEST_USER_EMAIL")
}

func TestCustomerID(t *testing.T) {
	providerSchema := New("test")().Schema
	t.Setenv("GOOGLEWORKSPACE_CUSTOMER_ID", "")

	unset := schema.TestResourceDataRaw(t, providerSchema, map[string]interface{}{})
	if got := customerID(unset); got != "my_customer" {
		t.Fatalf("without customer_id, expected my_customer, got %q", got)
	}

	set := schema.TestResourceDataRaw(t, providerSchema, map[string]interface{}{"customer_id": "C01234567"})
	if got := customerID(set); got != "C01234567" {
		t.Fatalf("with customer_id, expected C01234567, got %q", got)
	}
}

// A malformed credentials value is usually a pasted service account key, so the error must not repeat it.
func TestValidateCredentials_doesNotEchoTheValue(t *testing.T) {
	secret := `{"type":"service_account","private_key":"-----BEGIN PRIVATE KEY-----\nSECRET-KEY-MATERIAL`
	diags := validateCredentials(secret, nil)
	if !diags.HasError() {
		t.Fatal("expected malformed credentials to be rejected")
	}
	for _, d := range diags {
		if strings.Contains(d.Summary+d.Detail, "SECRET-KEY-MATERIAL") {
			t.Fatalf("error repeats the credentials value: %q", d.Summary)
		}
	}
}
