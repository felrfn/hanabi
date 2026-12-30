package accounts

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/felrfn/hanabi/pkg/credentials"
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

var Platforms = []models.PlatformInfo{
	{ID: "instagram", Name: "Instagram", Capability: "manual"},
	{ID: "tiktok", Name: "TikTok", Capability: "manual"},
	{ID: "x", Name: "X (Twitter)", Capability: "manual"},
	{ID: "threads", Name: "Threads", Capability: "manual"},
	{ID: "bluesky", Name: "Bluesky", Capability: "manual"},
	{ID: "mastodon", Name: "Mastodon", Capability: "manual"},
	{ID: "telegram", Name: "Telegram", Capability: "manual"},
}

var platformSet = func() map[string]struct{} {
	out := make(map[string]struct{}, len(Platforms))
	for _, platform := range Platforms {
		out[platform.ID] = struct{}{}
	}
	return out
}()

type Service struct {
	store *sqlite.Store
	vault *credentials.Vault
}

func NewService(store *sqlite.Store, vault *credentials.Vault) *Service {
	return &Service{store: store, vault: vault}
}

type ProfileInput struct {
	Name                       string   `json:"name"`
	LoginIdentifier            string   `json:"login_identifier"`
	LoginMethod                string   `json:"login_method"`
	Password                   *string  `json:"password"`
	CredentialNotes            *string  `json:"credential_notes"`
	AccountNotes               string   `json:"account_notes"`
	Platforms                  []string `json:"platforms"`
	CategoryIDs                []string `json:"category_ids"`
	AvatarMediaID              *string  `json:"avatar_media_id"`
	DefaultUploadIntervalUnit  string   `json:"default_upload_interval_unit"`
	DefaultUploadIntervalValue int      `json:"default_upload_interval_value"`
	Archived                   bool     `json:"archived"`
}

type SocialAccountInput struct {
	Handle                     *string  `json:"handle"`
	DisplayName                *string  `json:"display_name"`
	PlatformStatus             *string  `json:"platform_status"`
	Archived                   *bool    `json:"archived"`
	UploadIntervalUnit         *string  `json:"upload_interval_unit"`
	UploadIntervalValue        *int     `json:"upload_interval_value"`
	CategoryIDs                []string `json:"category_ids"`
	CategoriesOverridden       *bool    `json:"categories_overridden"`
	AvatarMediaID              *string  `json:"avatar_media_id"`
	ModerationReasonCategoryID string   `json:"moderation_reason_category_id"`
	ModerationNotes            string   `json:"moderation_notes"`
}

type OverrideInput struct {
	LoginMethod     string  `json:"login_method"`
	LoginIdentifier string  `json:"login_identifier"`
	Password        *string `json:"password"`
	CredentialNotes *string `json:"credential_notes"`
}

type RevealResult struct {
	LoginMethod     string `json:"login_method"`
	LoginIdentifier string `json:"login_identifier"`
	Password        string `json:"password,omitempty"`
	CredentialNotes string `json:"credential_notes,omitempty"`
	UsingOverride   bool   `json:"using_override"`
}

func (s *Service) ListCategories(ctx context.Context, workspaceID string) ([]models.AccountCategory, error) {
	return s.store.ListCategories(ctx, workspaceID)
}

func (s *Service) CreateCategory(ctx context.Context, workspaceID, actor, name string) (models.AccountCategory, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return models.AccountCategory{}, invalid("invalid_category_name", "name", "category name must be 1 to 80 characters")
	}
	id := uuid.NewString()
	if err := s.store.CreateCategory(ctx, workspaceID, id, name, time.Now()); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return models.AccountCategory{}, invalid("category_exists", "name", "category name already exists")
		}
		return models.AccountCategory{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "account_category.created", "account_category", id, map[string]any{"name": name})
	return models.AccountCategory{ID: id, Name: name}, nil
}

func (s *Service) UpdateCategory(ctx context.Context, workspaceID, actor, id, name string, archived bool) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return invalid("invalid_category_name", "name", "category name must be 1 to 80 characters")
	}
	if err := s.store.UpdateCategory(ctx, workspaceID, id, name, archived, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return invalid("not_found", "", "category not found")
		}
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return invalid("category_exists", "name", "category name already exists")
		}
		return err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "account_category.updated", "account_category", id, map[string]any{"name": name, "archived": archived})
	return nil
}

