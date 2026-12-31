package publishing

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/felrfn/hanabi/pkg/deletion"
	"github.com/felrfn/hanabi/pkg/models"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

type Error struct {
	Code    string
	Field   string
	Message string
}

func (e *Error) Error() string { return e.Message }

func invalid(code, field, message string) error {
	return &Error{Code: code, Field: field, Message: message}
}

type Service struct {
	store *sqlite.Store
}

func NewService(store *sqlite.Store) *Service {
	return &Service{store: store}
}

type LinkInput struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Notes    string `json:"notes"`
	Archived bool   `json:"archived"`
}

func validateLink(input *LinkInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.URL = strings.TrimSpace(input.URL)
	input.Notes = strings.TrimSpace(input.Notes)
	if input.Name == "" || len(input.Name) > 160 {
		return invalid("invalid_link_name", "name", "link name must be 1 to 160 characters")
	}
	parsed, err := url.ParseRequestURI(input.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return invalid("invalid_link_url", "url", "link URL must be an absolute http or https URL")
	}
	return nil
}

func (s *Service) ListLinks(ctx context.Context, workspaceID string) ([]models.Link, error) {
	return s.store.ListLinks(ctx, workspaceID)
}

func (s *Service) ListLinksPage(ctx context.Context, workspaceID, filter, query, sort string, page, pageSize int) ([]models.Link, models.Pagination, error) {
	filter = strings.TrimSpace(filter)
	if filter != "active" && filter != "archived" && filter != "all" {
		filter = "all"
	}
	sort = strings.TrimSpace(sort)
	switch sort {
	case "name_asc", "name_desc", "usage_desc", "usage_asc", "newest":
	default:
		sort = "name_asc"
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 0 {
		pageSize = 0
	}
	limit, offset := 0, 0
	if pageSize > 0 {
		limit = pageSize
		offset = (page - 1) * pageSize
	}
	items, total, err := s.store.ListLinksPage(ctx, workspaceID, filter, query, sort, limit, offset)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	totalPages := 0
	if total > 0 && pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return items, models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

type LinkDetail struct {
	Link         models.Link              `json:"link"`
	Usages       []models.LinkUsage       `json:"usages"`
	Replacements []models.LinkReplacement `json:"replacements"`
}

func (s *Service) GetLinkDetail(ctx context.Context, workspaceID, linkID string) (LinkDetail, error) {
	link, err := s.store.GetLink(ctx, workspaceID, linkID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return LinkDetail{}, invalid("not_found", "", "link not found")
		}
		return LinkDetail{}, err
	}
	usages, err := s.store.LinkUsagesForLink(ctx, workspaceID, linkID)
	if err != nil {
		return LinkDetail{}, err
	}
	replacements, err := s.store.ListLinkReplacements(ctx, workspaceID, linkID)
	if err != nil {
		return LinkDetail{}, err
	}
	link.UsageLocations = usages
	link.UsageCount = len(usages)
	return LinkDetail{Link: link, Usages: usages, Replacements: replacements}, nil
}

type LinkReplacementInput struct {
	NewLinkID string     `json:"new_link_id"`
	NewLink   *LinkInput `json:"new_link"`
	UsageIDs  []string   `json:"usage_ids"`
}

type LinkReplacementPreview struct {
	OldLink models.Link        `json:"old_link"`
	NewLink models.Link        `json:"new_link"`
	Usages  []models.LinkUsage `json:"usages"`
}

type LinkReplacementResult struct {
	ID           string `json:"id"`
	OldLinkID    string `json:"old_link_id"`
	NewLinkID    string `json:"new_link_id"`
	AppliedCount int    `json:"applied_count"`
	TaskCount    int    `json:"task_count"`
}

func (s *Service) resolveReplacementLinks(ctx context.Context, workspaceID, oldLinkID, newLinkID string, newLink *LinkInput) (models.Link, models.Link, error) {
	oldLink, err := s.store.GetLink(ctx, workspaceID, oldLinkID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Link{}, models.Link{}, invalid("not_found", "", "link not found")
		}
		return models.Link{}, models.Link{}, err
	}
	newLinkID = strings.TrimSpace(newLinkID)
	if newLinkID != "" {
		if newLinkID == oldLinkID {
			return models.Link{}, models.Link{}, invalid("invalid_replacement_link", "new_link_id", "replacement link must differ from the old link")
		}
		target, err := s.store.GetLink(ctx, workspaceID, newLinkID)
		if err != nil {
			if errors.Is(err, sqlite.ErrNotFound) {
				return models.Link{}, models.Link{}, invalid("not_found", "new_link_id", "replacement link not found")
			}
			return models.Link{}, models.Link{}, err
		}
		if target.Archived {
			return models.Link{}, models.Link{}, invalid("invalid_replacement_link", "new_link_id", "replacement link must be active")
		}
		return oldLink, target, nil
	}
	if newLink == nil {
		return models.Link{}, models.Link{}, invalid("invalid_replacement_link", "new_link", "choose an active link or provide a new link")
	}
	input := *newLink
	if err := validateLink(&input); err != nil {
		return models.Link{}, models.Link{}, err
	}
	return oldLink, models.Link{Name: input.Name, URL: input.URL, Notes: input.Notes}, nil
}

