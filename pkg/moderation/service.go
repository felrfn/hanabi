package moderation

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
	"github.com/felrfn/hanabi/pkg/publicref"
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

func (s *Service) ListCategories(ctx context.Context, workspaceID string) ([]models.ModerationReasonCategory, error) {
	return s.store.ListModerationCategories(ctx, workspaceID)
}

func validateCategoryName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return "", invalid("invalid_reason_name", "name", "reason category name must be 1 to 80 characters")
	}
	return name, nil
}

func (s *Service) CreateCategory(ctx context.Context, workspaceID, actor, name string) (models.ModerationReasonCategory, error) {
	name, err := validateCategoryName(name)
	if err != nil {
		return models.ModerationReasonCategory{}, err
	}
	id := uuid.NewString()
	if err := s.store.CreateModerationCategory(ctx, workspaceID, id, name, time.Now()); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return models.ModerationReasonCategory{}, invalid("reason_exists", "name", "reason category already exists")
		}
		return models.ModerationReasonCategory{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "moderation_reason.created", "moderation_reason_category", id, map[string]any{"name": name})
	return models.ModerationReasonCategory{ID: id, Name: name}, nil
}

func (s *Service) UpdateCategory(ctx context.Context, workspaceID, actor, id, name string, archived bool) error {
	name, err := validateCategoryName(name)
	if err != nil {
		return err
	}
	if err := s.store.UpdateModerationCategory(ctx, workspaceID, id, name, archived, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return invalid("not_found", "", "reason category not found")
		}
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return invalid("reason_exists", "name", "reason category already exists")
		}
		return err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "moderation_reason.updated", "moderation_reason_category", id, map[string]any{"name": name, "archived": archived})
	return nil
}

func (s *Service) DeleteCategory(ctx context.Context, workspaceID, actor, id string) (deletion.Outcome, error) {
	outcome, err := s.store.DeleteModerationCategory(ctx, workspaceID, id)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", invalid("not_found", "", "reason category not found")
		}
		return "", err
	}
	action := "moderation_reason_category.deleted"
	if outcome == deletion.Archived {
		action = "moderation_reason_category.archived"
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, action, "moderation_reason_category", id, map[string]any{"via": "delete"})
	return outcome, nil
}

type TargetInput struct {
	TargetType string `json:"target_type"`
	EntityID   string `json:"entity_id"`
}

type CreateCaseInput struct {
	CaseType         string        `json:"case_type"`
	DistributionID   string        `json:"distribution_id"`
	ReasonCategoryID string        `json:"reason_category_id"`
	Notes            string        `json:"notes"`
	DetectedAt       string        `json:"detected_at"`
	EvidenceURL      string        `json:"evidence_url"`
	EvidenceNote     string        `json:"evidence_note"`
	Targets          []TargetInput `json:"targets"`
}

func validateEvidenceURL(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return invalid("invalid_evidence_url", "evidence_url", "evidence URL must be an absolute http or https URL")
	}
	return nil
}

func normalizeDetectedAt(value string, now time.Time) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return now.UTC().Format(time.RFC3339), nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "", invalid("invalid_detected_at", "detected_at", "detected_at must use RFC3339")
	}
	return parsed.UTC().Format(time.RFC3339), nil
}

