package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/felrfn/hanabi/pkg/sqlite"
)

func TestCheckCacheAndDismiss(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "hanabi.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	rec := sqlite.SetupRecord{WorkspaceID: "ws", Workspace: "Test", AdminID: "admin", Username: "admin", PasswordHash: "hash", MediaRoot: t.TempDir()}
	if err := store.CreateInitial(ctx, rec, time.Now()); err != nil {
		t.Fatal(err)
	}
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != "/repos/acme/hanabi/releases/latest" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("If-None-Match") == `"etag-1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"etag-1"`)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v1.2.0","body":"New changes","html_url":"https://example.com/release","draft":false,"prerelease":false}`))
	}))
	defer server.Close()
	svc := NewService(store, "acme/hanabi")
	svc.SetAPIBase(server.URL)
	svc.SetInterval(time.Hour)

	status, err := svc.Status(ctx, "ws", "v1.0.0")
	if err != nil || status.UpdateAvailable || status.Dismissed {
		t.Fatalf("initial status: %+v %v", status, err)
	}
	status, err = svc.Check(ctx, "ws", "v1.0.0", true)
	if err != nil {
		t.Fatal(err)
	}
	if !status.UpdateAvailable || status.LatestVersion != "v1.2.0" || requests != 1 {
		t.Fatalf("after check: %+v requests=%d", status, requests)
	}
	status, err = svc.Check(ctx, "ws", "v1.0.0", true)
	if err != nil || !status.UpdateAvailable || requests != 2 {
		t.Fatalf("cached check: %+v requests=%d err=%v", status, requests, err)
	}
	if _, err := svc.Dismiss(ctx, "ws", "v1.2.0"); err != nil {
		t.Fatal(err)
	}
	status, err = svc.Status(ctx, "ws", "v1.0.0")
	if err != nil || status.UpdateAvailable || !status.Dismissed {
		t.Fatalf("dismissed status: %+v %v", status, err)
	}
}
