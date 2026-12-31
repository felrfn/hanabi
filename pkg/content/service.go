package content

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"

	"github.com/felrfn/hanabi/pkg/accounts"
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

var platformSet = func() map[string]struct{} {
	out := map[string]struct{}{}
	for _, platform := range accounts.Platforms {
		out[platform.ID] = struct{}{}
	}
	return out
}()

type Service struct {
	store *sqlite.Store
}

func NewService(store *sqlite.Store) *Service {
	return &Service{store: store}
}

type CreateContentInput struct {
	Title    string   `json:"title"`
	Caption  string   `json:"caption"`
	Notes    string   `json:"notes"`
	MediaIDs []string `json:"media_ids"`
}

type UpdateContentInput struct {
	Title    string    `json:"title"`
	Caption  *string   `json:"caption"`
	Notes    *string   `json:"notes"`
	MediaIDs *[]string `json:"media_ids"`
	Archived *bool     `json:"archived"`
}

type CreateVariantInput struct {
	Platform string    `json:"platform"`
	Caption  *string   `json:"caption"`
	MediaIDs *[]string `json:"media_ids"`
}

type UpdateVariantInput struct {
	Caption  *string   `json:"caption"`
	MediaIDs *[]string `json:"media_ids"`
}

type ContentCommentInput struct {
	Body     string   `json:"body"`
	MediaIDs []string `json:"media_ids"`
	LinkIDs  []string `json:"link_ids"`
}

type TargetInput struct {
	GroupIDs   []string `json:"group_ids"`
	AccountIDs []string `json:"account_ids"`
	Timezone   string   `json:"timezone"`
}

type TargetResult struct {
	Content models.Content `json:"content"`
	Added   int            `json:"added"`
	Skipped int            `json:"skipped"`
}

type UpdateDistributionInput struct {
	Status               *string   `json:"status"`
	Stage                *string   `json:"stage"`
	PlannedDate          *string   `json:"planned_date"`
	ClearPlannedDate     bool      `json:"clear_planned_date"`
	CaptionOverride      *string   `json:"caption_override"`
	ClearCaptionOverride bool      `json:"clear_caption_override"`
	MediaIDs             *[]string `json:"media_ids"`
	ClearMediaOverride   bool      `json:"clear_media_override"`
}

type PublicLink struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PublicReference struct {
	Code      string       `json:"code"`
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Links     []PublicLink `json:"links"`
	UpdatedAt string       `json:"updated_at"`
}

func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > 160 {
		return "", invalid("invalid_content_title", "title", "content title must be 1 to 160 characters")
	}
	return title, nil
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

func (s *Service) ListContents(ctx context.Context, workspaceID string) ([]models.Content, error) {
	return s.store.ListContents(ctx, workspaceID)
}

func (s *Service) ListArchivedContents(ctx context.Context, workspaceID string) ([]models.Content, error) {
	return s.store.ListArchivedContents(ctx, workspaceID)
}

