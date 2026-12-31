package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/felrfn/hanabi/internal/api"
	"github.com/felrfn/hanabi/internal/config"
	"github.com/felrfn/hanabi/internal/web"
	"github.com/felrfn/hanabi/pkg/accounts"
	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/content"
	"github.com/felrfn/hanabi/pkg/credentials"
	"github.com/felrfn/hanabi/pkg/media"
	"github.com/felrfn/hanabi/pkg/moderation"
	"github.com/felrfn/hanabi/pkg/publishing"
	"github.com/felrfn/hanabi/pkg/setup"
	"github.com/felrfn/hanabi/pkg/sqlite"
	"github.com/felrfn/hanabi/pkg/tasks"
	"github.com/felrfn/hanabi/pkg/update"
)

func newSetupTestServer(t *testing.T, cfg config.Config) (*httptest.Server, *sqlite.Store, *credentials.Vault, func(string, string, any, string) (int, map[string]any)) {
	t.Helper()
	for _, dir := range []string{cfg.DataDir, cfg.ConfigDir, cfg.MediaRoot} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	vault := credentials.NewVault(cfg.CredentialKeyFile)
	sessions := auth.NewSessionManager(bytes.Repeat([]byte("s"), 32), false)
	server := httptest.NewServer(api.NewServer(
		cfg, store, setup.NewService(store), auth.NewService(store),
		accounts.NewService(store, vault), content.NewService(store), media.NewService(store),
		moderation.NewService(store), publishing.NewService(store), tasks.NewService(store), update.NewService(store, ""),
		vault, sessions, web.New(), "test",
	).Router())
	t.Cleanup(server.Close)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	doJSON := func(method, path string, body any, csrf string) (int, map[string]any) {
		t.Helper()
		var reader io.Reader
		if body != nil {
			payload, _ := json.Marshal(body)
			reader = bytes.NewReader(payload)
		}
		req, _ := http.NewRequest(method, server.URL+path, reader)
		req.Header.Set("Content-Type", "application/json")
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var decoded map[string]any
		data, _ := io.ReadAll(resp.Body)
		if len(data) > 0 {
			_ = json.Unmarshal(data, &decoded)
		}
		return resp.StatusCode, decoded
	}
	return server, store, vault, doJSON
}

func testConfig(dir string) config.Config {
	return config.Config{
		ListenAddr:        "127.0.0.1:0",
		DataDir:           filepath.Join(dir, "data"),
		ConfigDir:         filepath.Join(dir, "config"),
		ConfigFile:        filepath.Join(dir, "config", "config.yaml"),
		DatabasePath:      filepath.Join(dir, "data", "hanabi.db"),
		MediaRoot:         filepath.Join(dir, "data", "media"),
		CredentialKeyFile: filepath.Join(dir, "config", "credential.key"),
	}
}