func (s *Service) PreviewLinkReplacement(ctx context.Context, workspaceID, oldLinkID string, input LinkReplacementInput) (LinkReplacementPreview, error) {
	oldLink, target, err := s.resolveReplacementLinks(ctx, workspaceID, oldLinkID, input.NewLinkID, input.NewLink)
	if err != nil {
		return LinkReplacementPreview{}, err
	}
	usages, err := s.store.LinkUsagesForLink(ctx, workspaceID, oldLinkID)
	if err != nil {
		return LinkReplacementPreview{}, err
	}
	return LinkReplacementPreview{OldLink: oldLink, NewLink: target, Usages: usages}, nil
}

func (s *Service) ReplaceLink(ctx context.Context, workspaceID, actor, oldLinkID string, input LinkReplacementInput) (LinkReplacementResult, error) {
	_, target, err := s.resolveReplacementLinks(ctx, workspaceID, oldLinkID, input.NewLinkID, input.NewLink)
	if err != nil {
		return LinkReplacementResult{}, err
	}
	usages, err := s.store.LinkUsagesForLink(ctx, workspaceID, oldLinkID)
	if err != nil {
		return LinkReplacementResult{}, err
	}
	known := map[string]bool{}
	for _, usage := range usages {
		known[usage.ID] = true
	}
	selected := make([]string, 0, len(input.UsageIDs))
	seen := map[string]bool{}
	for _, id := range input.UsageIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		if !known[id] {
			return LinkReplacementResult{}, invalid("invalid_usage", "usage_ids", "link usage does not belong to this link")
		}
		seen[id] = true
		selected = append(selected, id)
	}
	record := sqlite.LinkReplacementRecord{
		WorkspaceID:  workspaceID,
		OldLinkID:    oldLinkID,
		NewLinkID:    target.ID,
		NewLinkName:  target.Name,
		NewLinkURL:   target.URL,
		NewLinkNotes: target.Notes,
		UsageIDs:     selected,
		CreatedBy:    actor,
		Now:          time.Now(),
	}
	result, err := s.store.ApplyLinkReplacement(ctx, record)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return LinkReplacementResult{}, invalid("not_found", "", "link not found")
		}
		return LinkReplacementResult{}, invalid("replacement_failed", "", err.Error())
	}
	out := LinkReplacementResult{
		ID: result.ID, OldLinkID: oldLinkID, NewLinkID: result.NewLinkID,
		AppliedCount: result.AppliedCount, TaskCount: result.TaskCount,
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "link.replaced", "link", oldLinkID, map[string]any{
		"new_link_id": result.NewLinkID, "replacement_id": result.ID,
		"applied_count": result.AppliedCount, "task_count": result.TaskCount,
	})
	return out, nil
}

func (s *Service) CreateLink(ctx context.Context, workspaceID, actor string, input LinkInput) (models.Link, error) {
	if err := validateLink(&input); err != nil {
		return models.Link{}, err
	}
	id := uuid.NewString()
	if err := s.store.CreateLink(ctx, sqlite.LinkRecord{
		ID: id, WorkspaceID: workspaceID, Name: input.Name, URL: input.URL, Notes: input.Notes, Now: time.Now(),
	}); err != nil {
		return models.Link{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "link.created", "link", id, map[string]any{"name": input.Name})
	return models.Link{ID: id, Name: input.Name, URL: input.URL, Notes: input.Notes}, nil
}

func (s *Service) UpdateLink(ctx context.Context, workspaceID, actor, linkID string, input LinkInput) error {
	if err := validateLink(&input); err != nil {
		return err
	}
	if err := s.store.UpdateLink(ctx, workspaceID, linkID, input.Name, input.URL, input.Notes, input.Archived, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return invalid("not_found", "", "link not found")
		}
		return err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "link.updated", "link", linkID, map[string]any{"name": input.Name, "archived": input.Archived})
	return nil
}