func (s *Service) DeleteCategory(ctx context.Context, workspaceID, actor, id string) (deletion.Outcome, error) {
	outcome, err := s.store.DeleteAccountCategory(ctx, workspaceID, id)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", invalid("not_found", "", "category not found")
		}
		return "", err
	}
	action := "account_category.deleted"
	if outcome == deletion.Archived {
		action = "account_category.archived"
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, action, "account_category", id, map[string]any{"via": "delete"})
	return outcome, nil
}

func (s *Service) ListProfiles(ctx context.Context, workspaceID string) ([]models.AccountProfile, error) {
	return s.store.ListProfiles(ctx, workspaceID)
}

func (s *Service) ListProfilesPage(ctx context.Context, workspaceID string, page, pageSize int) ([]models.AccountProfile, models.Pagination, error) {
	items, total, err := s.store.ListProfilesPage(ctx, workspaceID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return items, models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

func (s *Service) validateAvatar(ctx context.Context, workspaceID string, mediaID *string) error {
	if mediaID == nil || strings.TrimSpace(*mediaID) == "" {
		return nil
	}
	exists, err := s.store.MediaAssetExists(ctx, workspaceID, strings.TrimSpace(*mediaID))
	if err != nil {
		return err
	}
	if !exists {
		return invalid("invalid_media", "avatar_media_id", "avatar media not found")
	}
	return nil
}

func (s *Service) GetProfile(ctx context.Context, workspaceID, profileID string) (models.AccountProfile, error) {
	return s.store.GetProfile(ctx, workspaceID, profileID)
}

func normalizeProfileInput(input *ProfileInput, creating bool) error {
	input.Name = strings.TrimSpace(input.Name)
	input.LoginIdentifier = strings.TrimSpace(input.LoginIdentifier)
	input.LoginMethod = strings.TrimSpace(input.LoginMethod)
	input.AccountNotes = strings.TrimSpace(input.AccountNotes)
	if input.Name == "" || len(input.Name) > 120 {
		return invalid("invalid_profile_name", "name", "profile name must be 1 to 120 characters")
	}
	if input.LoginIdentifier == "" {
		return invalid("invalid_login_identifier", "login_identifier", "login identifier is required")
	}
	if input.LoginMethod != "password" && input.LoginMethod != "google_sso" {
		return invalid("invalid_login_method", "login_method", "login method must be password or google_sso")
	}
	if creating {
		seen := make(map[string]struct{}, len(input.Platforms))
		for _, platform := range input.Platforms {
			if _, ok := platformSet[platform]; !ok {
				return invalid("invalid_platform", "platforms", "unknown platform")
			}
			if _, dup := seen[platform]; dup {
				return invalid("duplicate_platform", "platforms", "platform must be unique per profile")
			}
			seen[platform] = struct{}{}
		}
		if len(seen) == 0 {
			return invalid("platform_required", "platforms", "select at least one platform")
		}
	}
	if input.LoginMethod == "password" && creating && (input.Password == nil || *input.Password == "") {
		return invalid("password_required", "password", "password is required for password login")
	}
	input.DefaultUploadIntervalUnit = strings.TrimSpace(input.DefaultUploadIntervalUnit)
	if input.DefaultUploadIntervalUnit != "" && input.DefaultUploadIntervalUnit != "days" && input.DefaultUploadIntervalUnit != "months" {
		return invalid("invalid_interval_unit", "default_upload_interval_unit", "interval unit must be days or months")
	}
	if input.DefaultUploadIntervalUnit == "" {
		input.DefaultUploadIntervalValue = 0
	} else if input.DefaultUploadIntervalValue < 1 || input.DefaultUploadIntervalValue > 365 {
		return invalid("invalid_interval_value", "default_upload_interval_value", "interval value must be 1 to 365")
	}
	return nil
}

func (s *Service) CreateProfile(ctx context.Context, workspaceID, actor string, input ProfileInput) (models.AccountProfile, error) {
	if err := normalizeProfileInput(&input, true); err != nil {
		return models.AccountProfile{}, err
	}
	if err := s.validateAvatar(ctx, workspaceID, input.AvatarMediaID); err != nil {
		return models.AccountProfile{}, err
	}
	passwordCipher := ""
	notesCipher := ""
	var err error
	if input.Password != nil && *input.Password != "" {
		passwordCipher, err = s.vault.Encrypt(*input.Password)
		if err != nil {
			return models.AccountProfile{}, invalid("vault_locked", "", "credential vault is locked")
		}
	}
	if input.CredentialNotes != nil && *input.CredentialNotes != "" {
		notesCipher, err = s.vault.Encrypt(*input.CredentialNotes)
		if err != nil {
			return models.AccountProfile{}, invalid("vault_locked", "", "credential vault is locked")
		}
	}
	id := uuid.NewString()
	if err := s.store.CreateProfile(ctx, sqlite.CreateProfileRecord{
		ID:                         id,
		WorkspaceID:                workspaceID,
		Name:                       input.Name,
		LoginIdentifier:            input.LoginIdentifier,
		LoginMethod:                input.LoginMethod,
		PasswordCiphertext:         passwordCipher,
		CredentialNotesCiphertext:  notesCipher,
		AccountNotes:               input.AccountNotes,
		Platforms:                  input.Platforms,
		CategoryIDs:                input.CategoryIDs,
		DefaultUploadIntervalUnit:  input.DefaultUploadIntervalUnit,
		DefaultUploadIntervalValue: input.DefaultUploadIntervalValue,
		CreatedAt:                  time.Now(),
	}); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return models.AccountProfile{}, invalid("profile_conflict", "platforms", "platform already exists on this profile")
		}
		return models.AccountProfile{}, err
	}
	if input.AvatarMediaID != nil {
		_ = s.store.SetProfileAvatar(ctx, workspaceID, id, strings.TrimSpace(*input.AvatarMediaID), time.Now())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "account_profile.created", "account_profile", id, map[string]any{"name": input.Name})
	return s.store.GetProfile(ctx, workspaceID, id)
}

