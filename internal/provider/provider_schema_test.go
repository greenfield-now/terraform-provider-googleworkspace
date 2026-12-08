// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"reflect"
	"sort"
	"testing"
)

// The provider registers exactly the resources and data sources this fork maintains. Adding one should be deliberate.
func TestProvider_registersOnlyTheMaintainedSubset(t *testing.T) {
	p := New("test")()

	wantResources := []string{"googleworkspace_group_settings", "googleworkspace_role_assignment"}
	if got := sortedKeys(p.ResourcesMap); !reflect.DeepEqual(got, wantResources) {
		t.Errorf("resources: got %v, want %v", got, wantResources)
	}
	wantDataSources := []string{"googleworkspace_role", "googleworkspace_user"}
	if got := sortedKeys(p.DataSourcesMap); !reflect.DeepEqual(got, wantDataSources) {
		t.Errorf("data sources: got %v, want %v", got, wantDataSources)
	}
}

// The default scopes are the narrowest set the resources need. Widening them makes every service account delegate more.
func TestDefaultClientScopes(t *testing.T) {
	want := []string{
		"https://www.googleapis.com/auth/admin.directory.rolemanagement",
		"https://www.googleapis.com/auth/admin.directory.user.readonly",
		"https://www.googleapis.com/auth/apps.groups.settings",
	}
	if !reflect.DeepEqual(DefaultClientScopes, want) {
		t.Fatalf("got %v, want %v", DefaultClientScopes, want)
	}
}

// The user lookup returns identifying fields only, and takes exactly one of id or primary_email.
func TestDataSourceUser_schema(t *testing.T) {
	s := dataSourceUser().Schema

	want := []string{"id", "is_admin", "primary_email", "suspended"}
	if got := sortedKeys(s); !reflect.DeepEqual(got, want) {
		t.Fatalf("attributes: got %v, want %v", got, want)
	}
	for _, k := range []string{"id", "primary_email"} {
		if !s[k].Optional || !s[k].Computed || !reflect.DeepEqual(s[k].ExactlyOneOf, []string{"id", "primary_email"}) {
			t.Errorf("%s must be optional, computed and exactly one of id and primary_email", k)
		}
	}
	for _, k := range []string{"is_admin", "suspended"} {
		if s[k].Optional || !s[k].Computed {
			t.Errorf("%s must be computed only", k)
		}
	}
}

// The role lookup takes a name and computes everything else.
func TestDataSourceRole_schema(t *testing.T) {
	s := dataSourceRole().Schema

	want := []string{"description", "etag", "id", "is_super_admin_role", "is_system_role", "name", "privileges"}
	if got := sortedKeys(s); !reflect.DeepEqual(got, want) {
		t.Fatalf("attributes: got %v, want %v", got, want)
	}
	if !s["name"].Required {
		t.Error("name must be required")
	}
	for k, v := range s {
		if k != "name" && (v.Optional || v.Required || !v.Computed) {
			t.Errorf("%s must be computed only", k)
		}
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