func (s *Service) DeleteLink(ctx context.Context, workspaceID, actor, linkID string) (deletion.Outcome, error) {
	outcome, err := s.store.DeleteLink(ctx, workspaceID, linkID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", invalid("not_found", "", "link not found")
		}
		return "", err
	}
	action := "link.deleted"
	if outcome == deletion.Archived {
		action = "link.archived"
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, action, "link", linkID, map[string]any{"via": "delete"})
	return outcome, nil
}

type CommentInput struct {
	Body              *string   `json:"body"`
	MediaIDs          *[]string `json:"media_ids"`
	LinkIDs           *[]string `json:"link_ids"`
	Status            *string   `json:"status"`
	ReplacesCommentID *string   `json:"replaces_comment_id"`
	Archived          *bool     `json:"archived"`
}

func (s *Service) ListComments(ctx context.Context, workspaceID, distributionID string) ([]models.Comment, error) {
	if _, err := s.store.GetDistribution(ctx, workspaceID, distributionID); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return nil, invalid("not_found", "", "distribution not found")
		}
		return nil, err
	}
	return s.store.ListComments(ctx, workspaceID, distributionID)
}

func (s *Service) ListArchivedComments(ctx context.Context, workspaceID string) ([]models.Comment, error) {
	return s.store.ListArchivedComments(ctx, workspaceID)
}

func validateCommentStatus(status string) error {
	if status != "pending" && status != "done" {
		return invalid("invalid_comment_status", "status", "comment status must be pending or done")
	}
	return nil
}

func (s *Service) CreateComment(ctx context.Context, workspaceID, actor, distributionID string, input CommentInput) (models.Comment, error) {
	body := ""
	if input.Body != nil {
		body = strings.TrimSpace(*input.Body)
	}
	var mediaIDs, linkIDs []string
	if input.MediaIDs != nil {
		mediaIDs = *input.MediaIDs
	}
	if input.LinkIDs != nil {
		linkIDs = *input.LinkIDs
	}
	if body == "" && len(mediaIDs) == 0 && len(linkIDs) == 0 {
		return models.Comment{}, invalid("comment_content_required", "body", "comment requires text, media, or a link")
	}
	position, err := s.store.NextCommentPosition(ctx, distributionID)
	if err != nil {
		return models.Comment{}, err
	}
	replacesCommentID := ""
	if input.ReplacesCommentID != nil {
		replacesCommentID = strings.TrimSpace(*input.ReplacesCommentID)
	}
	id := uuid.NewString()
	if err := s.store.CreateComment(ctx, workspaceID, distributionID, id, body, position, mediaIDs, linkIDs, replacesCommentID, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Comment{}, invalid("not_found", "", "distribution not found")
		}
		return models.Comment{}, invalid("invalid_comment", "", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "comment.created", "comment", id, map[string]any{"distribution_id": distributionID})
	if dist, err := s.store.GetDistribution(ctx, workspaceID, distributionID); err == nil && (dist.Stage == "cart" || dist.Stage == "posted") {
		_ = s.store.EnsureCommentTaskForComment(ctx, workspaceID, id, body, time.Now())
	}
	return s.store.GetComment(ctx, workspaceID, id)
}