func TestSetupBrowseEndpoint(t *testing.T) {
	cfg := testConfig(t.TempDir())
	_, _, _, doJSON := newSetupTestServer(t, cfg)
	root := t.TempDir()
	subdir := filepath.Join(root, "photos")
	if err := os.MkdirAll(subdir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	status, body := doJSON("GET", "/api/v1/setup/browse?path="+url.QueryEscape(root), nil, "")
	if status != http.StatusOK || body["path"] != root {
		t.Fatalf("browse: %d %v", status, body)
	}
	directories := body["directories"].([]any)
	if len(directories) != 1 {
		t.Fatalf("directories = %v", directories)
	}
	entry := directories[0].(map[string]any)
	if entry["name"] != "photos" || entry["path"] != subdir {
		t.Fatalf("entry = %v", entry)
	}

	status, body = doJSON("GET", "/api/v1/setup/browse?path=relative", nil, "")
	if status != http.StatusBadRequest || body["error"].(map[string]any)["code"] != "browse_invalid_path" {
		t.Fatalf("relative path: %d %v", status, body)
	}
	status, body = doJSON("GET", "/api/v1/setup/browse?path="+url.QueryEscape(filepath.Join(root, "missing")), nil, "")
	if status != http.StatusNotFound || body["error"].(map[string]any)["code"] != "browse_not_found" {
		t.Fatalf("missing path: %d %v", status, body)
	}
	status, body = doJSON("GET", "/api/v1/setup/browse?path="+url.QueryEscape(filepath.Join(root, "note.txt")), nil, "")
	if status != http.StatusBadRequest || body["error"].(map[string]any)["code"] != "browse_not_directory" {
		t.Fatalf("file path: %d %v", status, body)
	}

	status, body = doJSON("POST", "/api/v1/setup", map[string]any{
		"workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": cfg.MediaRoot, "credential_key_file": cfg.CredentialKeyFile,
	}, "")
	if status != http.StatusCreated {
		t.Fatalf("setup: %d %v", status, body)
	}
	status, body = doJSON("GET", "/api/v1/setup/browse?path="+url.QueryEscape(root), nil, "")
	if status != http.StatusConflict || body["error"].(map[string]any)["code"] != "setup_completed" {
		t.Fatalf("browse after setup: %d %v", status, body)
	}
}

func TestSetupRejectsUnsafePathOverride(t *testing.T) {
	cfg := testConfig(t.TempDir())
	_, _, _, doJSON := newSetupTestServer(t, cfg)
	status, body := doJSON("POST", "/api/v1/setup", map[string]any{
		"workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": cfg.DataDir, "credential_key_file": cfg.CredentialKeyFile,
	}, "")
	if status != http.StatusBadRequest || body["error"].(map[string]any)["code"] != "setup_invalid_path" {
		t.Fatalf("unsafe media root: %d %v", status, body)
	}
	status, body = doJSON("POST", "/api/v1/setup", map[string]any{
		"workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": "relative-media", "credential_key_file": cfg.CredentialKeyFile,
	}, "")
	if status != http.StatusBadRequest || body["error"].(map[string]any)["code"] != "setup_invalid_path" {
		t.Fatalf("relative media root: %d %v", status, body)
	}
}

func TestSetupCustomPathsPersistAndReset(t *testing.T) {
	dir := t.TempDir()
	cfg := testConfig(dir)
	_, store, vault, doJSON := newSetupTestServer(t, cfg)
	customMedia := filepath.Join(dir, "chosen", "media")
	customKey := filepath.Join(dir, "chosen-config", "credential.key")

	status, body := doJSON("POST", "/api/v1/setup", map[string]any{
		"workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": customMedia, "credential_key_file": customKey,
	}, "")
	if status != http.StatusCreated {
		t.Fatalf("custom setup: %d %v", status, body)
	}
	if _, err := os.Stat(customKey); err != nil {
		t.Fatalf("custom credential key missing: %v", err)
	}
	if _, err := os.Stat(cfg.CredentialKeyFile); !os.IsNotExist(err) {
		t.Fatalf("default credential key should not be created: %v", err)
	}
	if !vault.Available() {
		t.Fatal("vault should use the custom credential key after setup")
	}
	workspaceID, err := store.FirstWorkspaceID(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	settings, err := store.WorkspaceSettings(t.Context(), workspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if settings.MediaRoot != customMedia || settings.CredentialKeyFile != customKey {
		t.Fatalf("stored locations = %q %q", settings.MediaRoot, settings.CredentialKeyFile)
	}

	status, body = doJSON("GET", "/api/v1/auth/session", nil, "")
	if status != http.StatusOK {
		t.Fatalf("session: %d %v", status, body)
	}
	csrf := body["csrf_token"].(string)
	status, body = doJSON("POST", "/api/v1/auth/login", map[string]any{
		"username": "admin", "password": "password123",
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("login: %d %v", status, body)
	}
	csrf = body["csrf_token"].(string)
	status, body = doJSON("GET", "/api/v1/settings", nil, "")
	if status != http.StatusOK {
		t.Fatalf("settings: %d %v", status, body)
	}
	locations := body["locations"].(map[string]any)
	if locations["media_root"] != customMedia || locations["credential_key_file"] != customKey {
		t.Fatalf("settings locations = %v", locations)
	}
	credential := body["credential_key"].(map[string]any)
	if credential["available"] != true || credential["path"] != customKey {
		t.Fatalf("credential key settings = %v", credential)
	}

	mediaFile := filepath.Join(customMedia, "dummy.png")
	if err := os.WriteFile(mediaFile, []byte("media"), 0o600); err != nil {
		t.Fatal(err)
	}
	status, body = doJSON("POST", "/api/v1/database/reset", map[string]any{
		"password": "password123", "confirmation": "RESET",
	}, csrf)
	if status != http.StatusOK || body["reset"] != true {
		t.Fatalf("reset custom paths: %d %v", status, body)
	}
	if _, err := os.Stat(mediaFile); !os.IsNotExist(err) {
		t.Fatalf("custom media should be removed: %v", err)
	}
	if _, err := os.Stat(customKey); !os.IsNotExist(err) {
		t.Fatalf("custom credential key should be removed: %v", err)
	}
}

func TestSettingsMediaRootMoveAndBrowse(t *testing.T) {
	dir := t.TempDir()
	cfg := testConfig(dir)
	_, store, _, doJSON := newSetupTestServer(t, cfg)
	status, body := doJSON("POST", "/api/v1/setup", map[string]any{
		"workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": cfg.MediaRoot, "credential_key_file": cfg.CredentialKeyFile,
	}, "")
	if status != http.StatusCreated {
		t.Fatalf("setup: %d %v", status, body)
	}
	status, body = doJSON("GET", "/api/v1/auth/session", nil, "")
	if status != http.StatusOK {
		t.Fatalf("session: %d %v", status, body)
	}
	csrf := body["csrf_token"].(string)
	status, body = doJSON("POST", "/api/v1/auth/login", map[string]any{
		"username": "admin", "password": "password123",
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("login: %d %v", status, body)
	}
	csrf = body["csrf_token"].(string)

	source := filepath.Join(cfg.MediaRoot, "content", "ws", "2026", "12", "a.png")
	if err := os.MkdirAll(filepath.Dir(source), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("pixel"), 0o600); err != nil {
		t.Fatal(err)
	}
	status, body = doJSON("GET", "/api/v1/settings/browse?path="+url.QueryEscape(filepath.Dir(source)), nil, "")
	if status != http.StatusOK {
		t.Fatalf("settings browse: %d %v", status, body)
	}
	newRoot := filepath.Join(dir, "moved-media")
	status, body = doJSON("PATCH", "/api/v1/settings", map[string]any{"media_root": newRoot}, csrf)
	if status != http.StatusOK {
		t.Fatalf("move media root: %d %v", status, body)
	}
	data, err := os.ReadFile(filepath.Join(newRoot, "content", "ws", "2026", "12", "a.png"))
	if err != nil || string(data) != "pixel" {
		t.Fatalf("moved file = %q err=%v", data, err)
	}
	workspaceID, err := store.FirstWorkspaceID(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	settings, err := store.WorkspaceSettings(t.Context(), workspaceID)
	if err != nil || settings.MediaRoot != newRoot {
		t.Fatalf("stored media root = %q err=%v", settings.MediaRoot, err)
	}
	status, body = doJSON("PATCH", "/api/v1/settings", map[string]any{"media_root": filepath.Join(newRoot, "nested")}, csrf)
	if status != http.StatusBadRequest {
		t.Fatalf("overlapping media root: %d %v", status, body)
	}
	status, body = doJSON("PATCH", "/api/v1/settings", map[string]any{"media_root": "relative"}, csrf)
	if status != http.StatusBadRequest {
		t.Fatalf("relative media root: %d %v", status, body)
	}
}
