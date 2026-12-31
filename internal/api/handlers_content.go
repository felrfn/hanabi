package api

import (
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/felrfn/hanabi/pkg/content"
	"github.com/felrfn/hanabi/pkg/media"
	"github.com/felrfn/hanabi/pkg/moderation"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func (s *Server) handleUploadMedia(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	s.mediaMu.RLock()
	defer s.mediaMu.RUnlock()
	settings, err := s.store.WorkspaceSettings(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load upload settings")
		return
	}
	multipartReader, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid multipart upload")
		return
	}
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	for {
		part, err := multipartReader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "invalid multipart upload")
			return
		}
		if part.FormName() == "kind" {
			data, readErr := io.ReadAll(io.LimitReader(part, 64))
			_ = part.Close()
			if readErr != nil {
				writeError(w, http.StatusBadRequest, "invalid_request", "invalid media kind")
				return
			}
			kind = strings.TrimSpace(string(data))
			continue
		}
		if part.FormName() != "file" || part.FileName() == "" {
			_ = part.Close()
			continue
		}
		asset, err := s.media.Upload(r.Context(), admin.WorkspaceID, admin.Username, settings.MediaRoot, kind, part.FileName(), part, settings.MaxUploadBytes, settings.AllowedMIMETypes)
		_ = part.Close()
		if err != nil {
			var mediaErr *media.Error
			if errors.As(err, &mediaErr) {
				writeError(w, http.StatusBadRequest, mediaErr.Code, mediaErr.Message)
				return
			}
			writeError(w, http.StatusInternalServerError, "internal_error", "upload failed")
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"media": asset})
		return
	}
	writeError(w, http.StatusBadRequest, "invalid_request", "file field is required")
}

func (s *Server) handleServeMedia(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	settings, err := s.store.WorkspaceSettings(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load media settings")
		return
	}
	path, mimeType, err := s.media.Open(r.Context(), admin.WorkspaceID, chi.URLParam(r, "mediaID"), settings.MediaRoot)
	if err != nil {
		var mediaErr *media.Error
		if errors.As(err, &mediaErr) {
			writeError(w, http.StatusNotFound, "not_found", "media not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to open media")
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, path)
}

func (s *Server) handleServeMediaThumbnail(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	settings, err := s.store.WorkspaceSettings(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load media settings")
		return
	}
	path, mimeType, err := s.media.OpenThumbnail(r.Context(), admin.WorkspaceID, chi.URLParam(r, "mediaID"), settings.MediaRoot)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "thumbnail not found")
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, path)
}