func (s *Service) UpdateComment(ctx context.Context, workspaceID, actor, commentID string, input CommentInput) (models.Comment, error) {
	current, err := s.store.GetComment(ctx, workspaceID, commentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Comment{}, invalid("not_found", "", "comment not found")
		}
		return models.Comment{}, err
	}
	hasContentUpdate := input.Body != nil || input.MediaIDs != nil || input.LinkIDs != nil || input.Status != nil || input.ReplacesCommentID != nil
	if current.Archived && hasContentUpdate && (input.Archived == nil || *input.Archived) {
		return models.Comment{}, invalid("comment_archived", "", "archived comment cannot be edited")
	}
	body := current.Body
	if input.Body != nil {
		body = strings.TrimSpace(*input.Body)
	}
	mediaCount := len(current.Media)
	if input.MediaIDs != nil {
		mediaCount = len(*input.MediaIDs)
	}
	linkCount := len(current.Links)
	if input.LinkIDs != nil {
		linkCount = len(*input.LinkIDs)
	}
	if body == "" && mediaCount == 0 && linkCount == 0 {
		return models.Comment{}, invalid("comment_content_required", "body", "comment requires text, media, or a link")
	}
	overridden := input.Body != nil || input.MediaIDs != nil || input.LinkIDs != nil
	if input.Status != nil {
		if err := validateCommentStatus(*input.Status); err != nil {
			return models.Comment{}, err
		}
	}
	if err := s.store.UpdateComment(ctx, workspaceID, commentID, input.Body, input.MediaIDs, input.LinkIDs, input.Status, input.Archived, overridden, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Comment{}, invalid("not_found", "", "comment not found")
		}
		return models.Comment{}, invalid("invalid_comment", "", err.Error())
	}
	action := "comment.updated"
	if input.Archived != nil && !hasContentUpdate {
		if *input.Archived {
			action = "comment.archived"
		} else {
			action = "comment.restored"
		}
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, action, "comment", commentID, nil)
	if input.Body != nil || input.MediaIDs != nil || input.LinkIDs != nil {
		if dist, err := s.store.GetDistribution(ctx, workspaceID, current.DistributionID); err == nil && (dist.Stage == "cart" || dist.Stage == "posted") {
			_ = s.store.EnsureCommentTaskForComment(ctx, workspaceID, commentID, body, time.Now())
		}
	}
	if input.Status != nil && *input.Status == "done" && current.ReplacesCommentID != "" {
		_ = s.store.ResolveModerationCasesForComment(ctx, workspaceID, actor, current.ReplacesCommentID, time.Now())
	}
	return s.store.GetComment(ctx, workspaceID, commentID)
}

func (s *Service) DeleteComment(ctx context.Context, workspaceID, actor, commentID string) (deletion.Outcome, error) {
	if current, err := s.store.GetComment(ctx, workspaceID, commentID); err == nil {
		if dist, err := s.store.GetDistribution(ctx, workspaceID, current.DistributionID); err == nil && (dist.Stage == "cart" || dist.Stage == "posted") {
			_ = s.store.EnsureCommentTaskForComment(ctx, workspaceID, commentID, "Removed: "+current.Body, time.Now())
		}
	}
	outcome, err := s.store.DeleteComment(ctx, workspaceID, commentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", invalid("not_found", "", "comment not found")
		}
		return "", err
	}
	action := "comment.deleted"
	if outcome == deletion.Archived {
		action = "comment.archived"
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, action, "comment", commentID, map[string]any{"via": "delete"})
	return outcome, nil
}

func (s *Service) ReorderComments(ctx context.Context, workspaceID, actor, distributionID string, orderedIDs []string) ([]models.Comment, error) {
	if err := s.store.ReorderComments(ctx, workspaceID, distributionID, orderedIDs, time.Now()); err != nil {
		return nil, invalid("invalid_comment_order", "comment_ids", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "comments.reordered", "distribution", distributionID, nil)
	return s.store.ListComments(ctx, workspaceID, distributionID)
}

func (s *Service) UpdateLinkUsage(ctx context.Context, workspaceID, actor, usageID, status string) error {
	switch status {
	case "planned", "posted", "missing", "failed_verification":
	default:
		return invalid("invalid_link_usage_status", "status", "invalid link usage status")
	}
	if err := s.store.UpdateLinkUsage(ctx, workspaceID, usageID, status, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return invalid("not_found", "", "link usage not found")
		}
		return err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "link_usage.updated", "link_usage", usageID, map[string]any{"status": status})
	return nil
}

type PublishInput struct {
	PublishedAt string `json:"published_at"`
	URL         string `json:"url"`
	Note        string `json:"note"`
}

func normalizePublishedAt(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Now().UTC().Format(time.RFC3339), nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "", invalid("invalid_published_at", "published_at", "published_at must use RFC3339")
	}
	return parsed.UTC().Format(time.RFC3339), nil
}

func validatePublicationURL(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return invalid("invalid_publication_url", "url", "publication URL must be an absolute http or https URL")
	}
	return nil
}