func (s *Service) UpdateProfile(ctx context.Context, workspaceID, actor, profileID string, input ProfileInput) (models.AccountProfile, error) {
	if err := normalizeProfileInput(&input, false); err != nil {
		return models.AccountProfile{}, err
	}
	if err := s.validateAvatar(ctx, workspaceID, input.AvatarMediaID); err != nil {
		return models.AccountProfile{}, err
	}
	currentProfile, err := s.store.GetProfile(ctx, workspaceID, profileID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.AccountProfile{}, invalid("not_found", "", "account profile not found")
		}
		return models.AccountProfile{}, err
	}
	if input.CategoryIDs == nil {
		input.CategoryIDs = make([]string, 0, len(currentProfile.Categories))
		for _, category := range currentProfile.Categories {
			input.CategoryIDs = append(input.CategoryIDs, category.ID)
		}
	}
	currentCreds, err := s.store.ProfileCredentialsByID(ctx, workspaceID, profileID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.AccountProfile{}, invalid("not_found", "", "account profile not found")
		}
		return models.AccountProfile{}, err
	}
	passwordCipher := currentCreds.PasswordCiphertext
	notesCipher := currentCreds.CredentialNotesCiphertext
	if input.LoginMethod == "google_sso" {
		passwordCipher = ""
	} else if input.Password != nil && *input.Password != "" {
		passwordCipher, err = s.vault.Encrypt(*input.Password)
		if err != nil {
			return models.AccountProfile{}, invalid("vault_locked", "", "credential vault is locked")
		}
	} else if passwordCipher == "" {
		return models.AccountProfile{}, invalid("password_required", "password", "password is required for password login")
	}
	if input.CredentialNotes != nil {
		if *input.CredentialNotes == "" {
			notesCipher = ""
		} else {
			notesCipher, err = s.vault.Encrypt(*input.CredentialNotes)
			if err != nil {
				return models.AccountProfile{}, invalid("vault_locked", "", "credential vault is locked")
			}
		}
	}
	if err := s.store.UpdateProfile(ctx, workspaceID, profileID, input.Name, input.LoginIdentifier,
		input.LoginMethod, passwordCipher, notesCipher, input.AccountNotes, input.Archived,
		input.DefaultUploadIntervalUnit, input.DefaultUploadIntervalValue, input.CategoryIDs, time.Now()); err != nil {
		return models.AccountProfile{}, err
	}
	if input.AvatarMediaID != nil {
		if err := s.store.SetProfileAvatar(ctx, workspaceID, profileID, strings.TrimSpace(*input.AvatarMediaID), time.Now()); err != nil {
			return models.AccountProfile{}, err
		}
	}
	metadata := map[string]any{"name": input.Name, "archived": input.Archived}
	if input.Password != nil && *input.Password != "" {
		metadata["password_changed"] = true
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "account_profile.updated", "account_profile", profileID, metadata)
	return s.store.GetProfile(ctx, workspaceID, profileID)
}

