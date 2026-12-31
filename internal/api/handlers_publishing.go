package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/felrfn/hanabi/pkg/publishing"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func (s *Server) handleListLinks(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	page, pageSize := 1, 0
	if r.URL.Query().Get("page") != "" || r.URL.Query().Get("page_size") != "" {
		page, pageSize, _ = parsePagination(r, 12)
	}
	links, pagination, err := s.publishing.ListLinksPage(
		r.Context(), admin.WorkspaceID,
		r.URL.Query().Get("filter"), r.URL.Query().Get("query"), r.URL.Query().Get("sort"),
		page, pageSize,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load links")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": links, "pagination": pagination})
}

func (s *Server) handleGetLink(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	detail, err := s.publishing.GetLinkDetail(r.Context(), admin.WorkspaceID, chi.URLParam(r, "linkID"))
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"link": detail.Link, "usages": detail.Usages, "replacements": detail.Replacements,
	})
}

func (s *Server) handlePreviewLinkReplacement(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req publishing.LinkReplacementInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	preview, err := s.publishing.PreviewLinkReplacement(r.Context(), admin.WorkspaceID, chi.URLParam(r, "linkID"), req)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preview": preview})
}

func (s *Server) handleReplaceLink(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req publishing.LinkReplacementInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	result, err := s.publishing.ReplaceLink(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "linkID"), req)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": result})
}

func (s *Server) handleCreateLink(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req publishing.LinkInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	link, err := s.publishing.CreateLink(r.Context(), admin.WorkspaceID, admin.Username, req)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"link": link})
}

func (s *Server) handleUpdateLink(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req publishing.LinkInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	if err := s.publishing.UpdateLink(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "linkID"), req); err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (s *Server) handleDeleteLink(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	outcome, err := s.publishing.DeleteLink(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "linkID"))
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeDeletionOutcome(w, outcome)
}

func (s *Server) handleGetDistribution(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	distID := chi.URLParam(r, "distributionID")
	dist, err := s.store.GetDistribution(r.Context(), admin.WorkspaceID, distID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "distribution not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load distribution")
		return
	}
	comments, err := s.publishing.ListComments(r.Context(), admin.WorkspaceID, distID)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	var record any
	if rec, err := s.publishing.PublicationRecord(r.Context(), admin.WorkspaceID, distID); err == nil {
		record = rec
	}
	moderationSummary, err := s.moderation.DistributionModeration(r.Context(), admin.WorkspaceID, distID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load distribution moderation")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"distribution":       dist,
		"comments":           comments,
		"publication_record": record,
		"moderation":         moderationSummary,
	})
}

func (s *Server) handleListComments(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	comments, err := s.publishing.ListComments(r.Context(), admin.WorkspaceID, chi.URLParam(r, "distributionID"))
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": comments})
}

func (s *Server) handleCreateComment(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req publishing.CommentInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	comment, err := s.publishing.CreateComment(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "distributionID"), req)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"comment": comment})
}

func (s *Server) handleUpdateComment(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req publishing.CommentInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	comment, err := s.publishing.UpdateComment(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "commentID"), req)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comment": comment})
}

func (s *Server) handleDeleteComment(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	outcome, err := s.publishing.DeleteComment(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "commentID"))
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeDeletionOutcome(w, outcome)
}

func (s *Server) handleReorderComments(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		CommentIDs []string `json:"comment_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	comments, err := s.publishing.ReorderComments(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "distributionID"), req.CommentIDs)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": comments})
}

func (s *Server) handleUpdateLinkUsage(w http.ResponseWriter, r *http.Request) {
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
	if err := s.publishing.UpdateLinkUsage(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "usageID"), req.Status); err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (s *Server) handlePublishDistribution(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req publishing.PublishInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	record, err := s.publishing.PublishDistribution(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "distributionID"), req)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"publication_record": record})
}

func (s *Server) handleUpdatePublicationRecord(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		PublishedAt string `json:"published_at"`
		URL         string `json:"url"`
		Note        string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	record, err := s.publishing.UpdatePublicationRecord(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "recordID"), req.PublishedAt, req.URL, req.Note)
	if err != nil {
		writePublishingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "publication_record": record})
}

func (s *Server) handlePublicationHistory(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	page, pageSize, _ := parsePagination(r, 20)
	items, pagination, err := s.publishing.PublicationHistoryPage(r.Context(), admin.WorkspaceID, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load publication history")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "pagination": pagination})
}

func (s *Server) handleActivityHistory(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	page, pageSize, _ := parsePagination(r, 30)
	items, pagination, err := s.publishing.ActivityHistoryPage(r.Context(), admin.WorkspaceID, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load activity history")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "pagination": pagination})
}

func writePublishingError(w http.ResponseWriter, err error) {
	var appErr *publishing.Error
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
