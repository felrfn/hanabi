package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/felrfn/hanabi/pkg/publishing"
	"github.com/felrfn/hanabi/pkg/tasks"
)

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	limit := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
			if limit > 200 {
				limit = 200
			}
		}
	}
	items, err := s.tasks.List(r.Context(), admin.WorkspaceID, r.URL.Query().Get("status"), limit)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req tasks.UpdateInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	task, err := s.tasks.Update(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "taskID"), req)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"task": task})
}

func (s *Server) handleReorderTasks(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		TaskIDs []string `json:"task_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	items, err := s.tasks.Reorder(r.Context(), admin.WorkspaceID, admin.Username, req.TaskIDs)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (s *Server) handlePostingSession(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		DistributionIDs []string `json:"distribution_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	session, err := s.content.PostingSession(r.Context(), admin.WorkspaceID, chi.URLParam(r, "contentID"), req.DistributionIDs)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session": session})
}

func (s *Server) handleBulkPublish(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req publishing.BulkPublishInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	records, err := s.publishing.BulkPublish(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "contentID"), req)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": records, "count": len(records)})
}

func writeTaskError(w http.ResponseWriter, err error) {
	var appErr *tasks.Error
	switch {
	case errors.As(err, &appErr):
		status := http.StatusBadRequest
		if appErr.Code == "not_found" {
			status = http.StatusNotFound
		}
		if appErr.Field != "" {
			writeFieldError(w, status, appErr.Code, appErr.Message, map[string]string{appErr.Field: appErr.Message})
		} else {
			writeError(w, status, appErr.Code, appErr.Message)
		}
	default:
		writeError(w, http.StatusInternalServerError, "internal_error", "request failed")
	}
}