func (s *Service) DeleteProfile(ctx context.Context, workspaceID, actor, profileID string) (deletion.Outcome, error) {
	outcome, err := s.store.DeleteAccountProfile(ctx, workspaceID, profileID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", invalid("not_found", "", "account profile not found")
		}
		return "", err
	}
	action := "account_profile.deleted"
	if outcome == deletion.Archived {
		action = "account_profile.archived"
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, action, "account_profile", profileID, map[string]any{"via": "delete"})
	return outcome, nil
}

func (s *Service) DeleteSocialAccount(ctx context.Context, workspaceID, actor, accountID string) (deletion.Outcome, error) {
	outcome, err := s.store.DeleteSocialAccount(ctx, workspaceID, accountID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", invalid("not_found", "", "social account not found")
		}
		return "", err
	}
	action := "social_account.deleted"
	if outcome == deletion.Archived {
		action = "social_account.archived"
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, action, "social_account", accountID, map[string]any{"via": "delete"})
	return outcome, nil
}

func (s *Service) UpdateSocialAccount(ctx context.Context, workspaceID, actor, accountID string, input SocialAccountInput) (models.AccountProfile, error) {
	record, err := s.store.GetSocialAccountRecord(ctx, workspaceID, accountID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.AccountProfile{}, invalid("not_found", "", "social account not found")
		}
		return models.AccountProfile{}, err
	}
	if err := s.validateAvatar(ctx, workspaceID, input.AvatarMediaID); err != nil {
		return models.AccountProfile{}, err
	}
	profile, err := s.store.GetProfile(ctx, workspaceID, record.ProfileID)
	if err != nil {
		return models.AccountProfile{}, err
	}
	handle := record.Handle
	if input.Handle != nil {
		handle = strings.TrimSpace(*input.Handle)
	}
	displayName := record.DisplayName
	if input.DisplayName != nil {
		displayName = strings.TrimSpace(*input.DisplayName)
	}
	status := record.PlatformStatus
	if input.PlatformStatus != nil {
		status = strings.TrimSpace(*input.PlatformStatus)
	}
	if status != "active" && status != "restricted" && status != "banned" {
		return models.AccountProfile{}, invalid("invalid_platform_status", "platform_status", "platform status must be active, restricted, or banned")
	}
	archived := record.Archived
	if input.Archived != nil {
		archived = *input.Archived
	}
	unit := record.UploadIntervalUnit
	if input.UploadIntervalUnit != nil {
		unit = strings.TrimSpace(*input.UploadIntervalUnit)
	}
	if unit != "" && unit != "days" && unit != "months" {
		return models.AccountProfile{}, invalid("invalid_interval_unit", "upload_interval_unit", "interval unit must be days or months")
	}
	value := record.UploadIntervalValue
	if input.UploadIntervalValue != nil {
		value = *input.UploadIntervalValue
	}
	if unit == "" {
		value = 0
	} else if value < 1 || value > 365 {
		return models.AccountProfile{}, invalid("invalid_interval_value", "upload_interval_value", "interval value must be 1 to 365")
	}
	categoriesOverridden := record.CategoriesOverridden
	if input.CategoriesOverridden != nil {
		categoriesOverridden = *input.CategoriesOverridden
	} else if input.CategoryIDs != nil {
		categoriesOverridden = true
	}
	categoryIDs := input.CategoryIDs
	if !categoriesOverridden {
		categoryIDs = make([]string, 0, len(profile.Categories))
		for _, category := range profile.Categories {
			categoryIDs = append(categoryIDs, category.ID)
		}
	} else if categoryIDs == nil {
		categoryIDs = categoriesIDs(record, s, ctx)
	}
	now := time.Now()
	var moderation *sqlite.ModerationCaseRecord
	moderatedCaseID := ""
	if status != record.PlatformStatus && (status == "banned" || status == "restricted") {
		reasonID := strings.TrimSpace(input.ModerationReasonCategoryID)
		notes := strings.TrimSpace(input.ModerationNotes)
		if reasonID == "" {
			return models.AccountProfile{}, invalid("moderation_reason_required", "moderation_reason_category_id", "moderation reason category is required")
		}
		if notes == "" {
			return models.AccountProfile{}, invalid("moderation_notes_required", "moderation_notes", "moderation notes are required")
		}
		category, err := s.store.GetModerationCategory(ctx, workspaceID, reasonID)
		if err != nil {
			if errors.Is(err, sqlite.ErrNotFound) {
				return models.AccountProfile{}, invalid("invalid_moderation_reason", "moderation_reason_category_id", "moderation reason category not found")
			}
			return models.AccountProfile{}, err
		}
		if category.Archived {
			return models.AccountProfile{}, invalid("invalid_moderation_reason", "moderation_reason_category_id", "moderation reason category is archived")
		}
		caseType := "account_restricted"
		if status == "banned" {
			caseType = "account_banned"
		}
		snapshot, err := json.Marshal(map[string]any{
			"account_id":      accountID,
			"profile_id":      record.ProfileID,
			"profile_name":    profile.Name,
			"platform":        record.Platform,
			"handle":          handle,
			"display_name":    displayName,
			"platform_status": status,
		})
		if err != nil {
			return models.AccountProfile{}, err
		}
		moderatedCaseID = uuid.NewString()
		moderation = &sqlite.ModerationCaseRecord{
			ID:               moderatedCaseID,
			WorkspaceID:      workspaceID,
			CaseType:         caseType,
			Status:           "open",
			ReasonCategoryID: reasonID,
			Notes:            notes,
			DetectedAt:       now.UTC().Format(time.RFC3339),
			SocialAccountID:  accountID,
			Targets: []sqlite.ModerationTargetRecord{{
				ID:           uuid.NewString(),
				TargetType:   "account",
				EntityID:     accountID,
				SnapshotJSON: string(snapshot),
			}},
			CreatedAt: now,
		}
	}
	var updateErr error
	if moderation != nil {
		updateErr = s.store.UpdateSocialAccountWithModeration(ctx, workspaceID, accountID, handle, displayName, status, archived, unit, value, categoryIDs, categoriesOverridden, moderation, now)
	} else {
		updateErr = s.store.UpdateSocialAccount(ctx, workspaceID, accountID, handle, displayName, status, archived, unit, value, categoryIDs, categoriesOverridden, now)
	}
	if updateErr != nil {
		return models.AccountProfile{}, updateErr
	}
	if input.AvatarMediaID != nil {
		if err := s.store.SetSocialAccountAvatar(ctx, workspaceID, accountID, strings.TrimSpace(*input.AvatarMediaID), now); err != nil {
			return models.AccountProfile{}, err
		}
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "social_account.updated", "social_account", accountID, map[string]any{
		"platform_status": status, "archived": archived, "interval_unit": unit, "interval_value": value,
	})
	if moderation != nil {
		_ = s.store.LogActivity(ctx, workspaceID, actor, "moderation_case.created", "moderation_case", moderatedCaseID, map[string]any{
			"case_type": moderation.CaseType, "social_account_id": accountID,
		})
	}
	return s.store.GetProfile(ctx, workspaceID, record.ProfileID)
}