func (s *Service) ListContentsPage(ctx context.Context, workspaceID, stage string, page, pageSize int) ([]models.Content, models.Pagination, error) {
	items, total, err := s.store.ListContentsPage(ctx, workspaceID, stage, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return items, models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

func (s *Service) GetContent(ctx context.Context, workspaceID, contentID string) (models.Content, error) {
	return s.store.GetContent(ctx, workspaceID, contentID)
}

func (s *Service) SearchPublishedDistributions(ctx context.Context, workspaceID, query string, page, pageSize int) ([]models.Distribution, models.Pagination, error) {
	items, total, err := s.store.SearchPublishedDistributions(ctx, workspaceID, query, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return items, models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

func (s *Service) CreateContent(ctx context.Context, workspaceID, actor string, input CreateContentInput) (models.Content, error) {
	title, err := normalizeTitle(input.Title)
	if err != nil {
		return models.Content{}, err
	}
	code, err := s.newPublicCode(ctx)
	if err != nil {
		return models.Content{}, err
	}
	id := uuid.NewString()
	if err := s.store.CreateContent(ctx, sqlite.ContentRecord{
		ID: id, WorkspaceID: workspaceID, Title: title, Caption: input.Caption, Notes: input.Notes,
		MediaIDs: input.MediaIDs, PublicCode: code, CreatedAt: time.Now(),
	}); err != nil {
		return models.Content{}, invalid("invalid_media", "media_ids", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content.created", "content", id, map[string]any{"title": title})
	return s.store.GetContent(ctx, workspaceID, id)
}

func (s *Service) UpdateContent(ctx context.Context, workspaceID, actor, contentID string, input UpdateContentInput) (models.Content, error) {
	title, err := normalizeTitle(input.Title)
	if err != nil {
		return models.Content{}, err
	}
	current, err := s.store.GetContent(ctx, workspaceID, contentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Content{}, invalid("not_found", "", "content not found")
		}
		return models.Content{}, err
	}
	var captionChange *string
	if input.Caption != nil && *input.Caption != current.Caption {
		captionChange = input.Caption
	}
	var mediaChange *[]string
	if input.MediaIDs != nil && !sameStrings(mediaIDsOf(current.Media), *input.MediaIDs) {
		mediaChange = input.MediaIDs
	}
	if err := s.store.UpdateContentSource(ctx, workspaceID, contentID, title, captionChange, input.Notes, mediaChange, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Content{}, invalid("not_found", "", "content not found")
		}
		return models.Content{}, invalid("invalid_request", "", err.Error())
	}
	if input.Archived != nil {
		if err := s.store.SetContentArchived(ctx, workspaceID, contentID, *input.Archived, time.Now()); err != nil {
			if errors.Is(err, sqlite.ErrNotFound) {
				return models.Content{}, invalid("not_found", "", "content not found")
			}
			return models.Content{}, err
		}
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content.updated", "content", contentID, map[string]any{"title": title})
	return s.store.GetContent(ctx, workspaceID, contentID)
}

func (s *Service) DeleteContent(ctx context.Context, workspaceID, actor, contentID string) (deletion.Outcome, error) {
	outcome, err := s.store.DeleteContent(ctx, workspaceID, contentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", invalid("not_found", "", "content not found")
		}
		return "", err
	}
	action := "content.deleted"
	if outcome == deletion.Archived {
		action = "content.archived"
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, action, "content", contentID, map[string]any{"via": "delete"})
	return outcome, nil
}

func (s *Service) MoveContentsToCart(ctx context.Context, workspaceID, actor string, contentIDs []string) (int, error) {
	moved, err := s.store.MoveContentTargetsToCart(ctx, workspaceID, contentIDs, time.Now())
	if err != nil {
		return 0, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content.moved_to_cart", "content", "", map[string]any{
		"content_ids": contentIDs, "moved": moved,
	})
	return moved, nil
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func validateContentComment(input *ContentCommentInput) error {
	input.Body = strings.TrimSpace(input.Body)
	if input.Body == "" && len(input.MediaIDs) == 0 && len(input.LinkIDs) == 0 {
		return invalid("comment_content_required", "body", "comment requires text, media, or a link")
	}
	return nil
}

func (s *Service) CreateContentComment(ctx context.Context, workspaceID, actor, contentID string, input ContentCommentInput) (models.Content, error) {
	if err := validateContentComment(&input); err != nil {
		return models.Content{}, err
	}
	id := uuid.NewString()
	if err := s.store.CreateContentComment(ctx, sqlite.ContentCommentRecord{
		ID: id, WorkspaceID: workspaceID, ContentID: contentID, Body: input.Body,
		MediaIDs: input.MediaIDs, LinkIDs: input.LinkIDs, Now: time.Now(),
	}); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Content{}, invalid("not_found", "", "content not found")
		}
		return models.Content{}, invalid("invalid_request", "", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content_comment.created", "content_comment", id, map[string]any{"content_id": contentID})
	return s.store.GetContent(ctx, workspaceID, contentID)
}

func (s *Service) UpdateContentComment(ctx context.Context, workspaceID, actor, contentID, commentID string, input ContentCommentInput) (models.Content, error) {
	if err := validateContentComment(&input); err != nil {
		return models.Content{}, err
	}
	if err := s.store.UpdateContentComment(ctx, workspaceID, contentID, commentID, input.Body, input.MediaIDs, input.LinkIDs, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Content{}, invalid("not_found", "", "comment not found")
		}
		return models.Content{}, invalid("invalid_request", "", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content_comment.updated", "content_comment", commentID, map[string]any{"content_id": contentID})
	return s.store.GetContent(ctx, workspaceID, contentID)
}

func (s *Service) DeleteContentComment(ctx context.Context, workspaceID, actor, contentID, commentID string) (models.Content, error) {
	if err := s.store.DeleteContentComment(ctx, workspaceID, contentID, commentID); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Content{}, invalid("not_found", "", "comment not found")
		}
		return models.Content{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content_comment.deleted", "content_comment", commentID, map[string]any{"content_id": contentID})
	return s.store.GetContent(ctx, workspaceID, contentID)
}

func (s *Service) CreateVariant(ctx context.Context, workspaceID, actor, contentID string, input CreateVariantInput) (models.Content, error) {
	input.Platform = strings.TrimSpace(input.Platform)
	if _, ok := platformSet[input.Platform]; !ok {
		return models.Content{}, invalid("invalid_platform", "platform", "unknown platform")
	}
	content, err := s.store.GetContent(ctx, workspaceID, contentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Content{}, invalid("not_found", "", "content not found")
		}
		return models.Content{}, err
	}
	for _, variant := range content.Variants {
		if variant.Platform == input.Platform {
			return models.Content{}, invalid("variant_exists", "platform", "variant already exists for this platform")
		}
	}
	caption := content.Caption
	if input.Caption != nil {
		caption = *input.Caption
	}
	mediaIDs := mediaIDsOf(content.Media)
	if input.MediaIDs != nil {
		mediaIDs = *input.MediaIDs
	}
	id := uuid.NewString()
	if err := s.store.CreateVariant(ctx, workspaceID, sqlite.CreateVariantRecord{
		ID: id, ContentID: contentID, Platform: input.Platform, Caption: caption, MediaIDs: mediaIDs, Now: time.Now(),
	}); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return models.Content{}, invalid("variant_exists", "platform", "variant already exists for this platform")
		}
		return models.Content{}, invalid("invalid_request", "", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content_variant.created", "content_variant", id, map[string]any{"content_id": contentID, "platform": input.Platform})
	return s.store.GetContent(ctx, workspaceID, contentID)
}

func (s *Service) UpdateVariant(ctx context.Context, workspaceID, actor, variantID string, input UpdateVariantInput) (models.Content, error) {
	if err := s.store.UpdateVariant(ctx, workspaceID, variantID, input.Caption, input.MediaIDs, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Content{}, invalid("not_found", "", "variant not found")
		}
		return models.Content{}, invalid("invalid_request", "", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content_variant.updated", "content_variant", variantID, nil)
	var contentID string
	if err := s.store.Read.GetContext(ctx, &contentID, `SELECT content_id FROM content_variants WHERE id = ?`, variantID); err != nil {
		return models.Content{}, err
	}
	return s.store.GetContent(ctx, workspaceID, contentID)
}

func mediaIDsOf(items []models.MediaItem) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Media.ID)
	}
	return out
}

func (s *Service) AddTargets(ctx context.Context, workspaceID, actor, contentID string, input TargetInput) (TargetResult, error) {
	content, err := s.store.GetContent(ctx, workspaceID, contentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return TargetResult{}, invalid("not_found", "", "content not found")
		}
		return TargetResult{}, err
	}
	settings, err := s.store.WorkspaceSettings(ctx, workspaceID)
	if err != nil {
		return TargetResult{}, err
	}
	groups, err := s.store.ListGroups(ctx, workspaceID)
	if err != nil {
		return TargetResult{}, err
	}
	groupMap := make(map[string]models.AccountGroup, len(groups))
	for _, group := range groups {
		groupMap[group.ID] = group
	}
	profiles, err := s.store.ListProfiles(ctx, workspaceID)
	if err != nil {
		return TargetResult{}, err
	}
	accountMap := map[string]models.SocialAccount{}
	profileMap := map[string]models.AccountProfile{}
	for _, profile := range profiles {
		profileMap[profile.ID] = profile
		for _, account := range profile.SocialAccounts {
			accountMap[account.ID] = account
		}
	}
	selected := make([]string, 0)
	seenSelected := map[string]bool{}
	addSelected := func(id string) {
		if !seenSelected[id] {
			seenSelected[id] = true
			selected = append(selected, id)
		}
	}
	groupNamesByAccount := map[string][]string{}
	groupNameSeen := map[string]bool{}
	for _, groupID := range input.GroupIDs {
		group, ok := groupMap[groupID]
		if !ok {
			return TargetResult{}, invalid("group_not_found", "group_ids", "account group not found")
		}
		for _, accountID := range group.AccountIDs {
			addSelected(accountID)
			key := accountID + ":" + group.Name
			if !groupNameSeen[key] {
				groupNameSeen[key] = true
				groupNamesByAccount[accountID] = append(groupNamesByAccount[accountID], group.Name)
			}
		}
	}
	for _, accountID := range input.AccountIDs {
		addSelected(accountID)
	}
	existingTargets := map[string]bool{}
	for _, dist := range content.Distributions {
		if dist.Status != "cancelled" {
			existingTargets[dist.SocialAccountID] = true
		}
	}
	variantByPlatform := map[string]string{}
	for _, variant := range content.Variants {
		variantByPlatform[variant.Platform] = variant.ID
	}
	now := time.Now()
	location, err := loadTimezone(input.Timezone)
	if err != nil {
		return TargetResult{}, err
	}
	today := now.In(location).Format("2006-01-02")
	records := make([]sqlite.DistributionRecord, 0)
	added, skipped := 0, 0
	for _, accountID := range selected {
		account, ok := accountMap[accountID]
		if !ok || account.Archived || account.PlatformStatus == "banned" {
			skipped++
			continue
		}
		if existingTargets[accountID] {
			skipped++
			continue
		}
		variantID, ok := variantByPlatform[account.Platform]
		if !ok {
			contentIDs := mediaIDsOf(content.Media)
			variantID = uuid.NewString()
			if err := s.store.CreateVariant(ctx, workspaceID, sqlite.CreateVariantRecord{
				ID: variantID, ContentID: contentID, Platform: account.Platform, Caption: content.Caption,
				MediaIDs: contentIDs, Now: now,
			}); err != nil {
				return TargetResult{}, err
			}
			variantByPlatform[account.Platform] = variantID
		}
		position, err := s.store.NextQueuePosition(ctx, accountID)
		if err != nil {
			return TargetResult{}, err
		}
		unit, value := effectiveInterval(account, profileMap[account.ProfileID], settings)
		var planned *string
		if unit != "" && value > 0 {
			base := today
			latest, err := s.store.LatestPlannedDate(ctx, accountID)
			if err != nil {
				return TargetResult{}, err
			}
			if latest != nil {
				base = *latest
			}
			next, err := addInterval(base, unit, value)
			if err != nil {
				return TargetResult{}, err
			}
			planned = &next
		}
		code, err := s.newPublicCode(ctx)
		if err != nil {
			return TargetResult{}, err
		}
		distID := uuid.NewString()
		records = append(records, sqlite.DistributionRecord{
			ID: distID, WorkspaceID: workspaceID, ContentID: contentID, VariantID: variantID,
			SocialAccountID: accountID, Status: "queued", QueuePosition: position,
			PlannedDate: planned, PublicCode: code, TargetGroupNames: groupNamesByAccount[accountID],
			CreatedAt: now,
		})
		added++
	}
	if len(records) > 0 {
		if err := s.store.CreateDistributions(ctx, records); err != nil {
			return TargetResult{}, err
		}
		if len(content.Comments) > 0 {
			for _, record := range records {
				if err := s.store.CopyContentCommentsToDistribution(ctx, workspaceID, contentID, record.ID, now); err != nil {
					return TargetResult{}, err
				}
			}
		}
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "content.targets_added", "content", contentID, map[string]any{"added": added, "skipped": skipped})
	updated, err := s.store.GetContent(ctx, workspaceID, contentID)
	if err != nil {
		return TargetResult{}, err
	}
	return TargetResult{Content: updated, Added: added, Skipped: skipped}, nil
}

func effectiveInterval(account models.SocialAccount, profile models.AccountProfile, settings models.WorkspaceSettings) (string, int) {
	if account.UploadIntervalUnit != "" && account.UploadIntervalValue > 0 {
		return account.UploadIntervalUnit, account.UploadIntervalValue
	}
	if profile.DefaultUploadIntervalUnit != "" && profile.DefaultUploadIntervalValue > 0 {
		return profile.DefaultUploadIntervalUnit, profile.DefaultUploadIntervalValue
	}
	return settings.UploadIntervalUnit, settings.UploadIntervalValue
}

func addInterval(base, unit string, value int) (string, error) {
	t, err := time.Parse("2006-01-02", base)
	if err != nil {
		return "", err
	}
	switch unit {
	case "days":
		t = t.AddDate(0, 0, value)
	case "months":
		t = t.AddDate(0, value, 0)
	default:
		return "", fmt.Errorf("unsupported interval unit %q", unit)
	}
	return t.Format("2006-01-02"), nil
}

func loadTimezone(raw string) (*time.Location, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return time.UTC, nil
	}
	if value == "Local" {
		return nil, invalid("invalid_timezone", "timezone", "timezone must be a valid IANA time zone")
	}
	location, err := time.LoadLocation(value)
	if err != nil {
		return nil, invalid("invalid_timezone", "timezone", "timezone must be a valid IANA time zone")
	}
	return location, nil
}

