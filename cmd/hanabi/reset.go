package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/felrfn/hanabi/internal/config"
	"github.com/felrfn/hanabi/pkg/reset"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func runReset(args []string) error {
	return runResetCommand(args, false)
}

func runUninstall(args []string) error {
	return runResetCommand(args, true)
}

func runResetCommand(args []string, uninstall bool) error {
	yes, rest, err := extractBoolFlag(args, "yes")
	if err != nil {
		return err
	}
	dryRun, rest, err := extractBoolFlag(rest, "dry-run")
	if err != nil {
		return err
	}
	cfg, err := config.Load(rest, os.Getenv, "")
	if err != nil {
		return err
	}
	targets := resetTargets(cfg)
	if err := reset.Validate(targets); err != nil {
		return err
	}
	plan := reset.BuildPlan(targets, uninstall)
	action := "reset"
	phrase := "RESET"
	if uninstall {
		action = "uninstall"
		phrase = "UNINSTALL"
	}
	fmt.Printf("Hanabi %s plan:\n", action)
	for _, item := range plan.Items {
		fmt.Printf("  - %s: %s\n", item.Label, item.Path)
	}
	if dryRun {
		return nil
	}
	if !yes {
		fmt.Fprintf(os.Stderr, "This permanently deletes the items above. Type %s to continue: ", phrase)
		reader := bufio.NewReader(os.Stdin)
		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			return fmt.Errorf("read confirmation: %w", err)
		}
		if strings.TrimSpace(line) != phrase {
			return errors.New("operation cancelled")
		}
	}
	if uninstall {
		if err := reset.Uninstall(targets); err != nil {
			return err
		}
		fmt.Println("Hanabi data and managed configuration removed.")
		fmt.Println("The binary, service, container, image, and volume must be removed separately.")
		return nil
	}
	if err := reset.ResetData(targets); err != nil {
		return err
	}
	fmt.Println("Hanabi data reset complete. The next start will show setup.")
	return nil
}

func resetTargets(cfg config.Config) reset.Targets {
	sessionKey := ""
	if cfg.ConfigDir != "" {
		sessionKey = filepath.Join(cfg.ConfigDir, "session.key")
	}
	pluginsDir := ""
	if cfg.DataDir != "" {
		pluginsDir = filepath.Join(cfg.DataDir, "plugins")
	}
	mediaRoot := cfg.MediaRoot
	credentialKeyFile := cfg.CredentialKeyFile
	if storedMedia, storedKey, err := sqlite.StoredLocationPaths(cfg.DatabasePath); err == nil {
		if storedMedia != "" {
			mediaRoot = storedMedia
		}
		if storedKey != "" {
			credentialKeyFile = storedKey
		}
	}
	return reset.Targets{
		DataDir:           cfg.DataDir,
		ConfigDir:         cfg.ConfigDir,
		ConfigFile:        cfg.ConfigFile,
		DatabasePath:      cfg.DatabasePath,
		MediaRoot:         mediaRoot,
		CredentialKeyFile: credentialKeyFile,
		SessionKeyFile:    sessionKey,
		PluginsDir:        pluginsDir,
	}
}

func extractBoolFlag(args []string, name string) (bool, []string, error) {
	flagName := "--" + name
	found := false
	rest := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == flagName || arg == "-"+name {
			found = true
			continue
		}
		if strings.HasPrefix(arg, flagName+"=") {
			value := strings.TrimPrefix(arg, flagName+"=")
			switch strings.ToLower(value) {
			case "true", "1", "yes":
				found = true
			case "false", "0", "no":
				found = false
			default:
				return false, nil, fmt.Errorf("invalid value for --%s: %q", name, value)
			}
			continue
		}
		rest = append(rest, arg)
	}
	return found, rest, nil
}