func categoriesIDs(record models.SocialAccountRecord, s *Service, ctx context.Context) []string {
	profile, err := s.store.GetProfile(ctx, record.WorkspaceID, record.ProfileID)
	if err != nil {
		return nil
	}
	for _, account := range profile.SocialAccounts {
		if account.ID == record.ID {
			ids := make([]string, 0, len(account.Categories))
			for _, category := range account.Categories {
				ids = append(ids, category.ID)
			}
			return ids
		}
	}
	return nil
}

func (s *Service) SetCredentialOverride(ctx context.Context, workspaceID, actor, accountID string, input OverrideInput) (models.AccountProfile, error) {
	record, err := s.store.GetSocialAccountRecord(ctx, workspaceID, accountID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.AccountProfile{}, invalid("not_found", "", "social account not found")
		}
		return models.AccountProfile{}, err
	}
	input.LoginMethod = strings.TrimSpace(input.LoginMethod)
	input.LoginIdentifier = strings.TrimSpace(input.LoginIdentifier)
	if input.LoginMethod != "" && input.LoginMethod != "password" && input.LoginMethod != "google_sso" {
		return models.AccountProfile{}, invalid("invalid_login_method", "login_method", "login method must be password or google_sso")
	}
	passwordCipher := record.OverridePasswordCiphertext
	if input.LoginMethod == "google_sso" {
		passwordCipher = ""
	} else if input.Password != nil {
		if strings.TrimSpace(*input.Password) == "" {
			passwordCipher = ""
		} else {
			passwordCipher, err = s.vault.Encrypt(*input.Password)
			if err != nil {
				return models.AccountProfile{}, invalid("vault_locked", "", "credential vault is locked")
			}
		}
	}
	notesCipher := record.OverrideNotesCiphertext
	if input.CredentialNotes != nil {
		if strings.TrimSpace(*input.CredentialNotes) == "" {
			notesCipher = ""
		} else {
			notesCipher, err = s.vault.Encrypt(*input.CredentialNotes)
			if err != nil {
				return models.AccountProfile{}, invalid("vault_locked", "", "credential vault is locked")
			}
		}
	}
	if err := s.store.SetCredentialOverride(ctx, workspaceID, accountID, input.LoginMethod, input.LoginIdentifier, passwordCipher, notesCipher, time.Now()); err != nil {
		return models.AccountProfile{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "social_account.credentials_overridden", "social_account", accountID, nil)
	return s.store.GetProfile(ctx, workspaceID, record.ProfileID)
}

