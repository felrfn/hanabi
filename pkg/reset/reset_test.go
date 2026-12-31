package reset

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gofrs/flock"
)

func fixture(t *testing.T) (Targets, map[string]string) {
	t.Helper()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	configDir := filepath.Join(root, "config")
	mediaRoot := filepath.Join(dataDir, "media")
	pluginsDir := filepath.Join(dataDir, "plugins")
	for _, dir := range []string{dataDir, configDir, mediaRoot, pluginsDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	paths := map[string]string{
		"db":      filepath.Join(dataDir, "hanabi.db"),
		"wal":     filepath.Join(dataDir, "hanabi.db-wal"),
		"shm":     filepath.Join(dataDir, "hanabi.db-shm"),
		"media":   filepath.Join(mediaRoot, "image.png"),
		"plugin":  filepath.Join(pluginsDir, "plugin.yaml"),
		"key":     filepath.Join(configDir, "credential.key"),
		"session": filepath.Join(configDir, "session.key"),
		"config":  filepath.Join(configDir, "config.yaml"),
	}
	for name, path := range paths {
		content := "data"
		if name == "config" {
			content = "listen_addr: 127.0.0.1:9090\n"
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return Targets{
		DataDir:           dataDir,
		ConfigDir:         configDir,
		ConfigFile:        paths["config"],
		DatabasePath:      paths["db"],
		MediaRoot:         mediaRoot,
		CredentialKeyFile: paths["key"],
		SessionKeyFile:    paths["session"],
		PluginsDir:        pluginsDir,
	}, paths
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestResetDataRemovesRuntimeDataAndKeepsConfig(t *testing.T) {
	targets, paths := fixture(t)
	if err := ResetData(targets); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"db", "wal", "shm", "media", "plugin", "key", "session"} {
		if exists(paths[name]) {
			t.Fatalf("%s still exists after reset: %s", name, paths[name])
		}
	}
	if !exists(paths["config"]) {
		t.Fatal("config file should be preserved by reset")
	}
	for _, dir := range []string{targets.DataDir, targets.ConfigDir, targets.MediaRoot} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			t.Fatalf("directory not recreated: %s %v", dir, err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Fatalf("directory permissions = %o, want 0700", info.Mode().Perm())
		}
	}
}

func TestResetDataRefusesLockedDatabase(t *testing.T) {
	targets, paths := fixture(t)
	lock := flock.New(targets.DatabasePath + ".lock")
	locked, err := lock.TryLock()
	if err != nil || !locked {
		t.Fatalf("lock fixture: %v %v", locked, err)
	}
	defer lock.Unlock()
	if err := ResetData(targets); err == nil {
		t.Fatal("reset should refuse a locked database")
	}
	if !exists(paths["db"]) || !exists(paths["media"]) {
		t.Fatal("failed reset should not delete files")
	}
}

func TestUninstallRemovesConfigToo(t *testing.T) {
	targets, paths := fixture(t)
	if err := Uninstall(targets); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"db", "wal", "shm", "media", "plugin", "key", "session", "config"} {
		if exists(paths[name]) {
			t.Fatalf("%s still exists after uninstall: %s", name, paths[name])
		}
	}
	if exists(targets.MediaRoot) || exists(targets.PluginsDir) {
		t.Fatal("empty plugin or media directory should be removed on uninstall")
	}
}

func TestValidateRejectsUnsafePaths(t *testing.T) {
	targets, _ := fixture(t)
	targets.MediaRoot = string(filepath.Separator)
	if err := Validate(targets); err == nil {
		t.Fatal("filesystem root media path should be rejected")
	}
	targets, _ = fixture(t)
	targets.MediaRoot = targets.DataDir
	if err := Validate(targets); err == nil {
		t.Fatal("media root containing database should be rejected")
	}
	targets, _ = fixture(t)
	targets.MediaRoot = targets.ConfigDir
	if err := Validate(targets); err == nil {
		t.Fatal("media root containing config and session key should be rejected")
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	targets, _ = fixture(t)
	targets.MediaRoot = cwd
	if err := Validate(targets); err == nil {
		t.Fatal("current working directory media path should be rejected")
	}
}
