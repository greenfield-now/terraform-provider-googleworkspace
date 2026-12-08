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

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// A group created in the same apply answers 404 from the Groups Settings API for a while. Create must keep trying
// until the group shows up, instead of failing on the first 404.
func TestResourceGroupSettingsCreate_retriesWhileGroupNotFound(t *testing.T) {
	const email = "new-group@example.com"
	const etag = `"etag-1"`
	var puts, notFounds int32

	group := map[string]string{"kind": "groupsSettings#groups", "email": email}
	// The API returns booleans as "true" or "false" strings, and the read parses every one of them.
	for _, field := range []string{"allowExternalMembers", "allowWebPosting", "isArchived", "archiveOnly",
		"includeCustomFooter", "sendMessageDenyNotification", "membersCanPostAsTheGroup", "includeInGlobalAddressList",
		"customRolesEnabledForSettingsToBeMerged", "enableCollaborativeInbox"} {
		group[field] = "false"
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			if atomic.AddInt32(&puts, 1) <= 2 {
				atomic.AddInt32(&notFounds, 1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"code":404,"message":"Resource Not Found: groupKey"}}`))
				return
			}
		case http.MethodGet:
			if r.Header.Get("If-None-Match") == etag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Etag", etag)
		_ = json.NewEncoder(w).Encode(group)
	}))
	defer srv.Close()

	client := &apiClient{client: srv.Client(), groupsSettingsEndpoint: srv.URL + "/groups/v1/groups/"}
	d := schema.TestResourceDataRaw(t, resourceGroupSettings().Schema, map[string]interface{}{"email": email})

	if diags := resourceGroupSettingsCreate(context.Background(), d, client); diags.HasError() {
		t.Fatalf("create failed: %v", diags)
	}
	if got := atomic.LoadInt32(&notFounds); got != 2 {
		t.Fatalf("expected create to retry through 2 not-found responses, got %d", got)
	}
	if d.Id() != email {
		t.Fatalf("expected ID %q, got %q", email, d.Id())
	}
}