func (s *Service) ClearCredentialOverride(ctx context.Context, workspaceID, actor, accountID string) (models.AccountProfile, error) {
	record, err := s.store.GetSocialAccountRecord(ctx, workspaceID, accountID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.AccountProfile{}, invalid("not_found", "", "social account not found")
		}
		return models.AccountProfile{}, err
	}
	if err := s.store.ClearCredentialOverride(ctx, workspaceID, accountID, time.Now()); err != nil {
		return models.AccountProfile{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "social_account.credentials_override_removed", "social_account", accountID, nil)
	return s.store.GetProfile(ctx, workspaceID, record.ProfileID)
}

func (s *Service) RevealProfileCredentials(ctx context.Context, workspaceID, profileID string) (RevealResult, error) {
	rec, err := s.store.ProfileCredentialsByID(ctx, workspaceID, profileID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return RevealResult{}, invalid("not_found", "", "account profile not found")
		}
		return RevealResult{}, err
	}
	return s.decrypt(rec.LoginMethod, rec.LoginIdentifier, rec.PasswordCiphertext, rec.CredentialNotesCiphertext, false)
}

func (s *Service) RevealSocialAccountCredentials(ctx context.Context, workspaceID, accountID string) (RevealResult, error) {
	record, err := s.store.GetSocialAccountRecord(ctx, workspaceID, accountID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return RevealResult{}, invalid("not_found", "", "social account not found")
		}
		return RevealResult{}, err
	}
	rec, err := s.store.ProfileCredentialsByID(ctx, workspaceID, record.ProfileID)
	if err != nil {
		return RevealResult{}, err
	}
	method := rec.LoginMethod
	if record.OverrideLoginMethod != "" {
		method = record.OverrideLoginMethod
	}
	identifier := rec.LoginIdentifier
	if record.OverrideLoginIdentifier != "" {
		identifier = record.OverrideLoginIdentifier
	}
	passwordCipher := rec.PasswordCiphertext
	if method == "google_sso" {
		passwordCipher = ""
	} else if record.OverridePasswordCiphertext != "" {
		passwordCipher = record.OverridePasswordCiphertext
	}
	notesCipher := rec.CredentialNotesCiphertext
	if record.OverrideNotesCiphertext != "" {
		notesCipher = record.OverrideNotesCiphertext
	}
	usingOverride := record.OverrideLoginMethod != "" || record.OverrideLoginIdentifier != "" ||
		record.OverridePasswordCiphertext != "" || record.OverrideNotesCiphertext != ""
	return s.decrypt(method, identifier, passwordCipher, notesCipher, usingOverride)
}