func MonthForTimezone(raw string) (string, error) {
	location, err := loadTimezone(raw)
	if err != nil {
		return "", err
	}
	return time.Now().In(location).Format("2006-01"), nil
}

func (s *Service) UpdateDistribution(ctx context.Context, workspaceID, actor, distributionID string, input UpdateDistributionInput) (models.Distribution, error) {
	current, err := s.store.GetDistribution(ctx, workspaceID, distributionID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Distribution{}, invalid("not_found", "", "distribution not found")
		}
		return models.Distribution{}, err
	}
	if current.Status == "published" && (input.Status != nil || input.Stage != nil) {
		return models.Distribution{}, invalid("published_locked", "status", "published distribution status cannot be changed")
	}
	var status *string
	if input.Status != nil {
		value := strings.TrimSpace(*input.Status)
		if value != "draft" && value != "queued" && value != "cancelled" {
			return models.Distribution{}, invalid("invalid_status", "status", "status must be draft, queued, or cancelled")
		}
		status = &value
	}
	var stage *string
	if input.Stage != nil {
		value := strings.TrimSpace(*input.Stage)
		if value != "plan" && value != "cart" && value != "skipped" {
			return models.Distribution{}, invalid("invalid_stage", "stage", "stage must be plan, cart, or skipped")
		}
		stage = &value
	}
	plannedSet := input.ClearPlannedDate || input.PlannedDate != nil
	var planned *string
	if input.PlannedDate != nil && !input.ClearPlannedDate {
		value := strings.TrimSpace(*input.PlannedDate)
		if value == "" {
			input.ClearPlannedDate = true
			plannedSet = true
		} else {
			if _, err := time.Parse("2006-01-02", value); err != nil {
				return models.Distribution{}, invalid("invalid_planned_date", "planned_date", "planned date must use YYYY-MM-DD")
			}
			planned = &value
		}
	}
	if input.ClearPlannedDate {
		planned = nil
		plannedSet = true
	}
	if err := s.store.UpdateDistribution(ctx, workspaceID, distributionID, status, stage, plannedSet, planned, time.Now()); err != nil {
		return models.Distribution{}, err
	}
	captionSet := input.ClearCaptionOverride || input.CaptionOverride != nil
	caption := input.CaptionOverride
	if input.ClearCaptionOverride {
		caption = nil
	}
	mediaSet := input.MediaIDs != nil
	var mediaIDs []string
	if input.MediaIDs != nil {
		mediaIDs = *input.MediaIDs
	}
	if captionSet || mediaSet || input.ClearMediaOverride {
		if err := s.store.UpdateDistributionOverrides(ctx, workspaceID, distributionID, captionSet, caption, mediaSet, input.ClearMediaOverride, mediaIDs, time.Now()); err != nil {
			if errors.Is(err, sqlite.ErrNotFound) {
				return models.Distribution{}, invalid("not_found", "", "distribution not found")
			}
			return models.Distribution{}, invalid("invalid_request", "", err.Error())
		}
	}
	if stage != nil {
		if *stage == "cart" {
			if err := s.store.EnsurePostTask(ctx, workspaceID, distributionID, time.Now()); err != nil {
				return models.Distribution{}, err
			}
		} else {
			_ = s.store.ClosePostTask(ctx, workspaceID, distributionID, time.Now())
		}
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "distribution.updated", "distribution", distributionID, nil)
	_ = current
	return s.store.GetDistribution(ctx, workspaceID, distributionID)
}