func (s *Service) CreateCase(ctx context.Context, workspaceID, actor string, input CreateCaseInput) (models.ModerationCase, error) {
	input.CaseType = strings.TrimSpace(input.CaseType)
	if input.CaseType != "post_takedown" && input.CaseType != "comment_deleted" {
		return models.ModerationCase{}, invalid("invalid_case_type", "case_type", "case type must be post_takedown or comment_deleted")
	}
	input.Notes = strings.TrimSpace(input.Notes)
	input.EvidenceNote = strings.TrimSpace(input.EvidenceNote)
	if err := validateEvidenceURL(input.EvidenceURL); err != nil {
		return models.ModerationCase{}, err
	}
	if len(input.Targets) == 0 {
		return models.ModerationCase{}, invalid("moderation_target_required", "targets", "select at least one moderation target")
	}
	reasonID := strings.TrimSpace(input.ReasonCategoryID)
	if reasonID == "" {
		return models.ModerationCase{}, invalid("moderation_reason_required", "reason_category_id", "reason category is required")
	}
	category, err := s.store.GetModerationCategory(ctx, workspaceID, reasonID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.ModerationCase{}, invalid("invalid_moderation_reason", "reason_category_id", "reason category not found")
		}
		return models.ModerationCase{}, err
	}
	if category.Archived {
		return models.ModerationCase{}, invalid("invalid_moderation_reason", "reason_category_id", "reason category is archived")
	}
	dist, err := s.store.GetDistribution(ctx, workspaceID, strings.TrimSpace(input.DistributionID))
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.ModerationCase{}, invalid("not_found", "distribution_id", "distribution not found")
		}
		return models.ModerationCase{}, err
	}
	if dist.Status != "published" {
		return models.ModerationCase{}, invalid("distribution_not_published", "distribution_id", "moderation cases require a published distribution")
	}
	record, err := s.store.PublicationRecord(ctx, workspaceID, dist.ID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.ModerationCase{}, invalid("publication_record_missing", "distribution_id", "publication record is missing")
		}
		return models.ModerationCase{}, err
	}
	now := time.Now()
	detectedAt, err := normalizeDetectedAt(input.DetectedAt, now)
	if err != nil {
		return models.ModerationCase{}, err
	}
	snapshotMedia := make(map[string]models.MediaItem, len(record.SnapshotMedia))
	for _, item := range record.SnapshotMedia {
		snapshotMedia[item.ID] = item
	}
	targets := make([]sqlite.ModerationTargetRecord, 0, len(input.Targets))
	seen := map[string]bool{}
	hasCommentOrLink := false
	for _, targetInput := range input.Targets {
		targetType := strings.TrimSpace(targetInput.TargetType)
		entityID := strings.TrimSpace(targetInput.EntityID)
		if targetType == "caption" && entityID == "" {
			entityID = dist.ID
		}
		key := targetType + ":" + entityID
		if seen[key] {
			continue
		}
		seen[key] = true
		var snapshot any
		switch targetType {
		case "caption":
			if input.CaseType != "post_takedown" {
				return models.ModerationCase{}, invalid("invalid_target_type", "targets", "caption target is only valid for post takedown")
			}
			entityID = dist.ID
			snapshot = map[string]any{"distribution_id": dist.ID, "text": record.SnapshotCaption}
		case "media":
			if input.CaseType != "post_takedown" {
				return models.ModerationCase{}, invalid("invalid_target_type", "targets", "media target is only valid for post takedown")
			}
			item, ok := snapshotMedia[entityID]
			if !ok {
				return models.ModerationCase{}, invalid("invalid_moderation_target", "targets", "media target not found in publication snapshot")
			}
			snapshot = map[string]any{"distribution_id": dist.ID, "media_item": item}
		case "comment":
			comment, err := s.store.GetComment(ctx, workspaceID, entityID)
			if err != nil {
				if errors.Is(err, sqlite.ErrNotFound) {
					return models.ModerationCase{}, invalid("invalid_moderation_target", "targets", "comment target not found")
				}
				return models.ModerationCase{}, err
			}
			if comment.DistributionID != dist.ID {
				return models.ModerationCase{}, invalid("invalid_moderation_target", "targets", "comment target does not belong to this distribution")
			}
			snapshot = map[string]any{"distribution_id": dist.ID, "comment": comment}
			hasCommentOrLink = true
		case "link_usage":
			usage, err := s.store.GetLinkUsage(ctx, workspaceID, entityID)
			if err != nil {
				if errors.Is(err, sqlite.ErrNotFound) {
					return models.ModerationCase{}, invalid("invalid_moderation_target", "targets", "link usage target not found")
				}
				return models.ModerationCase{}, err
			}
			if usage.DistributionID != dist.ID {
				return models.ModerationCase{}, invalid("invalid_moderation_target", "targets", "link usage target does not belong to this distribution")
			}
			snapshot = map[string]any{"distribution_id": dist.ID, "comment_id": usage.CommentID, "link_usage": usage}
			hasCommentOrLink = true
		case "unknown":
			if entityID == "" {
				entityID = dist.ID
			}
			snapshot = map[string]any{"distribution_id": dist.ID, "value": entityID}
		default:
			return models.ModerationCase{}, invalid("invalid_target_type", "targets", "unsupported moderation target type")
		}
		encoded, err := json.Marshal(snapshot)
		if err != nil {
			return models.ModerationCase{}, err
		}
		targets = append(targets, sqlite.ModerationTargetRecord{
			ID: uuid.NewString(), TargetType: targetType, EntityID: entityID, SnapshotJSON: string(encoded),
		})
	}
	if len(targets) == 0 {
		return models.ModerationCase{}, invalid("moderation_target_required", "targets", "select at least one moderation target")
	}
	if input.CaseType == "comment_deleted" && !hasCommentOrLink {
		return models.ModerationCase{}, invalid("moderation_target_required", "targets", "comment deletion requires a comment or link usage target")
	}
	caseID := uuid.NewString()
	if err := s.store.CreateModerationCase(ctx, sqlite.ModerationCaseRecord{
		ID: caseID, WorkspaceID: workspaceID, CaseType: input.CaseType, Status: "open",
		ReasonCategoryID: reasonID, Notes: input.Notes, DetectedAt: detectedAt,
		EvidenceURL: strings.TrimSpace(input.EvidenceURL), EvidenceNote: input.EvidenceNote,
		DistributionID: dist.ID, SocialAccountID: dist.SocialAccountID, Targets: targets, CreatedAt: now,
	}); err != nil {
		return models.ModerationCase{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "moderation_case.created", "moderation_case", caseID, map[string]any{
		"case_type": input.CaseType, "distribution_id": dist.ID,
	})
	return s.store.GetModerationCase(ctx, workspaceID, caseID)
}

