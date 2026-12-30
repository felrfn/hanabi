package api

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/models"
	"github.com/felrfn/hanabi/pkg/reset"
	"github.com/felrfn/hanabi/pkg/setup"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func (s *Server) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	status, err := s.setup.Status(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to inspect setup state")
		return
	}
	configured := status.Configured
	if configured {
		writeJSON(w, http.StatusOK, map[string]any{"configured": true})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"configured":                  false,
		"data_dir":                    s.cfg.DataDir,
		"config_dir":                  s.cfg.ConfigDir,
		"database_path":               s.cfg.DatabasePath,
		"default_media_root":          s.cfg.MediaRoot,
		"default_credential_key_file": s.cfg.CredentialKeyFile,
	})
}

func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	var req setup.Request
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.MediaRoot) == "" {
		req.MediaRoot = s.cfg.MediaRoot
	}
	if strings.TrimSpace(req.CredentialKeyFile) == "" {
		req.CredentialKeyFile = s.cfg.CredentialKeyFile
	}
	req.MediaRoot = strings.TrimSpace(req.MediaRoot)
	req.CredentialKeyFile = strings.TrimSpace(req.CredentialKeyFile)
	if !filepath.IsAbs(req.MediaRoot) || !filepath.IsAbs(req.CredentialKeyFile) {
		writeFieldError(w, http.StatusBadRequest, "setup_invalid_path", "media root and credential key path must be absolute", map[string]string{
			"media_root":          "path must be absolute",
			"credential_key_file": "path must be absolute",
		})
		return
	}
	targets := resetTargetsFromConfig(configView{
		DataDir: s.cfg.DataDir, ConfigDir: s.cfg.ConfigDir, ConfigFile: s.cfg.ConfigFile,
		DatabasePath: s.cfg.DatabasePath, MediaRoot: filepath.Clean(req.MediaRoot),
		CredentialKeyFile: filepath.Clean(req.CredentialKeyFile),
	})
	if err := reset.Validate(targets); err != nil {
		writeError(w, http.StatusBadRequest, "setup_invalid_path", err.Error())
		return
	}
	result, err := s.setup.Setup(r.Context(), req)
	switch {
	case err == nil:
		if s.vault != nil {
			s.vault.SetKeyPath(result.CredentialKeyFile)
			_ = s.vault.Load()
		}
		writeJSON(w, http.StatusCreated, result)
	case errors.Is(err, setup.ErrAlreadySetup):
		writeError(w, http.StatusConflict, "setup_completed", "setup already completed")
	default:
		writeError(w, http.StatusBadRequest, "setup_invalid", err.Error())
	}
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	csrf, err := s.sessions.EnsureCSRF(w, r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to create session")
		return
	}
	sess, ok, _ := s.sessions.Current(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false, "csrf_token": csrf})
		return
	}
	if _, err := s.store.AdminByID(r.Context(), sess.AdminID); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false, "csrf_token": csrf})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"username":      sess.Username,
		"csrf_token":    csrf,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	sess, _, _ := s.sessions.Current(r)
	if !auth.ValidateCSRF(sess.CSRF, r.Header.Get("X-CSRF-Token")) {
		writeError(w, http.StatusForbidden, "csrf_invalid", "invalid CSRF token")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	admin, err := s.auth.Login(r.Context(), req.Username, req.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "invalid username or password")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "login failed")
		return
	}
	token, err := s.sessions.Login(w, r, admin.ID, admin.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to create session")
		return
	}
	_ = s.store.LogActivity(r.Context(), admin.WorkspaceID, admin.Username, "auth.login", "admin", admin.ID, nil)
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "username": admin.Username, "csrf_token": token})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	if !s.requireCSRF(w, r, sess) {
		return
	}
	if err := s.sessions.Logout(w, r); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "logout failed")
		return
	}
	_ = s.store.LogActivity(r.Context(), admin.WorkspaceID, admin.Username, "auth.logout", "admin", admin.ID, nil)
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) (auth.Session, models.Admin, bool) {
	sess, ok, _ := s.sessions.Current(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "login required")
		return auth.Session{}, models.Admin{}, false
	}
	admin, err := s.store.AdminByID(r.Context(), sess.AdminID)
	if errors.Is(err, sqlite.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "login required")
		return auth.Session{}, models.Admin{}, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load admin")
		return auth.Session{}, models.Admin{}, false
	}
	return sess, admin, true
}

func (s *Server) requireCSRF(w http.ResponseWriter, r *http.Request, sess auth.Session) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	if !auth.ValidateCSRF(sess.CSRF, r.Header.Get("X-CSRF-Token")) {
		writeError(w, http.StatusForbidden, "csrf_invalid", "invalid CSRF token")
		return false
	}
	return true
}
