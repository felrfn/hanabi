package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felrfn/hanabi/pkg/sqlite"
)

func openTestStore(t *testing.T) (*sqlite.Store, string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "hanabi.db")
	store, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store, dbPath
}

func validRequest(root string) Request {
	return Request{
		WorkspaceName:     "Workspace",
		Username:          "admin",
		Password:          "password123",
		MediaRoot:         filepath.Join(root, "media"),
		CredentialKeyFile: filepath.Join(root, "config", "credential.key"),
	}
}

func TestSetupAcceptsCustomAbsolutePathsAndPersistsThem(t *testing.T) {
	store, dbPath := openTestStore(t)
	root := t.TempDir()
	req := validRequest(root)
	result, err := NewService(store).Setup(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if result.MediaRoot != req.MediaRoot || result.CredentialKeyFile != req.CredentialKeyFile {
		t.Fatalf("result paths = %q %q", result.MediaRoot, result.CredentialKeyFile)
	}
	if info, err := os.Stat(req.MediaRoot); err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
		t.Fatalf("media root: %v %v", info, err)
	}
	if info, err := os.Stat(req.CredentialKeyFile); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("credential key: %v %v", info, err)
	}
	settings, err := store.WorkspaceSettings(context.Background(), result.WorkspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if settings.MediaRoot != req.MediaRoot || settings.CredentialKeyFile != req.CredentialKeyFile {
		t.Fatalf("stored paths = %q %q", settings.MediaRoot, settings.CredentialKeyFile)
	}
	media, key, err := sqlite.StoredLocationPaths(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if media != req.MediaRoot || key != req.CredentialKeyFile {
		t.Fatalf("read stored paths = %q %q", media, key)
	}
}

func TestSetupRejectsInvalidPaths(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(root string, req *Request)
		want   string
	}{
		{
			name: "relative media root",
			mutate: func(_ string, req *Request) {
				req.MediaRoot = "media"
			},
			want: "must be absolute",
		},
		{
			name: "relative key file",
			mutate: func(_ string, req *Request) {
				req.CredentialKeyFile = "config/credential.key"
			},
			want: "must be absolute",
		},
		{
			name: "key inside media root",
			mutate: func(root string, req *Request) {
				req.CredentialKeyFile = filepath.Join(root, "media", "credential.key")
			},
			want: "outside media root",
		},
		{
			name: "filesystem root media",
			mutate: func(_ string, req *Request) {
				req.MediaRoot = string(filepath.Separator)
			},
			want: "filesystem root",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, _ := openTestStore(t)
			root := t.TempDir()
			req := validRequest(root)
			tc.mutate(root, &req)
			_, err := NewService(store).Setup(context.Background(), req)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want containing %q", err, tc.want)
			}
		})
	}
}

func TestSetupDoesNotOverwriteExistingCredentialKey(t *testing.T) {
	store, _ := openTestStore(t)
	root := t.TempDir()
	req := validRequest(root)
	if err := os.MkdirAll(filepath.Dir(req.CredentialKeyFile), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(req.CredentialKeyFile, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := NewService(store).Setup(context.Background(), req)
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("error = %v", err)
	}
	data, readErr := os.ReadFile(req.CredentialKeyFile)
	if readErr != nil || string(data) != "existing" {
		t.Fatalf("existing key changed: %q %v", data, readErr)
	}
}
