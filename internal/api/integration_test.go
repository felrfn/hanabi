package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felrfn/hanabi/internal/api"
	"github.com/felrfn/hanabi/internal/config"
	"github.com/felrfn/hanabi/internal/web"
	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/backup"
	"github.com/felrfn/hanabi/pkg/setup"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func TestSetupLoginSettingsAndBackup(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		ListenAddr:        "127.0.0.1:0",
		DataDir:           filepath.Join(dir, "data"),
		ConfigDir:         filepath.Join(dir, "config"),
		DatabasePath:      filepath.Join(dir, "data", "hanabi.db"),
		MediaRoot:         filepath.Join(dir, "data", "media"),
		CredentialKeyFile: filepath.Join(dir, "config", "credential.key"),
	}
	for _, d := range []string{cfg.DataDir, cfg.ConfigDir, cfg.MediaRoot} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	setupSvc := setup.NewService(store, "setup-secret")
	authSvc := auth.NewService(store)
	sessions := auth.NewSessionManager(bytes.Repeat([]byte("s"), 32), false)
	server := httptest.NewServer(api.NewServer(cfg, store, setupSvc, authSvc, sessions, web.New(), "test").Router())
	defer server.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	doJSON := func(method, path string, body any, csrf string) (int, map[string]any, *http.Response) {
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
		data, _ := io.ReadAll(resp.Body)
		var decoded map[string]any
		_ = json.Unmarshal(data, &decoded)
		return resp.StatusCode, decoded, resp
	}

	status, body, _ := doJSON("GET", "/api/v1/setup/status", nil, "")
	if status != 200 || body["configured"] != false {
		t.Fatalf("setup status: %d %v", status, body)
	}

	status, _, _ = doJSON("POST", "/api/v1/setup", map[string]any{
		"token": "wrong", "workspace_name": "WS", "username": "admin", "password": "password123",
	}, "")
	if status != http.StatusForbidden {
		t.Fatalf("invalid token status = %d", status)
	}
	status, body, _ = doJSON("POST", "/api/v1/setup", map[string]any{
		"token": "setup-secret", "workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": cfg.MediaRoot, "credential_key_file": cfg.CredentialKeyFile,
	}, "")
	if status != http.StatusCreated {
		t.Fatalf("setup status: %d %v", status, body)
	}
	if body["credential_key"] == "" {
		t.Fatal("setup must return the master key once")
	}
	info, err := os.Stat(cfg.CredentialKeyFile)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("key file permission: %v %v", info, err)
	}
	status, _, _ = doJSON("POST", "/api/v1/setup", map[string]any{
		"token": "setup-secret", "workspace_name": "WS", "username": "admin2", "password": "password123",
	}, "")
	if status != http.StatusConflict {
		t.Fatalf("second setup status = %d", status)
	}

	status, body, _ = doJSON("GET", "/api/v1/auth/session", nil, "")
	if status != 200 || body["authenticated"] != false {
		t.Fatalf("initial session: %d %v", status, body)
	}
	preCSRF := body["csrf_token"].(string)
	status, _, _ = doJSON("POST", "/api/v1/auth/login", map[string]any{"username": "admin", "password": "wrong"}, preCSRF)
	if status != http.StatusUnauthorized {
		t.Fatalf("wrong login status = %d", status)
	}
	status, body, _ = doJSON("POST", "/api/v1/auth/login", map[string]any{"username": "admin", "password": "password123"}, preCSRF)
	if status != 200 || body["authenticated"] != true {
		t.Fatalf("login: %d %v", status, body)
	}
	csrf := body["csrf_token"].(string)

	status, body, _ = doJSON("GET", "/api/v1/settings", nil, "")
	if status != 200 {
		t.Fatalf("settings: %d %v", status, body)
	}
	workspace := body["workspace"].(map[string]any)
	if workspace["name"] != "WS" {
		t.Fatalf("workspace name = %v", workspace["name"])
	}

	status, _, _ = doJSON("PATCH", "/api/v1/settings", map[string]any{"workspace_name": "Renamed"}, "")
	if status != http.StatusForbidden {
		t.Fatalf("missing CSRF status = %d", status)
	}
	status, body, _ = doJSON("PATCH", "/api/v1/settings", map[string]any{"workspace_name": "Renamed", "username": "owner"}, csrf)
	if status != 200 || body["saved"] != true {
		t.Fatalf("patch settings: %d %v", status, body)
	}
	status, _, _ = doJSON("POST", "/api/v1/settings/password", map[string]any{
		"current_password": "password123", "new_password": "newpassword123",
	}, csrf)
	if status != 200 {
		t.Fatalf("change password status = %d", status)
	}

	resp, err := client.Get(server.URL + "/api/v1/database/backup")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("backup status = %d", resp.StatusCode)
	}
	snapshot := filepath.Join(t.TempDir(), "download.db")
	file, err := os.Create(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(file, resp.Body); err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	if err := backup.Validate(snapshot); err != nil {
		t.Fatalf("downloaded backup invalid: %v", err)
	}
	if !strings.Contains(resp.Header.Get("Content-Disposition"), "hanabi-backup-") {
		t.Fatalf("content disposition = %q", resp.Header.Get("Content-Disposition"))
	}

	status, body, _ = doJSON("POST", "/api/v1/auth/logout", map[string]any{}, csrf)
	if status != 200 {
		t.Fatalf("logout: %d %v", status, body)
	}
}
