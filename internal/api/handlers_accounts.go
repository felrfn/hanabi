package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/felrfn/hanabi/pkg/accounts"
	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/models"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func (s *Server) handlePlatforms(w http.ResponseWriter, r *http.Request) {
	_, _, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"platforms": accounts.Platforms})
}

func (s *Server) handleListCategories(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	categories, err := s.accounts.ListCategories(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load categories")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": categories})
}

func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	category, err := s.accounts.CreateCategory(r.Context(), admin.WorkspaceID, admin.Username, req.Name)
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"category": category})
}

func (s *Server) handleUpdateCategory(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		Name     string `json:"name"`
		Archived bool   `json:"archived"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	if err := s.accounts.UpdateCategory(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "categoryID"), req.Name, req.Archived); err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (s *Server) handleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	outcome, err := s.accounts.DeleteCategory(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "categoryID"))
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeDeletionOutcome(w, outcome)
}

func (s *Server) handleListProfiles(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	if query.Has("page") || query.Has("page_size") {
		page, pageSize, _ := parsePagination(r, 20)
		profiles, pagination, err := s.accounts.ListProfilesPage(r.Context(), admin.WorkspaceID, page, pageSize)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to load accounts")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"profiles": profiles, "pagination": pagination})
		return
	}
	profiles, err := s.accounts.ListProfiles(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load accounts")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": profiles})
}

func (s *Server) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req accounts.ProfileInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	profile, err := s.accounts.CreateProfile(r.Context(), admin.WorkspaceID, admin.Username, req)
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"profile": profile})
}

func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	profile, err := s.accounts.GetProfile(r.Context(), admin.WorkspaceID, chi.URLParam(r, "profileID"))
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req accounts.ProfileInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	profile, err := s.accounts.UpdateProfile(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "profileID"), req)
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (s *Server) handleDeleteProfile(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	outcome, err := s.accounts.DeleteProfile(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "profileID"))
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeDeletionOutcome(w, outcome)
}

func (s *Server) handleUpdateSocialAccount(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req accounts.SocialAccountInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	profile, err := s.accounts.UpdateSocialAccount(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "accountID"), req)
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (s *Server) handleDeleteSocialAccount(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	outcome, err := s.accounts.DeleteSocialAccount(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "accountID"))
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeDeletionOutcome(w, outcome)
}

func (s *Server) handleSetCredentialOverride(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req accounts.OverrideInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	profile, err := s.accounts.SetCredentialOverride(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "accountID"), req)
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (s *Server) handleClearCredentialOverride(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	profile, err := s.accounts.ClearCredentialOverride(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "accountID"))
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (s *Server) handleRevealProfileCredentials(w http.ResponseWriter, r *http.Request) {
	s.revealCredentials(w, r, func(admin models.Admin) (accounts.RevealResult, error) {
		return s.accounts.RevealProfileCredentials(r.Context(), admin.WorkspaceID, chi.URLParam(r, "profileID"))
	}, "account_profile", chi.URLParam(r, "profileID"))
}

func (s *Server) handleRevealSocialAccountCredentials(w http.ResponseWriter, r *http.Request) {
	s.revealCredentials(w, r, func(admin models.Admin) (accounts.RevealResult, error) {
		return s.accounts.RevealSocialAccountCredentials(r.Context(), admin.WorkspaceID, chi.URLParam(r, "accountID"))
	}, "social_account", chi.URLParam(r, "accountID"))
}

func (s *Server) revealCredentials(w http.ResponseWriter, r *http.Request, load func(models.Admin) (accounts.RevealResult, error), entityType, entityID string) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	if unlocked, _ := s.sessions.CredentialStatus(r); !unlocked {
		writeError(w, http.StatusForbidden, "credential_locked", "credential access is locked")
		return
	}
	result, err := load(admin)
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	if _, unlocked, err := s.sessions.RefreshCredentialAccess(w, r); err != nil || !unlocked {
		writeError(w, http.StatusForbidden, "credential_locked", "credential access is locked")
		return
	}
	action := "view"
	var body struct {
		Action string `json:"action"`
	}
	if r.Body != nil && r.ContentLength > 0 && decodeJSON(r, &body) == nil && body.Action == "copy" {
		action = "copy"
	}
	_ = s.store.LogActivity(r.Context(), admin.WorkspaceID, admin.Username, "credentials."+action, entityType, entityID, nil)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleCredentialStatus(w http.ResponseWriter, r *http.Request) {
	_, _, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	unlocked, until := s.sessions.CredentialStatus(r)
	expiresAt := any(nil)
	if unlocked {
		expiresAt = time.Unix(until, 0).UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"unlocked":        unlocked,
		"expires_at":      expiresAt,
		"vault_available": s.vault.Available(),
	})
}

func (s *Server) handleCredentialUnlock(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	s.unlockMu.Lock()
	failures := pruneFailures(s.unlockFailures[admin.ID])
	s.unlockFailures[admin.ID] = failures
	tooMany := len(failures) >= 5
	s.unlockMu.Unlock()
	if tooMany {
		writeError(w, http.StatusTooManyRequests, "too_many_attempts", "too many unlock attempts; try again later")
		return
	}
	if err := s.auth.VerifyPassword(admin, req.Password); err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			s.unlockMu.Lock()
			s.unlockFailures[admin.ID] = append(pruneFailures(s.unlockFailures[admin.ID]), time.Now())
			s.unlockMu.Unlock()
			writeError(w, http.StatusBadRequest, "invalid_current_password", "current password is incorrect")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to verify password")
		return
	}
	s.unlockMu.Lock()
	delete(s.unlockFailures, admin.ID)
	s.unlockMu.Unlock()
	if !s.vault.Available() {
		writeError(w, http.StatusServiceUnavailable, "vault_unavailable", "credential master key is unavailable")
		return
	}
	until, err := s.sessions.UnlockCredentials(w, r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to unlock credentials")
		return
	}
	_ = s.store.LogActivity(r.Context(), admin.WorkspaceID, admin.Username, "credentials.unlocked", "admin", admin.ID, nil)
	writeJSON(w, http.StatusOK, map[string]any{
		"unlocked":   true,
		"expires_at": time.Unix(until, 0).UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleCredentialLock(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	if err := s.sessions.LockCredentials(w, r); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to lock credentials")
		return
	}
	_ = s.store.LogActivity(r.Context(), admin.WorkspaceID, admin.Username, "credentials.locked", "admin", admin.ID, nil)
	writeJSON(w, http.StatusOK, map[string]any{"unlocked": false})
}

func pruneFailures(entries []time.Time) []time.Time {
	cutoff := time.Now().Add(-5 * time.Minute)
	out := entries[:0]
	for _, entry := range entries {
		if entry.After(cutoff) {
			out = append(out, entry)
		}
	}
	return out
}

func (s *Server) handleListGroups(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	if query.Has("page") || query.Has("page_size") {
		page, pageSize, _ := parsePagination(r, 20)
		groups, pagination, err := s.accounts.ListGroupsPage(r.Context(), admin.WorkspaceID, page, pageSize)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to load groups")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"groups": groups, "pagination": pagination})
		return
	}
	groups, err := s.accounts.ListGroups(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load groups")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": groups})
}

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		Name       string   `json:"name"`
		AccountIDs []string `json:"account_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	group, err := s.accounts.CreateGroup(r.Context(), admin.WorkspaceID, admin.Username, req.Name, req.AccountIDs)
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"group": group})
}

func (s *Server) handleUpdateGroup(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		Name       string   `json:"name"`
		Archived   bool     `json:"archived"`
		AccountIDs []string `json:"account_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	group, err := s.accounts.UpdateGroup(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "groupID"), req.Name, req.Archived, req.AccountIDs)
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"group": group})
}

func (s *Server) handleDeleteGroup(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	outcome, err := s.accounts.DeleteGroup(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "groupID"))
	if err != nil {
		writeAccountsError(w, err)
		return
	}
	writeDeletionOutcome(w, outcome)
}

func writeAccountsError(w http.ResponseWriter, err error) {
	var appErr *accounts.Error
	switch {
	case errors.As(err, &appErr):
		if appErr.Field != "" {
			writeFieldError(w, http.StatusBadRequest, appErr.Code, appErr.Message, map[string]string{appErr.Field: appErr.Message})
		} else {
			writeError(w, http.StatusBadRequest, appErr.Code, appErr.Message)
		}
	case errors.Is(err, sqlite.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
	default:
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "conflict", "resource already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "request failed")
	}
}
