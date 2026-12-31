package api

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/backup"
	"github.com/felrfn/hanabi/pkg/media"
	"github.com/felrfn/hanabi/pkg/reset"
)

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	workspaceName, err := s.store.WorkspaceName(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load workspace")
		return
	}
	settings, err := s.store.WorkspaceSettings(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load settings")
		return
	}
	mediaRoot := settings.MediaRoot
	if mediaRoot == "" {
		mediaRoot = s.cfg.MediaRoot
	}
	keyFile := settings.CredentialKeyFile
	if keyFile == "" {
		keyFile = s.cfg.CredentialKeyFile
	}
	keyAvailable := false
	if _, err := os.Stat(keyFile); err == nil {
		keyAvailable = true
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"workspace": map[string]any{"name": workspaceName},
		"admin":     map[string]any{"username": admin.Username},
		"settings": map[string]any{
			"media_root":            mediaRoot,
			"max_upload_bytes":      settings.MaxUploadBytes,
			"allowed_mime_types":    settings.AllowedMIMETypes,
			"upload_interval_unit":  settings.UploadIntervalUnit,
			"upload_interval_value": settings.UploadIntervalValue,
			"update_check_enabled":  settings.UpdateCheckEnabled,
		},
		"locations": map[string]any{
			"data_dir":            s.cfg.DataDir,
			"config_dir":          s.cfg.ConfigDir,
			"database_path":       s.cfg.DatabasePath,
			"media_root":          mediaRoot,
			"credential_key_file": keyFile,
		},
		"credential_key": map[string]any{
			"available": keyAvailable,
			"path":      keyFile,
		},
		"version": s.version,
	})
}

func (s *Server) handlePatchSettings(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	if !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		WorkspaceName       *string `json:"workspace_name"`
		Username            *string `json:"username"`
		MediaRoot           *string `json:"media_root"`
		MaxUploadBytes      *int64  `json:"max_upload_bytes"`
		AllowedMIMETypes    *string `json:"allowed_mime_types"`
		UploadIntervalUnit  *string `json:"upload_interval_unit"`
		UploadIntervalValue *int    `json:"upload_interval_value"`
		UpdateCheckEnabled  *bool   `json:"update_check_enabled"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	now := time.Now()
	changes := map[string]any{}
	if req.WorkspaceName != nil {
		name := strings.TrimSpace(*req.WorkspaceName)
		if name == "" || len(name) > 120 {
			writeError(w, http.StatusBadRequest, "invalid_workspace_name", "workspace name must be 1 to 120 characters")
			return
		}
		if err := s.store.UpdateWorkspaceName(r.Context(), admin.WorkspaceID, name, now); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to update workspace")
			return
		}
		changes["workspace_name"] = name
	}
	if req.Username != nil {
		username := strings.TrimSpace(*req.Username)
		if username == "" || len(username) > 64 {
			writeError(w, http.StatusBadRequest, "invalid_username", "username must be 1 to 64 characters")
			return
		}
		if err := s.store.UpdateAdminUsername(r.Context(), admin.ID, username, now); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				writeError(w, http.StatusConflict, "username_taken", "username is already in use")
				return
			}
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to update username")
			return
		}
		if err := s.sessions.UpdateUsername(w, r, username); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to refresh session")
			return
		}
		admin.Username = username
		changes["username"] = username
	}
	if req.MediaRoot != nil {
		newRoot := filepath.Clean(strings.TrimSpace(*req.MediaRoot))
		if strings.TrimSpace(*req.MediaRoot) == "" || !filepath.IsAbs(newRoot) {
			writeFieldError(w, http.StatusBadRequest, "invalid_media_root", "media root must be an absolute path", map[string]string{"media_root": "path must be absolute"})
			return
		}
		s.mediaMu.Lock()
		settings, settingsErr := s.store.WorkspaceSettings(r.Context(), admin.WorkspaceID)
		var moveErr error
		if settingsErr != nil {
			moveErr = settingsErr
		} else {
			oldRoot := settings.MediaRoot
			if oldRoot == "" {
				oldRoot = s.cfg.MediaRoot
			}
			keyFile := settings.CredentialKeyFile
			if keyFile == "" {
				keyFile = s.cfg.CredentialKeyFile
			}
			targets := resetTargetsFromConfig(configView{
				DataDir:           s.cfg.DataDir,
				ConfigDir:         s.cfg.ConfigDir,
				ConfigFile:        s.cfg.ConfigFile,
				DatabasePath:      s.cfg.DatabasePath,
				MediaRoot:         newRoot,
				CredentialKeyFile: keyFile,
			})
			if err := reset.Validate(targets); err != nil {
				moveErr = &media.Error{Code: "invalid_media_root", Message: err.Error()}
			} else if err := s.media.MoveRoot(r.Context(), oldRoot, newRoot); err != nil {
				moveErr = err
			} else if err := s.store.UpdateMediaRoot(r.Context(), admin.WorkspaceID, newRoot, now); err != nil {
				moveErr = err
			}
		}
		s.mediaMu.Unlock()
		if moveErr != nil {
			var mediaErr *media.Error
			if errors.As(moveErr, &mediaErr) {
				writeFieldError(w, http.StatusBadRequest, mediaErr.Code, mediaErr.Message, map[string]string{"media_root": mediaErr.Message})
				return
			}
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to move media root")
			return
		}
		changes["media_root"] = newRoot
	}
	if req.MaxUploadBytes != nil || req.AllowedMIMETypes != nil || req.UploadIntervalUnit != nil || req.UploadIntervalValue != nil {
		if err := s.content.UpdateWorkspaceOptions(r.Context(), admin.WorkspaceID, admin.Username, req.MaxUploadBytes, req.AllowedMIMETypes, req.UploadIntervalUnit, req.UploadIntervalValue); err != nil {
			writeContentError(w, err)
			return
		}
		changes["workspace_options"] = true
	}
	if req.UpdateCheckEnabled != nil {
		if err := s.update.SetAutoCheck(r.Context(), admin.WorkspaceID, *req.UpdateCheckEnabled); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to update update setting")
			return
		}
		changes["update_check_enabled"] = *req.UpdateCheckEnabled
	}
	if len(changes) > 0 {
		_ = s.store.LogActivity(r.Context(), admin.WorkspaceID, admin.Username, "settings.updated", "workspace", admin.WorkspaceID, changes)
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	if !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	err := s.auth.ChangePassword(r.Context(), admin, req.CurrentPassword, req.NewPassword)
	switch {
	case err == nil:
		_ = s.sessions.LockCredentials(w, r)
		writeJSON(w, http.StatusOK, map[string]any{"saved": true})
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusBadRequest, "invalid_current_password", "current password is incorrect")
	case strings.Contains(err.Error(), "at least 8"):
		writeError(w, http.StatusBadRequest, "password_too_short", "password must be at least 8 characters")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to change password")
	}
}

func (s *Server) handleBackupDownload(w http.ResponseWriter, r *http.Request) {
	_, _, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	tmpDir, err := os.MkdirTemp("", "hanabi-backup-download-*")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to prepare backup")
		return
	}
	defer os.RemoveAll(tmpDir)
	name := backup.FileName(time.Now())
	dest := filepath.Join(tmpDir, name)
	if err := backup.Snapshot(r.Context(), s.store.Write.DB, dest); err != nil {
		writeError(w, http.StatusInternalServerError, "backup_failed", "failed to create database backup")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, dest)
}
