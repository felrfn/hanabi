package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/felrfn/hanabi/internal/api"
	"github.com/felrfn/hanabi/internal/build"
	"github.com/felrfn/hanabi/internal/config"
	"github.com/felrfn/hanabi/internal/web"
	"github.com/felrfn/hanabi/pkg/accounts"
	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/backup"
	"github.com/felrfn/hanabi/pkg/content"
	"github.com/felrfn/hanabi/pkg/credentials"
	"github.com/felrfn/hanabi/pkg/media"
	"github.com/felrfn/hanabi/pkg/moderation"
	"github.com/felrfn/hanabi/pkg/publishing"
	"github.com/felrfn/hanabi/pkg/setup"
	"github.com/felrfn/hanabi/pkg/sqlite"
	"github.com/felrfn/hanabi/pkg/update"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "hanabi:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}
	cmd := args[0]
	rest := args[1:]
	switch cmd {
	case "serve":
		return runServe(rest)
	case "migrate":
		return runMigrate(rest)
	case "backup":
		return runBackup(rest)
	case "restore":
		return runRestore(rest)
	case "admin":
		return runAdmin(rest)
	case "version":
		fmt.Printf("hanabi %s %s\n", build.Version, build.GitHash)
		return nil
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown subcommand %q", cmd)
	}
}

func printUsage() {
	fmt.Println("Usage: hanabi <serve|migrate|backup|restore|admin|version> [flags]")
}

func runServe(args []string) error {
	cfg, err := config.Load(args, os.Getenv, "")
	if err != nil {
		return err
	}
	if err := ensureDirectories(cfg); err != nil {
		return err
	}
	secret, err := loadSessionSecret(cfg)
	if err != nil {
		return err
	}
	setupToken, generated, err := resolveSetupToken(cfg.SetupToken)
	if err != nil {
		return err
	}
	if generated {
		log.Printf("setup token: %s", setupToken)
	}
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer store.Close()

	setupSvc := setup.NewService(store, setupToken)
	if err := seedDevelopmentAdmin(setupSvc, cfg, setupToken); err != nil {
		return err
	}
	authSvc := auth.NewService(store)
	vault := credentials.NewVault(cfg.CredentialKeyFile)
	if err := vault.Load(); err != nil {
		log.Printf("credential vault locked: %v", err)
	}
	accountsSvc := accounts.NewService(store, vault)
	contentSvc := content.NewService(store)
	mediaSvc := media.NewService(store)
	moderationSvc := moderation.NewService(store)
	publishingSvc := publishing.NewService(store)
	updateSvc := update.NewService(store, cfg.UpdateRepo)
	sessions := auth.NewSessionManager(secret, cfg.SecureCookies)
	server := api.NewServer(cfg, store, setupSvc, authSvc, accountsSvc, contentSvc, mediaSvc, moderationSvc, publishingSvc, updateSvc, vault, sessions, web.New(), build.Version)
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()
	go func() {
		for {
			if workspaceID, err := store.FirstWorkspaceID(workerCtx); err == nil {
				updateSvc.Run(workerCtx, workspaceID, build.Version)
				return
			}
			select {
			case <-workerCtx.Done():
				return
			case <-time.After(30 * time.Second):
			}
		}
	}()
	httpServer := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           server.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("hanabi %s listening on %s", build.Version, cfg.ListenAddr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh:
		return err
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpServer.Shutdown(ctx)
	}
}

func runMigrate(args []string) error {
	cfg, err := config.Load(args, os.Getenv, "")
	if err != nil {
		return err
	}
	if err := ensureDirectories(cfg); err != nil {
		return err
	}
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer store.Close()
	return nil
}

func runBackup(args []string) error {
	output, rest, err := extractFlag(args, "output")
	if err != nil {
		return err
	}
	if output == "" {
		return errors.New("backup requires --output <file>")
	}
	cfg, err := config.Load(rest, os.Getenv, "")
	if err != nil {
		return err
	}
	if err := backupDatabase(cfg, output); err != nil {
		return err
	}
	fmt.Println(output)
	return nil
}

func runRestore(args []string) error {
	input, rest, err := extractFlag(args, "input")
	if err != nil {
		return err
	}
	if input == "" {
		return errors.New("restore requires --input <file>")
	}
	cfg, err := config.Load(rest, os.Getenv, "")
	if err != nil {
		return err
	}
	if err := backup.Restore(cfg.DatabasePath, input); err != nil {
		return err
	}
	fmt.Println("restored", cfg.DatabasePath)
	return nil
}

func backupDatabase(cfg config.Config, output string) error {
	if _, err := os.Stat(cfg.DatabasePath); err != nil {
		return fmt.Errorf("database not found: %w", err)
	}
	db, err := sqlxOpenReadWrite(cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return backup.Snapshot(ctx, db, output)
}

func seedDevelopmentAdmin(setupSvc *setup.Service, cfg config.Config, setupToken string) error {
	if os.Getenv("HANABI_DEV_SEED") != "true" {
		return nil
	}
	username := os.Getenv("HANABI_DEV_ADMIN_USERNAME")
	if username == "" {
		username = "dev"
	}
	password := os.Getenv("HANABI_DEV_ADMIN_PASSWORD")
	if password == "" {
		password = "hanabi-dev-password"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err := setupSvc.Setup(ctx, setup.Request{
		Token:             setupToken,
		WorkspaceName:     "Hanabi Dev",
		Username:          username,
		Password:          password,
		MediaRoot:         cfg.MediaRoot,
		CredentialKeyFile: cfg.CredentialKeyFile,
	})
	if errors.Is(err, setup.ErrAlreadySetup) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("seed development admin: %w", err)
	}
	log.Printf("development admin seeded: username=%s", username)
	return nil
}

func sqlxOpenReadWrite(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000", path)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func ensureDirectories(cfg config.Config) error {
	for _, dir := range []string{cfg.DataDir, cfg.ConfigDir, cfg.MediaRoot, filepath.Dir(cfg.DatabasePath), filepath.Dir(cfg.CredentialKeyFile)} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}
	return nil
}

func loadSessionSecret(cfg config.Config) ([]byte, error) {
	if cfg.SessionSecret != "" {
		decoded, err := base64.StdEncoding.DecodeString(cfg.SessionSecret)
		if err == nil && len(decoded) >= 32 {
			return decoded, nil
		}
		if len(cfg.SessionSecret) >= 32 {
			return []byte(cfg.SessionSecret), nil
		}
		return nil, errors.New("session secret must be at least 32 bytes")
	}
	path := filepath.Join(cfg.ConfigDir, "session.key")
	data, err := os.ReadFile(path)
	if err == nil {
		decoded, decodeErr := base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
		if decodeErr != nil || len(decoded) < 32 {
			return nil, errors.New("session key file is invalid")
		}
		return decoded, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(base64.StdEncoding.EncodeToString(key)+"\n"), 0o600); err != nil {
		return nil, fmt.Errorf("write session key: %w", err)
	}
	return key, nil
}

func resolveSetupToken(configured string) (string, bool, error) {
	if configured != "" {
		return configured, false, nil
	}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", false, err
	}
	return base64.RawURLEncoding.EncodeToString(buf), true, nil
}

func extractFlag(args []string, name string) (string, []string, error) {
	var value string
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--"+name || arg == "-"+name {
			if i+1 >= len(args) {
				return "", nil, fmt.Errorf("--%s requires a value", name)
			}
			value = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(arg, "--"+name+"=") {
			value = strings.TrimPrefix(arg, "--"+name+"=")
			continue
		}
		rest = append(rest, arg)
	}
	return value, rest, nil
}
