// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
	googleoauth "golang.org/x/oauth2/google"
)

// User credentials from `gcloud auth application-default login` bill API calls to the ADC file's quota_project_id,
// which Google reads from the X-Goog-User-Project header. SetupClient must keep it.
func TestSetupClient_sendsQuotaProjectFromCredentials(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_QUOTA_PROJECT", "")

	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Goog-User-Project")
	}))
	defer srv.Close()

	creds := &googleoauth.Credentials{
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
		JSON:        []byte(`{"type":"authorized_user","quota_project_id":"my-quota-project"}`),
	}
	c := &apiClient{}
	if diags := c.SetupClient(context.Background(), creds); diags.HasError() {
		t.Fatalf("SetupClient failed: %v", diags)
	}

	resp, err := c.client.Get(srv.URL)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()

	if got != "my-quota-project" {
		t.Fatalf("expected X-Goog-User-Project my-quota-project, got %q", got)
	}
}