type CaseFilter struct {
	Status           string
	CaseType         string
	TargetType       string
	ReasonCategoryID string
	Platform         string
	AccountID        string
	From             string
	To               string
	Query            string
}

func normalizeFilterBound(value string, endOfDay bool) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if len(value) == 10 {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return "", invalid("invalid_date", "range", "date must use YYYY-MM-DD")
		}
		if endOfDay {
			parsed = parsed.Add(24*time.Hour - time.Second)
		}
		return parsed.UTC().Format(time.RFC3339), nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "", invalid("invalid_date", "range", "date must use YYYY-MM-DD or RFC3339")
	}
	return parsed.UTC().Format(time.RFC3339), nil
}

func (s *Service) ListCases(ctx context.Context, workspaceID string, filter CaseFilter) ([]models.ModerationCase, error) {
	storeFilter, err := moderationStoreFilter(filter)
	if err != nil {
		return nil, err
	}
	return s.store.ListModerationCases(ctx, workspaceID, storeFilter)
}

func (s *Service) ListCasesPage(ctx context.Context, workspaceID string, filter CaseFilter, page, pageSize int) ([]models.ModerationCase, models.Pagination, error) {
	storeFilter, err := moderationStoreFilter(filter)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	total, err := s.store.CountModerationCases(ctx, workspaceID, storeFilter)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	storeFilter.Limit = pageSize
	storeFilter.Offset = (page - 1) * pageSize
	items, err := s.store.ListModerationCases(ctx, workspaceID, storeFilter)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return items, models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

func moderationStoreFilter(filter CaseFilter) (sqlite.ModerationFilter, error) {
	from, err := normalizeFilterBound(filter.From, false)
	if err != nil {
		return sqlite.ModerationFilter{}, err
	}
	to, err := normalizeFilterBound(filter.To, true)
	if err != nil {
		return sqlite.ModerationFilter{}, err
	}
	return sqlite.ModerationFilter{
		Status: filter.Status, CaseType: filter.CaseType, TargetType: filter.TargetType,
		ReasonCategoryID: filter.ReasonCategoryID, Platform: filter.Platform, AccountID: filter.AccountID,
		From: from, To: to, Query: strings.TrimSpace(filter.Query),
	}, nil
}

func (s *Service) LinkDistribution(ctx context.Context, workspaceID, actor, caseID, distributionID string) (models.ModerationCase, error) {
	item, err := s.GetCase(ctx, workspaceID, caseID)
	if err != nil {
		return models.ModerationCase{}, err
	}
	if item.Status != "open" {
		return models.ModerationCase{}, invalid("case_not_open", "", "moderation case must be open")
	}
	if item.CaseType != "account_restricted" && item.CaseType != "account_banned" {
		return models.ModerationCase{}, invalid("invalid_link_distribution", "distribution_id", "only account cases can link distributions manually")
	}
	distID := strings.TrimSpace(distributionID)
	if distID == "" {
		return models.ModerationCase{}, invalid("source_distribution_required", "distribution_id", "distribution is required")
	}
	dist, err := s.store.GetDistribution(ctx, workspaceID, distID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.ModerationCase{}, invalid("not_found", "distribution_id", "distribution not found")
		}
		return models.ModerationCase{}, err
	}
	if dist.Status != "published" {
		return models.ModerationCase{}, invalid("distribution_not_published", "distribution_id", "moderation cases require a published distribution")
	}
	if dist.SocialAccountID != item.SocialAccountID {
		return models.ModerationCase{}, invalid("invalid_link_distribution", "distribution_id", "distribution belongs to another account")
	}
	if err := s.store.LinkModerationCaseDistribution(ctx, workspaceID, caseID, distID, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.ModerationCase{}, invalid("not_found", "", "case or distribution not found")
		}
		return models.ModerationCase{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "moderation_case.distribution_linked", "moderation_case", caseID, map[string]any{
		"distribution_id": distID,
	})
	return s.GetCase(ctx, workspaceID, caseID)
}