func (s *Service) PublishDistribution(ctx context.Context, workspaceID, actor, distributionID string, input PublishInput) (models.PublicationRecord, error) {
	publishedAt, err := normalizePublishedAt(input.PublishedAt)
	if err != nil {
		return models.PublicationRecord{}, err
	}
	if err := validatePublicationURL(input.URL); err != nil {
		return models.PublicationRecord{}, err
	}
	if _, err := s.store.PublicationRecord(ctx, workspaceID, distributionID); err == nil {
		return models.PublicationRecord{}, invalid("already_published", "", "distribution already has a publication record")
	} else if !errors.Is(err, sqlite.ErrNotFound) {
		return models.PublicationRecord{}, err
	}
	dist, err := s.store.GetDistribution(ctx, workspaceID, distributionID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.PublicationRecord{}, invalid("not_found", "", "distribution not found")
		}
		return models.PublicationRecord{}, err
	}
	if dist.Status == "cancelled" {
		return models.PublicationRecord{}, invalid("distribution_cancelled", "", "cancelled distribution cannot be published")
	}
	content, err := s.store.GetContent(ctx, workspaceID, dist.ContentID)
	if err != nil {
		return models.PublicationRecord{}, err
	}
	caption := ""
	media := []models.MediaItem{}
	for _, variant := range content.Variants {
		if variant.ID == dist.VariantID {
			caption = variant.Caption
			media = variant.Media
			break
		}
	}
	if dist.CaptionOverride != nil {
		caption = *dist.CaptionOverride
	}
	if dist.MediaOverridden {
		media = dist.Media
	}
	mediaJSON, err := json.Marshal(media)
	if err != nil {
		return models.PublicationRecord{}, err
	}
	record := models.PublicationRecord{
		ID: uuid.NewString(), DistributionID: distributionID, PublishedAt: publishedAt,
		URL: strings.TrimSpace(input.URL), Note: strings.TrimSpace(input.Note),
		SnapshotCaption: caption, SnapshotMedia: media,
	}
	if err := s.store.CreatePublicationRecord(ctx, workspaceID, record, string(mediaJSON), record.ID, time.Now()); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return models.PublicationRecord{}, invalid("already_published", "", "distribution already has a publication record")
		}
		return models.PublicationRecord{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "distribution.published_manually", "distribution", distributionID, map[string]any{"url": record.URL})
	if dist.ReplacesDistributionID != "" {
		_ = s.store.ResolveModerationCasesForDistribution(ctx, workspaceID, actor, dist.ReplacesDistributionID, time.Now())
	}
	return s.store.PublicationRecord(ctx, workspaceID, distributionID)
}

type BulkPublishInput struct {
	DistributionIDs []string `json:"distribution_ids"`
	PublishedAt     string   `json:"published_at"`
	URL             string   `json:"url"`
	Note            string   `json:"note"`
}

