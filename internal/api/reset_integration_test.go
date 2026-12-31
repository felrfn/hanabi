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

func TestResetDataEndpoint(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		ListenAddr:        "127.0.0.1:0",
		DataDir:           filepath.Join(dir, "data"),
		ConfigDir:         filepath.Join(dir, "config"),
		ConfigFile:        filepath.Join(dir, "config", "config.yaml"),
		DatabasePath:      filepath.Join(dir, "data", "hanabi.db"),
		MediaRoot:         filepath.Join(dir, "data", "media"),
		CredentialKeyFile: filepath.Join(dir, "config", "credential.key"),
	}
	for _, d := range []string{cfg.DataDir, cfg.ConfigDir, cfg.MediaRoot} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(cfg.ConfigFile, []byte("listen_addr: 127.0.0.1:9090\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.ConfigDir, "session.key"), []byte("session"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	vault := credentials.NewVault(cfg.CredentialKeyFile)
	sessions := auth.NewSessionManager(bytes.Repeat([]byte("s"), 32), false)
	server := httptest.NewServer(api.NewServer(
		cfg, store, setup.NewService(store), auth.NewService(store),
		accounts.NewService(store, vault), content.NewService(store), media.NewService(store),
		moderation.NewService(store), publishing.NewService(store), tasks.NewService(store), update.NewService(store, ""),
		vault, sessions, web.New(), "test",
	).Router())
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
		var decoded map[string]any
		data, _ := io.ReadAll(resp.Body)
		if len(data) > 0 {
			_ = json.Unmarshal(data, &decoded)
		}
		return resp.StatusCode, decoded, resp
	}
	status, body, _ := doJSON("POST", "/api/v1/setup", map[string]any{
		"workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": cfg.MediaRoot, "credential_key_file": cfg.CredentialKeyFile,
	}, "")
	if status != http.StatusCreated {
		t.Fatalf("setup: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/auth/session", nil, "")
	if status != http.StatusOK {
		t.Fatalf("session: %d %v", status, body)
	}
	csrf := body["csrf_token"].(string)
	status, body, _ = doJSON("POST", "/api/v1/auth/login", map[string]any{
		"username": "admin", "password": "password123",
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("login: %d %v", status, body)
	}
	csrf = body["csrf_token"].(string)
	mediaFile := filepath.Join(cfg.MediaRoot, "dummy.png")
	if err := os.WriteFile(mediaFile, []byte("media"), 0o600); err != nil {
		t.Fatal(err)
	}

	status, body, _ = doJSON("POST", "/api/v1/database/reset", map[string]any{
		"password": "password123", "confirmation": "wrong",
	}, csrf)
	if status != http.StatusBadRequest || body["error"].(map[string]any)["code"] != "invalid_confirmation" {
		t.Fatalf("wrong confirmation: %d %v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/database/reset", map[string]any{
		"password": "wrong-password", "confirmation": "RESET",
	}, csrf)
	if status != http.StatusBadRequest || body["error"].(map[string]any)["code"] != "invalid_current_password" {
		t.Fatalf("wrong password: %d %v", status, body)
	}
	if _, err := os.Stat(mediaFile); err != nil {
		t.Fatal("failed reset attempts must not delete media")
	}
	status, body, _ = doJSON("POST", "/api/v1/database/reset", map[string]any{
		"password": "password123", "confirmation": "RESET",
	}, csrf)
	if status != http.StatusOK || body["reset"] != true || body["setup_required"] != true {
		t.Fatalf("reset data: %d %v", status, body)
	}
	if _, err := os.Stat(mediaFile); !os.IsNotExist(err) {
		t.Fatalf("media should be removed after reset: %v", err)
	}
	if _, err := os.Stat(cfg.CredentialKeyFile); !os.IsNotExist(err) {
		t.Fatalf("credential key should be removed after reset: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.ConfigDir, "session.key")); !os.IsNotExist(err) {
		t.Fatalf("session key should be removed after reset: %v", err)
	}
	if _, err := os.Stat(cfg.ConfigFile); err != nil {
		t.Fatalf("config file should be preserved: %v", err)
	}
	status, body, _ = doJSON("GET", "/api/v1/setup/status", nil, "")
	if status != http.StatusOK || body["configured"] != false {
		t.Fatalf("setup status after reset: %d %v", status, body)
	}
}
