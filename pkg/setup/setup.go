package setup

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

var ErrAlreadySetup = errors.New("setup already completed")

type Request struct {
	WorkspaceName     string `json:"workspace_name"`
	Username          string `json:"username"`
	Password          string `json:"password"`
	MediaRoot         string `json:"media_root"`
	CredentialKeyFile string `json:"credential_key_file"`
}

type Result struct {
	WorkspaceID       string `json:"workspace_id"`
	AdminID           string `json:"admin_id"`
	Username          string `json:"username"`
	MediaRoot         string `json:"media_root"`
	CredentialKey     string `json:"credential_key"`
	CredentialKeyFile string `json:"credential_key_file"`
}

type Status struct {
	Configured       bool   `json:"configured"`
	DataDir          string `json:"data_dir"`
	ConfigDir        string `json:"config_dir"`
	DatabasePath     string `json:"database_path"`
	DefaultMediaRoot string `json:"default_media_root"`
	DefaultKeyFile   string `json:"default_credential_key_file"`
}

type Service struct {
	store *sqlite.Store
}

func NewService(store *sqlite.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	configured, err := s.store.IsSetup(ctx)
	if err != nil {
		return Status{}, err
	}
	return Status{Configured: configured}, nil
}

func (s *Service) Setup(ctx context.Context, req Request) (Result, error) {
	configured, err := s.store.IsSetup(ctx)
	if err != nil {
		return Result{}, err
	}
	if configured {
		return Result{}, ErrAlreadySetup
	}
	workspaceName := strings.TrimSpace(req.WorkspaceName)
	username := strings.TrimSpace(req.Username)
	if workspaceName == "" {
		return Result{}, errors.New("workspace name is required")
	}
	if username == "" {
		return Result{}, errors.New("username is required")
	}
	if len(username) > 64 {
		return Result{}, errors.New("username is too long")
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return Result{}, err
	}
	rawMediaRoot := strings.TrimSpace(req.MediaRoot)
	rawKeyFile := strings.TrimSpace(req.CredentialKeyFile)
	if rawMediaRoot == "" || rawKeyFile == "" {
		return Result{}, errors.New("media root and credential key path are required")
	}
	if !filepath.IsAbs(rawMediaRoot) || !filepath.IsAbs(rawKeyFile) {
		return Result{}, errors.New("media root and credential key path must be absolute")
	}
	mediaRoot := filepath.Clean(rawMediaRoot)
	keyFile := filepath.Clean(rawKeyFile)
	if isFilesystemRoot(mediaRoot) {
		return Result{}, errors.New("media root cannot be the filesystem root")
	}
	if isFilesystemRoot(keyFile) {
		return Result{}, errors.New("credential key path must be a file")
	}
	if isWithin(keyFile, mediaRoot) {
		return Result{}, errors.New("credential key file must be outside media root")
	}
	if err := os.MkdirAll(mediaRoot, 0o700); err != nil {
		return Result{}, fmt.Errorf("create media root: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(keyFile), 0o700); err != nil {
		return Result{}, fmt.Errorf("create credential key directory: %w", err)
	}
	if info, err := os.Lstat(keyFile); err == nil {
		if info.IsDir() {
			return Result{}, errors.New("credential key path must be a file")
		}
		return Result{}, errors.New("credential key file already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return Result{}, fmt.Errorf("inspect credential key file: %w", err)
	}

	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		return Result{}, fmt.Errorf("generate credential key: %w", err)
	}
	encodedKey := base64.StdEncoding.EncodeToString(keyBytes)
	file, err := os.OpenFile(keyFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return Result{}, fmt.Errorf("create credential key file: %w", err)
	}
	if _, err := file.WriteString(encodedKey + "\n"); err != nil {
		_ = file.Close()
		_ = os.Remove(keyFile)
		return Result{}, fmt.Errorf("write credential key file: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(keyFile)
		return Result{}, fmt.Errorf("close credential key file: %w", err)
	}

	rec := sqlite.SetupRecord{
		WorkspaceID:       uuid.NewString(),
		Workspace:         workspaceName,
		AdminID:           uuid.NewString(),
		Username:          username,
		PasswordHash:      hash,
		MediaRoot:         mediaRoot,
		CredentialKeyFile: keyFile,
	}
	if err := s.store.CreateInitial(ctx, rec, time.Now()); err != nil {
		_ = os.Remove(keyFile)
		return Result{}, err
	}
	return Result{
		WorkspaceID:       rec.WorkspaceID,
		AdminID:           rec.AdminID,
		Username:          rec.Username,
		MediaRoot:         mediaRoot,
		CredentialKey:     encodedKey,
		CredentialKeyFile: keyFile,
	}, nil
}

func isWithin(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func isFilesystemRoot(path string) bool {
	clean := filepath.Clean(path)
	return clean == string(filepath.Separator) || filepath.Dir(clean) == clean
}