func (s *Service) BulkPublish(ctx context.Context, workspaceID, actor, contentID string, input BulkPublishInput) ([]models.PublicationRecord, error) {
	publishedAt, err := normalizePublishedAt(input.PublishedAt)
	if err != nil {
		return nil, err
	}
	if err := validatePublicationURL(input.URL); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(input.DistributionIDs))
	seen := map[string]bool{}
	for _, id := range input.DistributionIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, invalid("invalid_distribution", "distribution_ids", "select at least one target")
	}
	content, err := s.store.GetContent(ctx, workspaceID, contentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return nil, invalid("not_found", "", "content not found")
		}
		return nil, err
	}
	byID := map[string]models.Distribution{}
	for _, dist := range content.Distributions {
		byID[dist.ID] = dist
	}
	variants := map[string]models.ContentVariant{}
	for _, variant := range content.Variants {
		variants[variant.ID] = variant
	}
	records := make([]models.PublicationRecord, 0, len(ids))
	snapshots := make([]string, 0, len(ids))
	replaced := make([]string, 0, len(ids))
	for _, id := range ids {
		dist, ok := byID[id]
		if !ok {
			return nil, invalid("invalid_distribution", "distribution_ids", "target does not belong to this content")
		}
		if dist.Stage != "cart" {
			return nil, invalid("invalid_stage", "distribution_ids", "only targets in Ready to Post can be marked done")
		}
		if dist.Status == "cancelled" {
			return nil, invalid("distribution_cancelled", "", "cancelled distribution cannot be published")
		}
		if _, err := s.store.PublicationRecord(ctx, workspaceID, id); err == nil {
			return nil, invalid("already_published", "", "distribution already has a publication record")
		} else if !errors.Is(err, sqlite.ErrNotFound) {
			return nil, err
		}
		caption := ""
		media := []models.MediaItem{}
		if variant, ok := variants[dist.VariantID]; ok {
			caption = variant.Caption
			media = variant.Media
		}
		if dist.CaptionOverride != nil {
			caption = *dist.CaptionOverride
		}
		if dist.MediaOverridden {
			media = dist.Media
		}
		mediaJSON, err := json.Marshal(media)
		if err != nil {
			return nil, err
		}
		records = append(records, models.PublicationRecord{
			ID: uuid.NewString(), DistributionID: id, PublishedAt: publishedAt,
			URL: strings.TrimSpace(input.URL), Note: strings.TrimSpace(input.Note),
			SnapshotCaption: caption, SnapshotMedia: media,
		})
		snapshots = append(snapshots, string(mediaJSON))
		if dist.ReplacesDistributionID != "" {
			replaced = append(replaced, dist.ReplacesDistributionID)
		}
	}
	if err := s.store.BulkCreatePublicationRecords(ctx, workspaceID, records, snapshots, time.Now()); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, invalid("already_published", "", "distribution already has a publication record")
		}
		return nil, err
	}
	out := make([]models.PublicationRecord, 0, len(records))
	for _, rec := range records {
		_ = s.store.LogActivity(ctx, workspaceID, actor, "distribution.published_bulk", "distribution", rec.DistributionID, map[string]any{"url": rec.URL})
		stored, err := s.store.PublicationRecord(ctx, workspaceID, rec.DistributionID)
		if err != nil {
			return nil, err
		}
		out = append(out, stored)
	}
	for _, distID := range replaced {
		_ = s.store.ResolveModerationCasesForDistribution(ctx, workspaceID, actor, distID, time.Now())
	}
	return out, nil
}

func (s *Service) UpdatePublicationRecord(ctx context.Context, workspaceID, actor, recordID, publishedAt, urlValue, note string) (models.PublicationRecord, error) {
	normalized, err := normalizePublishedAt(publishedAt)
	if err != nil {
		return models.PublicationRecord{}, err
	}
	if err := validatePublicationURL(urlValue); err != nil {
		return models.PublicationRecord{}, err
	}
	if err := s.store.UpdatePublicationRecord(ctx, workspaceID, recordID, normalized, strings.TrimSpace(urlValue), strings.TrimSpace(note), time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.PublicationRecord{}, invalid("not_found", "", "publication record not found")
		}
		return models.PublicationRecord{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "publication_record.updated", "publication_record", recordID, nil)
	return s.store.PublicationRecordByID(ctx, workspaceID, recordID)
}

func (s *Service) PublicationRecord(ctx context.Context, workspaceID, distributionID string) (models.PublicationRecord, error) {
	rec, err := s.store.PublicationRecord(ctx, workspaceID, distributionID)
	if errors.Is(err, sqlite.ErrNotFound) {
		return rec, invalid("not_found", "", "publication record not found")
	}
	return rec, err
}

func (s *Service) PublicationHistory(ctx context.Context, workspaceID string) ([]models.PublicationHistoryItem, error) {
	return s.store.ListPublicationHistory(ctx, workspaceID)
}

func (s *Service) PublicationHistoryPage(ctx context.Context, workspaceID string, page, pageSize int) ([]models.PublicationHistoryItem, models.Pagination, error) {
	items, total, err := s.store.ListPublicationHistoryPage(ctx, workspaceID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return items, models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

func (s *Service) ActivityHistory(ctx context.Context, workspaceID string, limit int) ([]models.ActivityLogItem, error) {
	return s.store.ListActivity(ctx, workspaceID, limit)
}

func (s *Service) ActivityHistoryPage(ctx context.Context, workspaceID string, page, pageSize int) ([]models.ActivityLogItem, models.Pagination, error) {
	items, total, err := s.store.ListActivityPage(ctx, workspaceID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return items, models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

func (s *Service) PendingComments(ctx context.Context, workspaceID string) ([]models.Comment, error) {
	return s.store.PendingComments(ctx, workspaceID)
}

func (s *Service) LinksToCheck(ctx context.Context, workspaceID string) ([]models.LinkUsage, error) {
	return s.store.LinksToCheck(ctx, workspaceID)
}