func (s *Server) handleListContents(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	page, pageSize, _ := parsePagination(r, 24)
	items, pagination, err := s.content.ListContentsPage(r.Context(), admin.WorkspaceID, r.URL.Query().Get("stage"), page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load content")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"contents": items, "pagination": pagination})
}

func (s *Server) handleSearchDistributions(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	page, pageSize, _ := parsePagination(r, 20)
	items, pagination, err := s.content.SearchPublishedDistributions(r.Context(), admin.WorkspaceID, r.URL.Query().Get("query"), page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to search distributions")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"distributions": items, "pagination": pagination})
}

func (s *Server) handleMoveContentsToCart(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		ContentIDs []string `json:"content_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	moved, err := s.content.MoveContentsToCart(r.Context(), admin.WorkspaceID, admin.Username, req.ContentIDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to move targets to cart")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"moved": moved})
}

func (s *Server) handleDeleteContent(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	outcome, err := s.content.DeleteContent(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "contentID"))
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeDeletionOutcome(w, outcome)
}

func (s *Server) handleCreateContent(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req content.CreateContentInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.content.CreateContent(r.Context(), admin.WorkspaceID, admin.Username, req)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"content": item})
}

func (s *Server) handleGetContent(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	item, err := s.content.GetContent(r.Context(), admin.WorkspaceID, chi.URLParam(r, "contentID"))
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"content": item})
}

func (s *Server) handleUpdateContent(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req content.UpdateContentInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.content.UpdateContent(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "contentID"), req)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"content": item})
}

func (s *Server) handleCreateContentComment(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req content.ContentCommentInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.content.CreateContentComment(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "contentID"), req)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"content": item})
}

func (s *Server) handleUpdateContentComment(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req content.ContentCommentInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.content.UpdateContentComment(r.Context(), admin.WorkspaceID, admin.Username,
		chi.URLParam(r, "contentID"), chi.URLParam(r, "commentID"), req)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"content": item})
}

func (s *Server) handleDeleteContentComment(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	item, err := s.content.DeleteContentComment(r.Context(), admin.WorkspaceID, admin.Username,
		chi.URLParam(r, "contentID"), chi.URLParam(r, "commentID"))
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"content": item})
}

func (s *Server) handleCreateVariant(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req content.CreateVariantInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.content.CreateVariant(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "contentID"), req)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"content": item})
}

func (s *Server) handleUpdateVariant(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req content.UpdateVariantInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	item, err := s.content.UpdateVariant(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "variantID"), req)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"content": item})
}

func (s *Server) handleAddTargets(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req content.TargetInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	result, err := s.content.AddTargets(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "contentID"), req)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleUpdateDistribution(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req content.UpdateDistributionInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	dist, err := s.content.UpdateDistribution(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "distributionID"), req)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"distribution": dist})
}

func (s *Server) handleGetQueue(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	queue, err := s.content.Queue(r.Context(), admin.WorkspaceID, chi.URLParam(r, "accountID"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load queue")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"queue": queue})
}

func (s *Server) handleReorderQueue(w http.ResponseWriter, r *http.Request) {
	sess, admin, ok := s.requireAdmin(w, r)
	if !ok || !s.requireCSRF(w, r, sess) {
		return
	}
	var req struct {
		DistributionIDs []string `json:"distribution_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	queue, err := s.content.ReorderQueue(r.Context(), admin.WorkspaceID, admin.Username, chi.URLParam(r, "accountID"), req.DistributionIDs)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"queue": queue})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	data, err := s.content.Dashboard(r.Context(), admin.WorkspaceID, r.URL.Query().Get("timezone"))
	if err != nil {
		writeContentError(w, err)
		return
	}
	pending, err := s.publishing.PendingComments(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load pending comments")
		return
	}
	linksToCheck, err := s.publishing.LinksToCheck(r.Context(), admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load link checks")
		return
	}
	openModeration, err := s.moderation.ListCases(r.Context(), admin.WorkspaceID, moderation.CaseFilter{Status: "open"})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load moderation cases")
		return
	}
	taskItems, err := s.tasks.List(r.Context(), admin.WorkspaceID, "open", 5)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ready":            data.Ready,
		"scheduled":        data.Scheduled,
		"pending_comments": pending,
		"links_to_check":   linksToCheck,
		"open_moderation":  openModeration,
		"tasks":            taskItems,
	})
}

func (s *Server) handleCalendar(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	month := r.URL.Query().Get("month")
	timezone := r.URL.Query().Get("timezone")
	if month == "" {
		computed, err := content.MonthForTimezone(timezone)
		if err != nil {
			writeContentError(w, err)
			return
		}
		month = computed
	}
	items, err := s.content.Calendar(r.Context(), admin.WorkspaceID, month, timezone)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"month": month, "items": items})
}

func (s *Server) handlePublicReference(w http.ResponseWriter, r *http.Request) {
	if !s.allowPublicLookup(r) {
		writeError(w, http.StatusTooManyRequests, "too_many_requests", "too many public lookups; try again later")
		return
	}
	ref, err := s.content.PublicReference(r.Context(), chi.URLParam(r, "code"))
	if err != nil {
		var contentErr *content.Error
		if errors.As(err, &contentErr) && contentErr.Code == "not_found" {
			writeError(w, http.StatusNotFound, "not_found", "reference not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to resolve reference")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, ref)
}

func (s *Server) allowPublicLookup(r *http.Request) bool {
	host := r.RemoteAddr
	if parsed, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		host = parsed
	}
	now := time.Now()
	cutoff := now.Add(-time.Minute)
	s.publicMu.Lock()
	defer s.publicMu.Unlock()
	if s.publicLastSweep.IsZero() || now.Sub(s.publicLastSweep) >= time.Minute {
		sweepWindow(s.publicHits, cutoff)
		s.publicLastSweep = now
	}
	entries := pruneWindow(s.publicHits[host], cutoff)
	if len(entries) >= 60 {
		s.publicHits[host] = entries
		return false
	}
	s.publicHits[host] = append(entries, now)
	return true
}

func writeContentError(w http.ResponseWriter, err error) {
	var appErr *content.Error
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