func (s *Service) decrypt(method, identifier, passwordCipher, notesCipher string, override bool) (RevealResult, error) {
	result := RevealResult{LoginMethod: method, LoginIdentifier: identifier, UsingOverride: override}
	if passwordCipher != "" {
		password, err := s.vault.Decrypt(passwordCipher)
		if err != nil {
			return RevealResult{}, invalid("vault_locked", "", "credential vault is locked or the key is invalid")
		}
		result.Password = password
	}
	if notesCipher != "" {
		notes, err := s.vault.Decrypt(notesCipher)
		if err != nil {
			return RevealResult{}, invalid("vault_locked", "", "credential vault is locked or the key is invalid")
		}
		result.CredentialNotes = notes
	}
	return result, nil
}

func (s *Service) ListGroups(ctx context.Context, workspaceID string) ([]models.AccountGroup, error) {
	return s.store.ListGroups(ctx, workspaceID)
}

func (s *Service) ListGroupsPage(ctx context.Context, workspaceID string, page, pageSize int) ([]models.AccountGroup, models.Pagination, error) {
	items, total, err := s.store.ListGroupsPage(ctx, workspaceID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, models.Pagination{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return items, models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

func validateGroupName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 120 {
		return "", invalid("invalid_group_name", "name", "group name must be 1 to 120 characters")
	}
	return name, nil
}

func (s *Service) CreateGroup(ctx context.Context, workspaceID, actor, name string, accountIDs []string) (models.AccountGroup, error) {
	name, err := validateGroupName(name)
	if err != nil {
		return models.AccountGroup{}, err
	}
	id := uuid.NewString()
	if err := s.store.CreateGroup(ctx, workspaceID, id, name, accountIDs, time.Now()); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return models.AccountGroup{}, invalid("group_exists", "name", "group name already exists")
		}
		return models.AccountGroup{}, invalid("invalid_member", "account_ids", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "account_group.created", "account_group", id, map[string]any{"name": name})
	return s.store.GetGroup(ctx, workspaceID, id)
}

func (s *Service) UpdateGroup(ctx context.Context, workspaceID, actor, groupID, name string, archived bool, accountIDs []string) (models.AccountGroup, error) {
	name, err := validateGroupName(name)
	if err != nil {
		return models.AccountGroup{}, err
	}
	if err := s.store.UpdateGroup(ctx, workspaceID, groupID, name, archived, accountIDs, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.AccountGroup{}, invalid("not_found", "", "group not found")
		}
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return models.AccountGroup{}, invalid("group_exists", "name", "group name already exists")
		}
		return models.AccountGroup{}, invalid("invalid_member", "account_ids", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "account_group.updated", "account_group", groupID, map[string]any{"name": name, "archived": archived})
	return s.store.GetGroup(ctx, workspaceID, groupID)
}

func (s *Service) DeleteGroup(ctx context.Context, workspaceID, actor, groupID string) (deletion.Outcome, error) {
	if err := s.store.DeleteGroup(ctx, workspaceID, groupID); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", invalid("not_found", "", "group not found")
		}
		return "", err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "account_group.deleted", "account_group", groupID, nil)
	return deletion.Deleted, nil
}
