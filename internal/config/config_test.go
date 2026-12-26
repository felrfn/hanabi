package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsAndEnv(t *testing.T) {
	home := t.TempDir()
	getenv := func(key string) string {
		if key == "HOME" {
			return home
		}
		if key == "HANABI_LISTEN_ADDR" {
			return "127.0.0.1:9090"
		}
		return ""
	}
	cfg, err := Load(nil, getenv, "linux")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:9090" {
		t.Fatalf("listen = %q", cfg.ListenAddr)
	}
	if cfg.DataDir != filepath.Join(home, ".local", "share", "hanabi") {
		t.Fatalf("data dir = %q", cfg.DataDir)
	}
	if cfg.ConfigDir != filepath.Join(home, ".config", "hanabi") {
		t.Fatalf("config dir = %q", cfg.ConfigDir)
	}
	if cfg.MediaRoot != filepath.Join(cfg.DataDir, "media") {
		t.Fatalf("media root = %q", cfg.MediaRoot)
	}
	if cfg.CredentialKeyFile != filepath.Join(cfg.ConfigDir, "credential.key") {
		t.Fatalf("key file = %q", cfg.CredentialKeyFile)
	}
}

func TestLoadYAMLAndFlags(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("workspace_note: ignored\nlisten_addr: 127.0.0.1:7000\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load([]string{"--config", cfgPath, "--data-dir", filepath.Join(dir, "data"), "--config-dir", filepath.Join(dir, "config")}, os.Getenv, "linux")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:7000" {
		t.Fatalf("listen = %q", cfg.ListenAddr)
	}
	if cfg.DataDir != filepath.Join(dir, "data") {
		t.Fatalf("data = %q", cfg.DataDir)
	}
}