func (s *Service) GetCase(ctx context.Context, workspaceID, caseID string) (models.ModerationCase, error) {
	item, err := s.store.GetModerationCase(ctx, workspaceID, caseID)
	if errors.Is(err, sqlite.ErrNotFound) {
		return models.ModerationCase{}, invalid("not_found", "", "moderation case not found")
	}
	return item, err
}

func (s *Service) UpdateCaseStatus(ctx context.Context, workspaceID, actor, caseID, status string) (models.ModerationCase, error) {
	status = strings.TrimSpace(status)
	if status != "open" && status != "resolved" && status != "dismissed" {
		return models.ModerationCase{}, invalid("invalid_case_status", "status", "status must be open, resolved, or dismissed")
	}
	if _, err := s.GetCase(ctx, workspaceID, caseID); err != nil {
		return models.ModerationCase{}, err
	}
	if err := s.store.UpdateModerationCaseStatus(ctx, workspaceID, caseID, status, time.Now()); err != nil {
		return models.ModerationCase{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "moderation_case.status_updated", "moderation_case", caseID, map[string]any{"status": status})
	return s.GetCase(ctx, workspaceID, caseID)
}

func (s *Service) DistributionModeration(ctx context.Context, workspaceID, distributionID string) (models.DistributionModeration, error) {
	dist, err := s.store.GetDistribution(ctx, workspaceID, distributionID)
	if err != nil {
		return models.DistributionModeration{}, err
	}
	summary := models.DistributionModeration{
		OpenCases:            make([]models.ModerationCase, 0),
		AffectedCommentIDs:   make([]string, 0),
		AffectedLinkUsageIDs: make([]string, 0),
		Replacements:         make([]models.ModerationReplacement, 0),
	}
	byDist, err := s.store.ListModerationCases(ctx, workspaceID, sqlite.ModerationFilter{Status: "open", DistributionID: distributionID})
	if err != nil {
		return summary, err
	}
	accountCases, err := s.store.ListModerationCases(ctx, workspaceID, sqlite.ModerationFilter{Status: "open", CaseType: "account_banned", AccountID: dist.SocialAccountID})
	if err != nil {
		return summary, err
	}
	seenCase := map[string]bool{}
	for _, item := range append(byDist, accountCases...) {
		if seenCase[item.ID] {
			continue
		}
		seenCase[item.ID] = true
		summary.OpenCases = append(summary.OpenCases, item)
		for _, target := range item.Targets {
			switch target.TargetType {
			case "comment":
				summary.AffectedCommentIDs = appendUnique(summary.AffectedCommentIDs, target.EntityID)
			case "link_usage":
				summary.AffectedLinkUsageIDs = appendUnique(summary.AffectedLinkUsageIDs, target.EntityID)
			}
		}
	}
	replacements, err := s.store.ModerationReplacementsForDistribution(ctx, workspaceID, distributionID)
	if err != nil {
		return summary, err
	}
	summary.Replacements = replacements
	return summary, nil
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

type ReplacementCommentPreview struct {
	SourceCommentID string             `json:"source_comment_id"`
	Body            string             `json:"body"`
	Media           []models.MediaItem `json:"media"`
	LinkIDs         []string           `json:"link_ids"`
	Position        int                `json:"position"`
}

type ReplacementPreview struct {
	CaseID               string                      `json:"case_id"`
	SourceDistributionID string                      `json:"source_distribution_id"`
	ContentID            string                      `json:"content_id"`
	ContentTitle         string                      `json:"content_title"`
	SourceCaption        string                      `json:"source_caption"`
	SourceMedia          []models.MediaItem          `json:"source_media"`
	CleanCaption         string                      `json:"clean_caption"`
	CleanMedia           []models.MediaItem          `json:"clean_media"`
	Comments             []ReplacementCommentPreview `json:"comments"`
}

func (s *Service) replacementSource(ctx context.Context, workspaceID, caseID, sourceDistributionID string) (models.ModerationCase, models.Distribution, error) {
	item, err := s.GetCase(ctx, workspaceID, caseID)
	if err != nil {
		return models.ModerationCase{}, models.Distribution{}, err
	}
	sourceDistributionID = strings.TrimSpace(sourceDistributionID)
	if sourceDistributionID == "" {
		sourceDistributionID = item.DistributionID
	}
	if sourceDistributionID == "" {
		return models.ModerationCase{}, models.Distribution{}, invalid("source_distribution_required", "source_distribution_id", "source distribution is required")
	}
	dist, err := s.store.GetDistribution(ctx, workspaceID, sourceDistributionID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.ModerationCase{}, models.Distribution{}, invalid("not_found", "source_distribution_id", "distribution not found")
		}
		return models.ModerationCase{}, models.Distribution{}, err
	}
	if item.DistributionID != "" && item.DistributionID != dist.ID {
		return models.ModerationCase{}, models.Distribution{}, invalid("moderation_case_distribution_mismatch", "source_distribution_id", "distribution does not belong to this moderation case")
	}
	if item.DistributionID == "" && item.SocialAccountID != "" && item.SocialAccountID != dist.SocialAccountID {
		return models.ModerationCase{}, models.Distribution{}, invalid("moderation_case_distribution_mismatch", "source_distribution_id", "distribution does not belong to this moderation case")
	}
	return item, dist, nil
}

func (s *Service) ReplacementPreview(ctx context.Context, workspaceID, caseID, sourceDistributionID string) (ReplacementPreview, error) {
	item, dist, err := s.replacementSource(ctx, workspaceID, caseID, sourceDistributionID)
	if err != nil {
		return ReplacementPreview{}, err
	}
	record, err := s.store.PublicationRecord(ctx, workspaceID, dist.ID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return ReplacementPreview{}, invalid("publication_record_missing", "source_distribution_id", "publication record is missing")
		}
		return ReplacementPreview{}, err
	}
	comments, err := s.store.ListComments(ctx, workspaceID, dist.ID)
	if err != nil {
		return ReplacementPreview{}, err
	}
	targetedTypes := map[string]bool{}
	targetedMedia := map[string]bool{}
	targetedComments := map[string]bool{}
	targetedLinks := map[string]bool{}
	for _, target := range item.Targets {
		switch target.TargetType {
		case "caption":
			if target.EntityID == "" || target.EntityID == dist.ID {
				targetedTypes["caption"] = true
			}
		case "media":
			targetedMedia[target.EntityID] = true
		case "comment":
			targetedComments[target.EntityID] = true
		case "link_usage":
			targetedLinks[target.EntityID] = true
		}
	}
	preview := ReplacementPreview{
		CaseID: item.ID, SourceDistributionID: dist.ID, ContentID: dist.ContentID,
		ContentTitle: dist.ContentTitle, SourceCaption: record.SnapshotCaption,
		SourceMedia: record.SnapshotMedia, CleanCaption: record.SnapshotCaption,
		CleanMedia: make([]models.MediaItem, 0), Comments: make([]ReplacementCommentPreview, 0),
	}
	if targetedTypes["caption"] {
		preview.CleanCaption = ""
	}
	for _, media := range record.SnapshotMedia {
		if !targetedMedia[media.ID] {
			preview.CleanMedia = append(preview.CleanMedia, media)
		}
	}
	for _, comment := range comments {
		if targetedComments[comment.ID] {
			continue
		}
		linkIDs := make([]string, 0)
		for _, usage := range comment.Links {
			if !targetedLinks[usage.ID] {
				linkIDs = append(linkIDs, usage.LinkID)
			}
		}
		preview.Comments = append(preview.Comments, ReplacementCommentPreview{
			SourceCommentID: comment.ID, Body: comment.Body, Media: comment.Media,
			LinkIDs: linkIDs, Position: comment.Position,
		})
	}
	return preview, nil
}