func (s *Service) ReorderQueue(ctx context.Context, workspaceID, actor, accountID string, orderedIDs []string) ([]models.Distribution, error) {
	if err := s.store.ReorderQueue(ctx, workspaceID, accountID, orderedIDs, time.Now()); err != nil {
		return nil, invalid("invalid_queue_order", "distribution_ids", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "queue.reordered", "social_account", accountID, nil)
	return s.store.ListQueue(ctx, workspaceID, accountID)
}

func (s *Service) Queue(ctx context.Context, workspaceID, accountID string) ([]models.Distribution, error) {
	return s.store.ListQueue(ctx, workspaceID, accountID)
}

func (s *Service) Dashboard(ctx context.Context, workspaceID, timezone string) (models.DashboardData, error) {
	location, err := loadTimezone(timezone)
	if err != nil {
		return models.DashboardData{}, err
	}
	return s.store.Dashboard(ctx, workspaceID, time.Now().In(location).Format("2006-01-02"))
}

func (s *Service) Calendar(ctx context.Context, workspaceID, month, timezone string) ([]models.Distribution, error) {
	location, err := loadTimezone(timezone)
	if err != nil {
		return nil, err
	}
	if month == "" {
		month = time.Now().In(location).Format("2006-01")
	}
	start, err := time.Parse("2006-01", month)
	if err != nil {
		return nil, invalid("invalid_month", "month", "month must use YYYY-MM")
	}
	end := start.AddDate(0, 1, -1)
	return s.store.Calendar(ctx, workspaceID, start.Format("2006-01-02"), end.Format("2006-01-02"))
}

func (s *Service) PublicReference(ctx context.Context, rawCode string) (PublicReference, error) {
	code, err := publicref.Normalize(rawCode)
	if err != nil {
		return PublicReference{}, invalid("not_found", "", "reference not found")
	}
	workspaceID, entityType, entityID, err := s.store.PublicReference(ctx, code)
	if errors.Is(err, sqlite.ErrNotFound) {
		return PublicReference{}, invalid("not_found", "", "reference not found")
	}
	if err != nil {
		return PublicReference{}, err
	}
	result := PublicReference{Code: code, Type: entityType, Links: make([]PublicLink, 0)}
	switch entityType {
	case "content":
		content, err := s.store.GetContent(ctx, workspaceID, entityID)
		if errors.Is(err, sqlite.ErrNotFound) {
			return PublicReference{}, invalid("not_found", "", "reference not found")
		}
		if err != nil {
			return PublicReference{}, err
		}
		published := false
		for _, d := range content.Distributions {
			if d.Status == "published" {
				published = true
				break
			}
		}
		if !published {
			return PublicReference{}, invalid("not_found", "", "reference not found")
		}
		result.Title = content.Title
		result.UpdatedAt = content.UpdatedAt
		usages, err := s.store.PublicLinksForContent(ctx, workspaceID, entityID)
		if err != nil {
			return PublicReference{}, err
		}
		result.Links = dedupeLinks(usages)
	case "distribution":
		dist, err := s.store.GetDistribution(ctx, workspaceID, entityID)
		if errors.Is(err, sqlite.ErrNotFound) {
			return PublicReference{}, invalid("not_found", "", "reference not found")
		}
		if err != nil {
			return PublicReference{}, err
		}
		if dist.Status != "published" {
			return PublicReference{}, invalid("not_found", "", "reference not found")
		}
		result.Title = dist.ContentTitle
		result.UpdatedAt = dist.UpdatedAt
		usages, err := s.store.PublicLinksForDistribution(ctx, workspaceID, entityID)
		if err != nil {
			return PublicReference{}, err
		}
		result.Links = dedupeLinks(usages)
	default:
		return PublicReference{}, invalid("not_found", "", "reference not found")
	}
	return result, nil
}

func dedupeLinks(usages []models.LinkUsage) []PublicLink {
	links := make([]PublicLink, 0)
	seen := map[string]bool{}
	for _, usage := range usages {
		if usage.URL == "" || seen[usage.URL] {
			continue
		}
		seen[usage.URL] = true
		links = append(links, PublicLink{Name: usage.Name, URL: usage.URL})
	}
	return links
}

func (s *Service) UpdateWorkspaceOptions(ctx context.Context, workspaceID, actor string, maxUploadBytes *int64, allowedMIME *string, intervalUnit *string, intervalValue *int) error {
	if maxUploadBytes != nil && (*maxUploadBytes < 0 || (*maxUploadBytes > 0 && *maxUploadBytes < 1024)) {
		return invalid("invalid_upload_limit", "max_upload_bytes", "upload limit must be 0 for unlimited or at least 1024 bytes")
	}
	if allowedMIME != nil {
		normalized := strings.TrimSpace(*allowedMIME)
		parts := strings.Split(normalized, ",")
		clean := make([]string, 0, len(parts))
		for _, part := range parts {
			part = strings.ToLower(strings.TrimSpace(part))
			if part == "" {
				continue
			}
			clean = append(clean, part)
		}
		if len(clean) == 0 {
			return invalid("invalid_mime_types", "allowed_mime_types", "at least one allowed MIME type is required")
		}
		*allowedMIME = strings.Join(clean, ",")
	}
	if intervalUnit != nil {
		unit := strings.TrimSpace(*intervalUnit)
		if unit != "" && unit != "days" && unit != "months" {
			return invalid("invalid_interval_unit", "upload_interval_unit", "interval unit must be days or months")
		}
		*intervalUnit = unit
		if unit == "" {
			zero := 0
			intervalValue = &zero
		} else if intervalValue == nil || *intervalValue < 1 || *intervalValue > 365 {
			return invalid("invalid_interval_value", "upload_interval_value", "interval value must be 1 to 365")
		}
	}
	if err := s.store.UpdateWorkspaceOptions(ctx, workspaceID, maxUploadBytes, allowedMIME, intervalUnit, intervalValue, time.Now()); err != nil {
		return err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "settings.queue_updated", "workspace", workspaceID, nil)
	return nil
}

func (s *Service) PostingSession(ctx context.Context, workspaceID, contentID string, distributionIDs []string) (models.PostingSession, error) {
	content, err := s.store.GetContent(ctx, workspaceID, contentID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.PostingSession{}, invalid("not_found", "", "content not found")
		}
		return models.PostingSession{}, err
	}
	wanted := map[string]bool{}
	for _, id := range distributionIDs {
		if id != "" {
			wanted[id] = true
		}
	}
	distributions := make([]models.Distribution, 0)
	for _, dist := range content.Distributions {
		if len(wanted) > 0 {
			if !wanted[dist.ID] {
				continue
			}
		} else if dist.Stage != "cart" {
			continue
		}
		distributions = append(distributions, dist)
	}
	if len(wanted) > 0 && len(distributions) != len(wanted) {
		return models.PostingSession{}, invalid("invalid_distribution", "distribution_ids", "one or more distributions do not belong to this content")
	}
	variants := map[string]models.ContentVariant{}
	for _, variant := range content.Variants {
		variants[variant.ID] = variant
	}
	result := models.PostingSession{
		ContentID: content.ID, ContentTitle: content.Title, PublicCode: content.PublicCode,
		Targets: make([]models.PostingTarget, 0, len(distributions)),
	}
	for _, dist := range distributions {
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
		comments, err := s.store.ListComments(ctx, workspaceID, dist.ID)
		if err != nil {
			return models.PostingSession{}, err
		}
		target := models.PostingTarget{Distribution: dist, Caption: caption, Media: media, Comments: comments}
		if record, err := s.store.PublicationRecord(ctx, workspaceID, dist.ID); err == nil {
			target.PublicationRecord = &record
		} else if !errors.Is(err, sqlite.ErrNotFound) {
			return models.PostingSession{}, err
		}
		result.Targets = append(result.Targets, target)
	}
	return result, nil
}
