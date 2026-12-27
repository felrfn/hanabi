package api

import (
	"net/http"
	"strings"
)

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	status, err := s.update.Status(r.Context(), admin.WorkspaceID, s.version)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load update status")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"update": status})
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	status, err := s.update.Check(r.Context(), admin.WorkspaceID, s.version, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to check for updates")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"update": status})
}

func (s *Server) handleUpdateDismiss(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		Version string `json:"version"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	if _, err := s.update.Dismiss(r.Context(), admin.WorkspaceID, strings.TrimSpace(req.Version)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to dismiss update")
		return
	}
	status, err := s.update.Status(r.Context(), admin.WorkspaceID, s.version)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load update status")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"update": status})
}