type ReplacementInput struct {
	SourceDistributionID string   `json:"source_distribution_id"`
	SocialAccountID      string   `json:"social_account_id"`
	VariantID            string   `json:"variant_id"`
	CreateVariant        bool     `json:"create_variant"`
	Caption              string   `json:"caption"`
	MediaIDs             []string `json:"media_ids"`
	PlannedDate          string   `json:"planned_date"`
	Queue                bool     `json:"queue"`
}

func (s *Service) newPublicCode(ctx context.Context) (string, error) {
	for i := 0; i < 10; i++ {
		code, err := publicref.Generate()
		if err != nil {
			return "", err
		}
		exists, err := s.store.CodeExists(ctx, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", errors.New("could not generate a unique public reference code")
}

func (s *Service) CreateReplacementDistribution(ctx context.Context, workspaceID, actor, caseID string, input ReplacementInput) (models.Distribution, error) {
	item, dist, err := s.replacementSource(ctx, workspaceID, caseID, input.SourceDistributionID)
	if err != nil {
		return models.Distribution{}, err
	}
	if item.Status != "open" {
		return models.Distribution{}, invalid("case_not_open", "", "moderated case must be open to create a replacement")
	}
	preview, err := s.ReplacementPreview(ctx, workspaceID, caseID, dist.ID)
	if err != nil {
		return models.Distribution{}, err
	}
	accountID := strings.TrimSpace(input.SocialAccountID)
	if accountID == "" {
		return models.Distribution{}, invalid("replacement_account_required", "social_account_id", "target account is required")
	}
	account, err := s.store.GetSocialAccountRecord(ctx, workspaceID, accountID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Distribution{}, invalid("invalid_replacement_account", "social_account_id", "target account not found")
		}
		return models.Distribution{}, err
	}
	if account.Archived || account.PlatformStatus != "active" {
		return models.Distribution{}, invalid("invalid_replacement_account", "social_account_id", "replacement target must be an active account")
	}
	for _, mediaID := range input.MediaIDs {
		if _, err := s.store.GetMediaRecord(ctx, workspaceID, mediaID); err != nil {
			if errors.Is(err, sqlite.ErrNotFound) {
				return models.Distribution{}, invalid("invalid_media", "media_ids", "media not found")
			}
			return models.Distribution{}, err
		}
	}
	content, err := s.store.GetContent(ctx, workspaceID, dist.ContentID)
	if err != nil {
		return models.Distribution{}, err
	}
	variantID := strings.TrimSpace(input.VariantID)
	var newVariant *sqlite.CreateVariantRecord
	now := time.Now()
	if !input.CreateVariant {
		if variantID != "" {
			found := false
			for _, variant := range content.Variants {
				if variant.ID == variantID && variant.Platform == account.Platform {
					found = true
					break
				}
			}
			if !found {
				return models.Distribution{}, invalid("invalid_variant", "variant_id", "variant does not match target platform")
			}
		} else {
			for _, variant := range content.Variants {
				if variant.Platform == account.Platform {
					variantID = variant.ID
					break
				}
			}
		}
	}
	if input.CreateVariant || variantID == "" {
		variantID = uuid.NewString()
		newVariant = &sqlite.CreateVariantRecord{
			ID: variantID, ContentID: dist.ContentID, Platform: account.Platform,
			Caption: input.Caption, MediaIDs: input.MediaIDs, Now: now,
		}
	}
	plannedDate := strings.TrimSpace(input.PlannedDate)
	var planned *string
	if plannedDate != "" {
		if _, err := time.Parse("2006-01-02", plannedDate); err != nil {
			return models.Distribution{}, invalid("invalid_planned_date", "planned_date", "planned date must use YYYY-MM-DD")
		}
		planned = &plannedDate
	}
	status := "draft"
	if input.Queue {
		status = "queued"
	}
	code, err := s.newPublicCode(ctx)
	if err != nil {
		return models.Distribution{}, err
	}
	comments := make([]sqlite.CommentCopyRecord, 0, len(preview.Comments))
	for _, comment := range preview.Comments {
		mediaIDs := make([]string, 0, len(comment.Media))
		for _, media := range comment.Media {
			mediaIDs = append(mediaIDs, media.Media.ID)
		}
		comments = append(comments, sqlite.CommentCopyRecord{
			ID: uuid.NewString(), Body: comment.Body, MediaIDs: mediaIDs, LinkIDs: comment.LinkIDs,
		})
	}
	distID := uuid.NewString()
	if err := s.store.CreateReplacementDistribution(ctx, sqlite.ReplacementDistributionRecord{
		ID: distID, WorkspaceID: workspaceID, ContentID: dist.ContentID, VariantID: variantID,
		NewVariant: newVariant, SocialAccountID: accountID, Status: status,
		PlannedDate: planned, Caption: input.Caption, MediaIDs: input.MediaIDs,
		PublicCode: code, ReplacesDistributionID: dist.ID, Comments: comments, Now: now,
	}); err != nil {
		return models.Distribution{}, invalid("invalid_replacement", "", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "distribution.replacement_created", "distribution", distID, map[string]any{
		"case_id": caseID, "replaces_distribution_id": dist.ID, "status": status,
	})
	return s.store.GetDistribution(ctx, workspaceID, distID)
}

type CommentReplacementPreview struct {
	CaseID          string             `json:"case_id"`
	DistributionID  string             `json:"distribution_id"`
	SourceCommentID string             `json:"source_comment_id"`
	Body            string             `json:"body"`
	Media           []models.MediaItem `json:"media"`
	LinkIDs         []string           `json:"link_ids"`
	Targeted        bool               `json:"targeted"`
}

func (s *Service) CommentReplacementPreview(ctx context.Context, workspaceID, caseID, commentID string) (CommentReplacementPreview, error) {
	item, err := s.GetCase(ctx, workspaceID, caseID)
	if err != nil {
		return CommentReplacementPreview{}, err
	}
	targetedLinks := map[string]bool{}
	targetedComments := map[string]bool{}
	candidateCommentIDs := make([]string, 0)
	for _, target := range item.Targets {
		switch target.TargetType {
		case "comment":
			targetedComments[target.EntityID] = true
			candidateCommentIDs = appendUnique(candidateCommentIDs, target.EntityID)
		case "link_usage":
			targetedLinks[target.EntityID] = true
			usage, err := s.store.GetLinkUsage(ctx, workspaceID, target.EntityID)
			if err == nil {
				candidateCommentIDs = appendUnique(candidateCommentIDs, usage.CommentID)
			}
		}
	}
	if len(candidateCommentIDs) == 0 {
		return CommentReplacementPreview{}, invalid("no_comment_target", "comment_id", "case has no comment or link usage target")
	}
	sourceCommentID := strings.TrimSpace(commentID)
	if sourceCommentID == "" {
		sourceCommentID = candidateCommentIDs[0]
	} else if !containsString(candidateCommentIDs, sourceCommentID) {
		return CommentReplacementPreview{}, invalid("invalid_comment_target", "comment_id", "comment is not a target of this case")
	}
	comment, err := s.store.GetComment(ctx, workspaceID, sourceCommentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return CommentReplacementPreview{}, invalid("not_found", "", "comment not found")
		}
		return CommentReplacementPreview{}, err
	}
	if item.DistributionID != "" && item.DistributionID != comment.DistributionID {
		return CommentReplacementPreview{}, invalid("invalid_comment_target", "comment_id", "comment does not belong to this distribution")
	}
	preview := CommentReplacementPreview{
		CaseID: item.ID, DistributionID: comment.DistributionID,
		SourceCommentID: comment.ID, Targeted: targetedComments[comment.ID],
		Body: comment.Body, Media: comment.Media, LinkIDs: make([]string, 0),
	}
	if preview.Targeted {
		preview.Body = ""
		preview.Media = make([]models.MediaItem, 0)
	}
	for _, usage := range comment.Links {
		if !targetedLinks[usage.ID] {
			preview.LinkIDs = append(preview.LinkIDs, usage.LinkID)
		}
	}
	return preview, nil
}

func containsString(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}
