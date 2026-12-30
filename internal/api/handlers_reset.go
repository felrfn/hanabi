package api

import (
	"errors"
	"net/http"
	"path/filepath"

	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/reset"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func resetTargetsFromConfig(cfg configView) reset.Targets {
	sessionKey := ""
	if cfg.ConfigDir != "" {
		sessionKey = filepath.Join(cfg.ConfigDir, "session.key")
	}
	pluginsDir := ""
	if cfg.DataDir != "" {
		pluginsDir = filepath.Join(cfg.DataDir, "plugins")
	}
	return reset.Targets{
		DataDir:           cfg.DataDir,
		ConfigDir:         cfg.ConfigDir,
		ConfigFile:        cfg.ConfigFile,
		DatabasePath:      cfg.DatabasePath,
		MediaRoot:         cfg.MediaRoot,
		CredentialKeyFile: cfg.CredentialKeyFile,
		SessionKeyFile:    sessionKey,
		PluginsDir:        pluginsDir,
	}
}

type configView struct {
	DataDir           string
	ConfigDir         string
	ConfigFile        string
	DatabasePath      string
	MediaRoot         string
	CredentialKeyFile string
}

func (s *Server) handleResetData(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		Password     string `json:"password"`
		Confirmation string `json:"confirmation"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	if req.Confirmation != "RESET" {
		writeFieldError(w, http.StatusBadRequest, "invalid_confirmation", "type RESET to confirm", map[string]string{
			"confirmation": "type RESET to confirm",
		})
		return
	}
	if err := s.auth.VerifyPassword(admin, req.Password); err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			writeFieldError(w, http.StatusBadRequest, "invalid_current_password", "current password is incorrect", map[string]string{
				"password": "current password is incorrect",
			})
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to verify password")
		return
	}
	mediaRoot := s.cfg.MediaRoot
	keyFile := s.cfg.CredentialKeyFile
	if settings, err := s.store.WorkspaceSettings(r.Context(), admin.WorkspaceID); err == nil {
		if settings.MediaRoot != "" {
			mediaRoot = settings.MediaRoot
		}
		if settings.CredentialKeyFile != "" {
			keyFile = settings.CredentialKeyFile
		}
	}
	targets := resetTargetsFromConfig(configView{
		DataDir: s.cfg.DataDir, ConfigDir: s.cfg.ConfigDir, ConfigFile: s.cfg.ConfigFile,
		DatabasePath: s.cfg.DatabasePath, MediaRoot: mediaRoot,
		CredentialKeyFile: keyFile,
	})
	if err := reset.Validate(targets); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_reset_path", err.Error())
		return
	}
	if err := s.store.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to close database")
		return
	}
	if err := reset.ResetData(targets); err != nil {
		if reopened, openErr := sqlite.Open(s.cfg.DatabasePath); openErr == nil {
			s.store.Adopt(reopened)
		}
		writeError(w, http.StatusInternalServerError, "reset_failed", "failed to reset data")
		return
	}
	reopened, err := sqlite.Open(s.cfg.DatabasePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "reset_failed", "failed to reopen database")
		return
	}
	s.store.Adopt(reopened)
	if s.vault != nil {
		s.vault.SetKeyPath(s.cfg.CredentialKeyFile)
	}
	_ = s.sessions.Logout(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"reset": true, "setup_required": true})
}
