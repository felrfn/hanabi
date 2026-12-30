package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/felrfn/hanabi/pkg/moderation"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func (s *Server) handleListModerationCategories(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	categories, err := s.moderation.ListCategories(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load moderation categories")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": categories})
}

func (s *Server) handleCreateModerationCategory(w http.ResponseWriter, r *http.Request) {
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
	category, err := s.moderation.CreateCategory(r.Context(), admin.WorkspaceID, admin.Username, req.Name)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"category": category})
}

func (s *Server) handleUpdateModerationCategory(w http.ResponseWriter, r *http.Request) {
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
	if err := s.moderation.UpdateCategory(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "categoryID"), req.Name, req.Archived); err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (s *Server) handleDeleteModerationCategory(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	outcome, err := s.moderation.DeleteCategory(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "categoryID"))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeDeletionOutcome(w, outcome)
}

func (s *Server) handleListModerationCases(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	page, pageSize, _ := parsePagination(r, 20)
	items, pagination, err := s.moderation.ListCasesPage(r.Context(), admin.WorkspaceID, moderation.CaseFilter{
		Status: query.Get("status"), CaseType: query.Get("case_type"),
		TargetType: query.Get("target_type"), ReasonCategoryID: query.Get("reason_category_id"),
		Platform: query.Get("platform"), AccountID: query.Get("account_id"),
		From: query.Get("from"), To: query.Get("to"), Query: query.Get("q"),
	}, page, pageSize)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cases": items, "pagination": pagination})
}

func (s *Server) handleCreateModerationCase(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req moderation.CreateCaseInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.moderation.CreateCase(r.Context(), admin.WorkspaceID, admin.Username, req)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"case": item})
}

func (s *Server) handleGetModerationCase(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	item, err := s.moderation.GetCase(r.Context(), admin.WorkspaceID, chi.URLParam(r, "caseID"))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"case": item})
}

func (s *Server) handleUpdateModerationCase(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.moderation.UpdateCaseStatus(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "caseID"), req.Status)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"case": item})
}

func (s *Server) handleLinkModerationDistribution(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		DistributionID string `json:"distribution_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.moderation.LinkDistribution(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "caseID"), req.DistributionID)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"case": item})
}

func (s *Server) handleReplacementPreview(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	preview, err := s.moderation.ReplacementPreview(r.Context(), admin.WorkspaceID, query.Get("case_id"), query.Get("distribution_id"))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preview": preview})
}

func (s *Server) handleCreateReplacement(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req moderation.ReplacementInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	distribution, err := s.moderation.CreateReplacementDistribution(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "caseID"), req)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"distribution": distribution})
}

func (s *Server) handleCommentReplacementPreview(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	preview, err := s.moderation.CommentReplacementPreview(r.Context(), admin.WorkspaceID, chi.URLParam(r, "caseID"), r.URL.Query().Get("comment_id"))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preview": preview})
}

func writeModerationError(w http.ResponseWriter, err error) {
	var appErr *moderation.Error
	switch {
	case errors.As(err, &appErr):
		status := http.StatusBadRequest
		if appErr.Code == "not_found" {
			status = http.StatusNotFound
		} else if appErr.Code == "reason_exists" || appErr.Code == "case_not_open" {
			status = http.StatusConflict
		}
		if appErr.Field != "" {
			writeFieldError(w, status, appErr.Code, appErr.Message, map[string]string{appErr.Field: appErr.Message})
		} else {
			writeError(w, status, appErr.Code, appErr.Message)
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
