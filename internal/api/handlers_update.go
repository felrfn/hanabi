package api

import (
	"net/http"
	"strings"
	"time"
)

func (s *Server) allowManualUpdateCheck(adminID string) bool {
	now := time.Now()
	cutoff := now.Add(-5 * time.Minute)
	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	if s.updateLastSweep.IsZero() || now.Sub(s.updateLastSweep) >= 5*time.Minute {
		sweepWindow(s.updateChecks, cutoff)
		s.updateLastSweep = now
	}
	entries := pruneWindow(s.updateChecks[adminID], cutoff)
	if len(entries) >= 3 {
		s.updateChecks[adminID] = entries
		return false
	}
	s.updateChecks[adminID] = append(entries, now)
	return true
}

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
	if !s.allowManualUpdateCheck(admin.ID) {
		writeError(w, http.StatusTooManyRequests, "too_many_requests", "too many update checks; try again later")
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
