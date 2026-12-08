// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"google.golang.org/api/groupssettings/v1"
)

const fakeGroupEmail = "new-group@example.com"

// fakeGroupsSettings is a local Groups Settings API whose group answers 404 to its first notFoundPuts writes, the way a
// group created moments ago does, and then behaves normally.
type fakeGroupsSettings struct {
	srv       *httptest.Server
	notFounds int32
	// deleted makes the group answer 404 to reads too, the way a group deleted outside OpenTofu does.
	deleted atomic.Bool
}

func newFakeGroupsSettings(t *testing.T, notFoundPuts int32) *fakeGroupsSettings {
	t.Helper()
	const etag = `"etag-1"`
	f := &fakeGroupsSettings{}
	var puts int32

	group := map[string]string{"kind": "groupsSettings#groups", "email": fakeGroupEmail}
	// The API returns booleans as "true" or "false" strings, and the read parses every one of them.
	for _, field := range []string{"allowExternalMembers", "allowWebPosting", "isArchived", "archiveOnly",
		"includeCustomFooter", "sendMessageDenyNotification", "membersCanPostAsTheGroup", "includeInGlobalAddressList",
		"customRolesEnabledForSettingsToBeMerged", "enableCollaborativeInbox"} {
		group[field] = "false"
	}

	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			if atomic.AddInt32(&puts, 1) <= notFoundPuts {
				atomic.AddInt32(&f.notFounds, 1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"code":404,"message":"Resource Not Found: groupKey"}}`))
				return
			}
		case http.MethodGet:
			if f.deleted.Load() {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"code":404,"message":"Resource Not Found: groupKey"}}`))
				return
			}
			if r.Header.Get("If-None-Match") == etag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Etag", etag)
		_ = json.NewEncoder(w).Encode(group)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeGroupsSettings) client() *apiClient {
	return &apiClient{client: f.srv.Client(), groupsSettingsEndpoint: f.srv.URL + "/groups/v1/groups/"}
}

// A group created in the same apply answers 404 for a while. Create and update (which runs when email moves to such a
// group) must keep trying until the group shows up, instead of failing on the first 404.
func TestResourceGroupSettings_retriesWhileGroupNotFound(t *testing.T) {
	for name, write := range map[string]func(context.Context, *schema.ResourceData, interface{}) diag.Diagnostics{
		"create": resourceGroupSettingsCreate,
		"update": resourceGroupSettingsUpdate,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFakeGroupsSettings(t, 2)
			d := schema.TestResourceDataRaw(t, resourceGroupSettings().Schema, map[string]interface{}{"email": fakeGroupEmail})

			if diags := write(context.Background(), d, f.client()); diags.HasError() {
				t.Fatalf("%s failed: %v", name, diags)
			}
			if got := atomic.LoadInt32(&f.notFounds); got != 2 {
				t.Fatalf("expected %s to retry through 2 not-found responses, got %d", name, got)
			}
			if d.Id() != fakeGroupEmail {
				t.Fatalf("expected ID %q, got %q", fakeGroupEmail, d.Id())
			}
		})
	}
}

// The retry stops at the timeout it's given, which create and update each take from their own configured timeout.
func TestWriteGroupSettings_stopsAtTheGivenTimeout(t *testing.T) {
	f := newFakeGroupsSettings(t, 1<<30)
	svc, diags := f.client().NewGroupsSettingsService()
	if diags.HasError() {
		t.Fatalf("building the service failed: %v", diags)
	}

	start := time.Now()
	_, err := writeGroupSettings(context.Background(), svc.Groups, fakeGroupEmail, &groupssettings.Groups{}, 2*time.Second)
	if !isNotFound(err) {
		t.Fatalf("expected the last 404 once the timeout passed, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 15*time.Second {
		t.Fatalf("expected the retry to stop near its 2s timeout, took %s", elapsed)
	}
}

// Settings whose group was deleted outside OpenTofu leave state on refresh, so the next plan recreates them instead of
// failing on the 404. Right after create, the same 404 fails the apply.
func TestResourceGroupSettingsRead_deletedGroup(t *testing.T) {
	t.Run("on refresh", func(t *testing.T) {
		f := newFakeGroupsSettings(t, 0)
		f.deleted.Store(true)
		d := schema.TestResourceDataRaw(t, resourceGroupSettings().Schema, map[string]interface{}{"email": fakeGroupEmail})
		d.SetId(fakeGroupEmail)

		if diags := resourceGroupSettingsRead(context.Background(), d, f.client()); diags.HasError() {
			t.Fatalf("expected no error for a deleted group, got %v", diags)
		}
		if d.Id() != "" {
			t.Fatalf("expected the settings to leave state, ID is still %q", d.Id())
		}
	})

	t.Run("right after create", func(t *testing.T) {
		f := newFakeGroupsSettings(t, 0)
		f.deleted.Store(true)
		d := schema.TestResourceDataRaw(t, resourceGroupSettings().Schema, map[string]interface{}{"email": fakeGroupEmail})
		d.SetId(fakeGroupEmail)
		d.MarkNewResource()

		if diags := resourceGroupSettingsRead(context.Background(), d, f.client()); !diags.HasError() {
			t.Fatal("expected a 404 right after create to fail")
		}
	})
}
