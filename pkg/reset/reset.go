package reset

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofrs/flock"
)

type Targets struct {
	DataDir           string
	ConfigDir         string
	ConfigFile        string
	DatabasePath      string
	MediaRoot         string
	CredentialKeyFile string
	SessionKeyFile    string
	PluginsDir        string
}

type Item struct {
	Label string
	Path  string
}

type Plan struct {
	Uninstall bool
	Items     []Item
}

func BuildPlan(targets Targets, uninstall bool) Plan {
	plan := Plan{Uninstall: uninstall}
	plan.Items = append(plan.Items,
		Item{Label: "database and SQLite sidecar files", Path: targets.DatabasePath},
		Item{Label: "media contents", Path: targets.MediaRoot},
		Item{Label: "credential master key", Path: targets.CredentialKeyFile},
		Item{Label: "session key", Path: targets.SessionKeyFile},
	)
	if targets.PluginsDir != "" {
		plan.Items = append(plan.Items, Item{Label: "plugin contents", Path: targets.PluginsDir})
	}
	if uninstall && targets.ConfigFile != "" {
		plan.Items = append(plan.Items, Item{Label: "configuration file", Path: targets.ConfigFile})
	}
	return plan
}

func Validate(targets Targets) error {
	if strings.TrimSpace(targets.DatabasePath) == "" {
		return errors.New("database path is required")
	}
	dbPath, err := safeFilePath(targets.DatabasePath, "database path")
	if err != nil {
		return err
	}
	if err := validateDirectory(targets.MediaRoot, "media root"); err != nil {
		return err
	}
	mediaRoot, _ := filepath.Abs(targets.MediaRoot)
	if withinPath(targets.ConfigDir, mediaRoot) {
		return errors.New("refusing to reset media root that contains the config directory")
	}
	if withinPath(dbPath, mediaRoot) {
		return errors.New("refusing to reset media root that contains the database")
	}
	if withinPath(targets.CredentialKeyFile, mediaRoot) {
		return errors.New("refusing to reset media root that contains the credential key")
	}
	if targets.ConfigFile != "" && withinPath(targets.ConfigFile, mediaRoot) {
		return errors.New("refusing to reset media root that contains the configuration file")
	}
	if targets.SessionKeyFile != "" && withinPath(targets.SessionKeyFile, mediaRoot) {
		return errors.New("refusing to reset media root that contains the session key")
	}
	if targets.PluginsDir != "" {
		if err := validateDirectory(targets.PluginsDir, "plugins directory"); err != nil {
			return err
		}
	}
	if _, err := safeFilePath(targets.CredentialKeyFile, "credential key file"); err != nil {
		return err
	}
	if targets.SessionKeyFile != "" {
		if _, err := safeFilePath(targets.SessionKeyFile, "session key file"); err != nil {
			return err
		}
	}
	if targets.ConfigFile != "" {
		if _, err := safeFilePath(targets.ConfigFile, "configuration file"); err != nil {
			return err
		}
	}
	return nil
}

func ResetData(targets Targets) error {
	return apply(targets, false)
}

func Uninstall(targets Targets) error {
	return apply(targets, true)
}

func apply(targets Targets, uninstall bool) error {
	if err := Validate(targets); err != nil {
		return err
	}
	dbPath, err := filepath.Abs(targets.DatabasePath)
	if err != nil {
		return err
	}
	lockPath := dbPath + ".lock"
	lock := flock.New(lockPath)
	locked, err := lock.TryLock()
	if err != nil {
		return fmt.Errorf("lock database: %w", err)
	}
	if !locked {
		return errors.New("database is in use; stop hanabi serve before resetting")
	}
	unlocked := false
	defer func() {
		if !unlocked {
			_ = lock.Unlock()
		}
		_ = os.Remove(lockPath)
	}()

	for _, path := range []string{dbPath, dbPath + "-wal", dbPath + "-shm", dbPath + "-journal"} {
		if err := removeFile(path); err != nil {
			return err
		}
	}
	if err := clearDirectory(targets.MediaRoot); err != nil {
		return fmt.Errorf("clear media root: %w", err)
	}
	if targets.PluginsDir != "" {
		if err := clearDirectory(targets.PluginsDir); err != nil {
			return fmt.Errorf("clear plugins directory: %w", err)
		}
	}
	for label, path := range map[string]string{
		"credential key": targets.CredentialKeyFile,
		"session key":    targets.SessionKeyFile,
	} {
		if path == "" {
			continue
		}
		if err := removeFile(path); err != nil {
			return fmt.Errorf("remove %s: %w", label, err)
		}
	}
	if uninstall && targets.ConfigFile != "" {
		if err := removeFile(targets.ConfigFile); err != nil {
			return fmt.Errorf("remove config file: %w", err)
		}
	}
	if err := lock.Unlock(); err != nil {
		return fmt.Errorf("unlock database: %w", err)
	}
	unlocked = true
	_ = os.Remove(lockPath)
	if uninstall {
		for _, dir := range []string{targets.MediaRoot, targets.PluginsDir, targets.DataDir, targets.ConfigDir} {
			if dir != "" {
				_ = os.Remove(dir)
			}
		}
		return nil
	}
	for _, dir := range []string{targets.DataDir, targets.ConfigDir, targets.MediaRoot} {
		if dir == "" {
			continue
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("ensure directory %s: %w", dir, err)
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("secure directory %s: %w", dir, err)
		}
	}
	return nil
}

func safeFilePath(path, label string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("%s is required", label)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", label, err)
	}
	abs = filepath.Clean(abs)
	if abs == string(filepath.Separator) || filepath.Dir(abs) == abs {
		return "", fmt.Errorf("refusing to use filesystem root as %s", label)
	}
	info, err := os.Lstat(abs)
	if err == nil && info.IsDir() {
		return "", fmt.Errorf("%s must be a file path", label)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect %s: %w", label, err)
	}
	return abs, nil
}

func validateDirectory(path, label string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("%s is required", label)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", label, err)
	}
	abs = filepath.Clean(abs)
	if abs == string(filepath.Separator) || filepath.Dir(abs) == abs {
		return fmt.Errorf("refusing to reset filesystem root as %s", label)
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		if filepath.Clean(home) == abs {
			return fmt.Errorf("refusing to reset home directory as %s", label)
		}
	}
	cwd, err := os.Getwd()
	if err == nil && cwd != "" {
		if withinPath(cwd, abs) {
			return fmt.Errorf("refusing to reset %s that contains the current working directory", label)
		}
	}
	info, err := os.Lstat(abs)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to reset symlink %s", label)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s must be a directory", label)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect %s: %w", label, err)
	}
	return nil
}

func withinPath(path, root string) bool {
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(rootAbs, pathAbs)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func removeFile(path string) error {
	if path == "" {
		return nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Lstat(abs)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory", abs)
	}
	if err := os.Remove(abs); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func clearDirectory(path string) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Lstat(abs)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to clear symlink directory %s", abs)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", abs)
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := os.RemoveAll(filepath.Join(abs, entry.Name())); err != nil {
			return err
		}
	}
	return os.Chmod(abs, 0o700)
}
