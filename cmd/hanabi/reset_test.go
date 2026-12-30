package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/felrfn/hanabi/internal/config"
	"github.com/felrfn/hanabi/pkg/setup"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func TestResetTargetsUseStoredSetupPaths(t *testing.T) {
	root := t.TempDir()
	cfg := config.Config{
		DataDir:           filepath.Join(root, "data"),
		ConfigDir:         filepath.Join(root, "config"),
		ConfigFile:        filepath.Join(root, "config", "config.yaml"),
		DatabasePath:      filepath.Join(root, "data", "hanabi.db"),
		MediaRoot:         filepath.Join(root, "data", "media"),
		CredentialKeyFile: filepath.Join(root, "config", "credential.key"),
	}
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}
	customMedia := filepath.Join(root, "custom", "media")
	customKey := filepath.Join(root, "custom-config", "credential.key")
	if _, err := setup.NewService(store).Setup(context.Background(), setup.Request{
		WorkspaceName: "WS", Username: "admin", Password: "password123",
		MediaRoot: customMedia, CredentialKeyFile: customKey,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	targets := resetTargets(cfg)
	if targets.MediaRoot != customMedia || targets.CredentialKeyFile != customKey {
		t.Fatalf("reset targets = %q %q", targets.MediaRoot, targets.CredentialKeyFile)
	}
}
