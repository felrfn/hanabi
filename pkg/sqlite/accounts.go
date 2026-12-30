package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/felrfn/hanabi/pkg/deletion"
	"github.com/felrfn/hanabi/pkg/models"
)

type CreateProfileRecord struct {
	ID                         string
	WorkspaceID                string
	Name                       string
	LoginIdentifier            string
	LoginMethod                string
	PasswordCiphertext         string
	CredentialNotesCiphertext  string
	AccountNotes               string
	Platforms                  []string
	CategoryIDs                []string
	DefaultUploadIntervalUnit  string
	DefaultUploadIntervalValue int
	CreatedAt                  time.Time
}

func (s *Store) ListCategories(ctx context.Context, workspaceID string) ([]models.AccountCategory, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, name, archived_at IS NOT NULL FROM account_categories
		WHERE workspace_id = ? ORDER BY archived_at IS NOT NULL, name`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	categories := make([]models.AccountCategory, 0)
	for rows.Next() {
		var c models.AccountCategory
		var archived int
		if err := rows.Scan(&c.ID, &c.Name, &archived); err != nil {
			return nil, err
		}
		c.Archived = archived == 1
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (s *Store) CreateCategory(ctx context.Context, workspaceID, id, name string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	_, err := s.Write.ExecContext(ctx, `
		INSERT INTO account_categories (id, workspace_id, name, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`, id, workspaceID, name, ts, ts)
	return err
}

func (s *Store) UpdateCategory(ctx context.Context, workspaceID, id, name string, archived bool, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	var archivedAt any
	if archived {
		archivedAt = ts
	}
	result, err := s.Write.ExecContext(ctx, `
		UPDATE account_categories SET name = ?, archived_at = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`, name, archivedAt, ts, id, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) DeleteAccountCategory(ctx context.Context, workspaceID, categoryID string) (deletion.Outcome, error) {
	return s.deleteOrArchive(ctx, workspaceID, categoryID, deleteSpec{
		table:      "account_categories",
		archivable: true,
		referenced: func(ctx context.Context, tx *sqlx.Tx) (bool, error) {
			return existsTx(ctx, tx, `
				SELECT EXISTS (SELECT 1 FROM social_account_categories WHERE category_id = ?)`, categoryID)
		},
	}, time.Now())
}

func (s *Store) CreateProfile(ctx context.Context, rec CreateProfileRecord) error {
	ts := rec.CreatedAt.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	password := nullableString(rec.PasswordCiphertext)
	notes := nullableString(rec.CredentialNotesCiphertext)
	var defaultUnit any
	var defaultValue any
	if rec.DefaultUploadIntervalUnit != "" {
		defaultUnit = rec.DefaultUploadIntervalUnit
		defaultValue = rec.DefaultUploadIntervalValue
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO account_profiles
		(id, workspace_id, name, login_identifier, login_method, password_ciphertext,
		 credential_notes_ciphertext, account_notes, default_upload_interval_unit,
		 default_upload_interval_value, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.WorkspaceID, rec.Name, rec.LoginIdentifier, rec.LoginMethod,
		password, notes, rec.AccountNotes, defaultUnit, defaultValue, ts, ts); err != nil {
		return err
	}
	for _, categoryID := range rec.CategoryIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO account_profile_categories (profile_id, category_id)
			SELECT ?, id FROM account_categories WHERE id = ? AND workspace_id = ?`,
			rec.ID, categoryID, rec.WorkspaceID); err != nil {
			return err
		}
	}
	for _, platform := range rec.Platforms {
		socialID := newID()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO social_accounts (id, workspace_id, profile_id, platform, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, socialID, rec.WorkspaceID, rec.ID, platform, ts, ts); err != nil {
			return err
		}
		for _, categoryID := range rec.CategoryIDs {
			if _, err := tx.ExecContext(ctx, `
				INSERT OR IGNORE INTO social_account_categories (social_account_id, category_id)
				SELECT ?, id FROM account_categories WHERE id = ? AND workspace_id = ?`,
				socialID, categoryID, rec.WorkspaceID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func newID() string {
	return uuid.NewString()
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (s *Store) ListProfiles(ctx context.Context, workspaceID string) ([]models.AccountProfile, error) {
	return s.queryProfiles(ctx, workspaceID, "", 0, 0)
}

func (s *Store) ListProfilesPage(ctx context.Context, workspaceID string, limit, offset int) ([]models.AccountProfile, int, error) {
	var total int
	if err := s.Read.GetContext(ctx, &total, `SELECT COUNT(*) FROM account_profiles WHERE workspace_id = ?`, workspaceID); err != nil {
		return nil, 0, err
	}
	profiles, err := s.queryProfiles(ctx, workspaceID, "", limit, offset)
	return profiles, total, err
}

func (s *Store) GetProfile(ctx context.Context, workspaceID, profileID string) (models.AccountProfile, error) {
	profiles, err := s.queryProfiles(ctx, workspaceID, profileID, 0, 0)
	if err != nil {
		return models.AccountProfile{}, err
	}
	if len(profiles) == 0 {
		return models.AccountProfile{}, ErrNotFound
	}
	return profiles[0], nil
}

func (s *Store) queryProfiles(ctx context.Context, workspaceID, profileID string, limit, offset int) ([]models.AccountProfile, error) {
	query := `
		SELECT id, name, login_identifier, login_method, account_notes,
		       archived_at IS NOT NULL,
		       COALESCE(avatar_media_id, ''),
		       COALESCE(default_upload_interval_unit, ''), COALESCE(default_upload_interval_value, 0),
		       password_ciphertext IS NOT NULL,
		       credential_notes_ciphertext IS NOT NULL
		FROM account_profiles WHERE workspace_id = ?`
	args := []any{workspaceID}
	if profileID != "" {
		query += " AND id = ?"
		args = append(args, profileID)
	}
	query += " ORDER BY archived_at IS NOT NULL, name"
	if limit > 0 {
		query += " LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	}
	rows, err := s.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	profiles := make([]models.AccountProfile, 0)
	for rows.Next() {
		var p models.AccountProfile
		var archived, hasPassword, hasNotes int
		var avatarID string
		if err := rows.Scan(&p.ID, &p.Name, &p.LoginIdentifier, &p.LoginMethod, &p.AccountNotes,
			&archived, &avatarID, &p.DefaultUploadIntervalUnit, &p.DefaultUploadIntervalValue,
			&hasPassword, &hasNotes); err != nil {
			return nil, err
		}
		p.Archived = archived == 1
		if avatarID != "" {
			p.AvatarURL = "/api/v1/media/" + avatarID
		}
		p.HasPassword = hasPassword == 1
		p.HasCredentialNotes = hasNotes == 1
		p.SocialAccounts = make([]models.SocialAccount, 0)
		profiles = append(profiles, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range profiles {
		categories, err := s.categoriesForProfile(ctx, profiles[i].ID)
		if err != nil {
			return nil, err
		}
		profiles[i].Categories = categories
		socials, err := s.socialAccountsForProfile(ctx, profiles[i].ID)
		if err != nil {
			return nil, err
		}
		profiles[i].SocialAccounts = socials
	}
	return profiles, nil
}

func (s *Store) categoriesForProfile(ctx context.Context, profileID string) ([]models.AccountCategory, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT c.id, c.name, c.archived_at IS NOT NULL
		FROM account_categories c
		JOIN account_profile_categories apc ON apc.category_id = c.id
		WHERE apc.profile_id = ? ORDER BY c.name`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	categories := make([]models.AccountCategory, 0)
	for rows.Next() {
		var c models.AccountCategory
		var archived int
		if err := rows.Scan(&c.ID, &c.Name, &archived); err != nil {
			return nil, err
		}
		c.Archived = archived == 1
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (s *Store) socialAccountsForProfile(ctx context.Context, profileID string) ([]models.SocialAccount, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, profile_id, platform, handle, display_name, platform_status,
		       archived_at IS NOT NULL,
		       COALESCE(avatar_media_id, ''),
		       COALESCE(upload_interval_unit, ''), COALESCE(upload_interval_value, 0),
		       categories_overridden,
		       CASE WHEN override_login_method IS NOT NULL OR override_login_identifier IS NOT NULL
		                  OR override_password_ciphertext IS NOT NULL OR override_credential_notes_ciphertext IS NOT NULL
		            THEN 1 ELSE 0 END,
		       COALESCE(override_login_method, ''), COALESCE(override_login_identifier, '')
		FROM social_accounts WHERE profile_id = ? ORDER BY archived_at IS NOT NULL, platform`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	socials := make([]models.SocialAccount, 0)
	for rows.Next() {
		var a models.SocialAccount
		var archived, categoriesOverridden, hasOverride int
		var avatarID string
		if err := rows.Scan(&a.ID, &a.ProfileID, &a.Platform, &a.Handle, &a.DisplayName,
			&a.PlatformStatus, &archived, &avatarID, &a.UploadIntervalUnit, &a.UploadIntervalValue,
			&categoriesOverridden, &hasOverride, &a.OverrideLoginMethod, &a.OverrideLoginIdentifier); err != nil {
			return nil, err
		}
		a.Archived = archived == 1
		if avatarID != "" {
			a.AvatarURL = "/api/v1/media/" + avatarID
		}
		a.CategoriesOverridden = categoriesOverridden == 1
		a.HasOverride = hasOverride == 1
		a.Categories = make([]models.AccountCategory, 0)
		socials = append(socials, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range socials {
		cats, err := s.categoriesForSocialAccount(ctx, socials[i].ID)
		if err != nil {
			return nil, err
		}
		socials[i].Categories = cats
	}
	return socials, nil
}

func (s *Store) categoriesForSocialAccount(ctx context.Context, socialID string) ([]models.AccountCategory, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT c.id, c.name, c.archived_at IS NOT NULL
		FROM account_categories c
		JOIN social_account_categories sac ON sac.category_id = c.id
		WHERE sac.social_account_id = ? ORDER BY c.name`, socialID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	categories := make([]models.AccountCategory, 0)
	for rows.Next() {
		var c models.AccountCategory
		var archived int
		if err := rows.Scan(&c.ID, &c.Name, &archived); err != nil {
			return nil, err
		}
		c.Archived = archived == 1
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (s *Store) ProfileCredentialsByID(ctx context.Context, workspaceID, profileID string) (models.ProfileCredentials, error) {
	var rec models.ProfileCredentials
	err := s.Read.QueryRowContext(ctx, `
		SELECT login_method, login_identifier,
		       COALESCE(password_ciphertext, ''), COALESCE(credential_notes_ciphertext, '')
		FROM account_profiles WHERE id = ? AND workspace_id = ?`, profileID, workspaceID).
		Scan(&rec.LoginMethod, &rec.LoginIdentifier, &rec.PasswordCiphertext, &rec.CredentialNotesCiphertext)
	if errors.Is(err, sql.ErrNoRows) {
		return rec, ErrNotFound
	}
	return rec, err
}

func (s *Store) DeleteAccountProfile(ctx context.Context, workspaceID, profileID string) (deletion.Outcome, error) {
	return s.deleteOrArchive(ctx, workspaceID, profileID, deleteSpec{
		table:      "account_profiles",
		archivable: true,
		referenced: func(ctx context.Context, tx *sqlx.Tx) (bool, error) {
			return existsTx(ctx, tx, `
				SELECT EXISTS (SELECT 1 FROM social_accounts WHERE profile_id = ?)`, profileID)
		},
	}, time.Now())
}

func (s *Store) UpdateProfile(ctx context.Context, workspaceID, profileID, name, loginIdentifier, loginMethod, passwordCipher, notesCipher, accountNotes string, archived bool, defaultIntervalUnit string, defaultIntervalValue int, categoryIDs []string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	var archivedAt any
	if archived {
		archivedAt = ts
	}
	var defaultUnit any
	var defaultValue any
	if defaultIntervalUnit != "" {
		defaultUnit = defaultIntervalUnit
		defaultValue = defaultIntervalValue
	}
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `
		UPDATE account_profiles
		SET name = ?, login_identifier = ?, login_method = ?, password_ciphertext = ?,
		    credential_notes_ciphertext = ?, account_notes = ?, archived_at = ?,
		    default_upload_interval_unit = ?, default_upload_interval_value = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`,
		name, loginIdentifier, loginMethod, nullableString(passwordCipher), nullableString(notesCipher),
		accountNotes, archivedAt, defaultUnit, defaultValue, ts, profileID, workspaceID)
	if err != nil {
		return err
	}
	if err := requireOneRow(result); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM account_profile_categories WHERE profile_id = ?`, profileID); err != nil {
		return err
	}
	for _, categoryID := range uniqueStrings(categoryIDs) {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO account_profile_categories (profile_id, category_id)
			SELECT ?, id FROM account_categories WHERE id = ? AND workspace_id = ?`,
			profileID, categoryID, workspaceID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM social_account_categories
		WHERE social_account_id IN (
			SELECT id FROM social_accounts WHERE profile_id = ? AND categories_overridden = 0
		)`, profileID); err != nil {
		return err
	}
	for _, categoryID := range uniqueStrings(categoryIDs) {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO social_account_categories (social_account_id, category_id)
			SELECT sa.id, ? FROM social_accounts sa
			WHERE sa.profile_id = ? AND sa.categories_overridden = 0`, categoryID, profileID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) SetProfileAvatar(ctx context.Context, workspaceID, profileID, mediaID string, now time.Time) error {
	result, err := s.Write.ExecContext(ctx, `
		UPDATE account_profiles SET avatar_media_id = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`, nullableString(mediaID), now.UTC().Format(time.RFC3339Nano), profileID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) SetSocialAccountAvatar(ctx context.Context, workspaceID, accountID, mediaID string, now time.Time) error {
	result, err := s.Write.ExecContext(ctx, `
		UPDATE social_accounts SET avatar_media_id = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`, nullableString(mediaID), now.UTC().Format(time.RFC3339Nano), accountID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) MediaAssetExists(ctx context.Context, workspaceID, mediaID string) (bool, error) {
	var exists int
	err := s.Read.GetContext(ctx, &exists, `
		SELECT EXISTS (SELECT 1 FROM media_assets WHERE id = ? AND workspace_id = ?)`, mediaID, workspaceID)
	return exists == 1, err
}

func (s *Store) GetSocialAccountRecord(ctx context.Context, workspaceID, accountID string) (models.SocialAccountRecord, error) {
	var rec models.SocialAccountRecord
	err := s.Read.QueryRowContext(ctx, `
		SELECT id, workspace_id, profile_id, platform, handle, display_name, platform_status,
		       archived_at IS NOT NULL,
		       COALESCE(upload_interval_unit, ''), COALESCE(upload_interval_value, 0),
		       categories_overridden,
		       COALESCE(override_login_method, ''), COALESCE(override_login_identifier, ''),
		       COALESCE(override_password_ciphertext, ''), COALESCE(override_credential_notes_ciphertext, '')
		FROM social_accounts WHERE id = ? AND workspace_id = ?`, accountID, workspaceID).
		Scan(&rec.ID, &rec.WorkspaceID, &rec.ProfileID, &rec.Platform, &rec.Handle, &rec.DisplayName,
			&rec.PlatformStatus, &rec.Archived, &rec.UploadIntervalUnit, &rec.UploadIntervalValue,
			&rec.CategoriesOverridden, &rec.OverrideLoginMethod, &rec.OverrideLoginIdentifier,
			&rec.OverridePasswordCiphertext, &rec.OverrideNotesCiphertext)
	if errors.Is(err, sql.ErrNoRows) {
		return rec, ErrNotFound
	}
	return rec, err
}

func (s *Store) UpdateSocialAccount(ctx context.Context, workspaceID, accountID, handle, displayName, platformStatus string, archived bool, intervalUnit string, intervalValue int, categoryIDs []string, categoriesOverridden bool, now time.Time) error {
	return s.updateSocialAccount(ctx, workspaceID, accountID, handle, displayName, platformStatus, archived, intervalUnit, intervalValue, categoryIDs, categoriesOverridden, nil, now)
}

func (s *Store) DeleteSocialAccount(ctx context.Context, workspaceID, accountID string) (deletion.Outcome, error) {
	return s.deleteOrArchive(ctx, workspaceID, accountID, deleteSpec{
		table:      "social_accounts",
		archivable: true,
		referenced: func(ctx context.Context, tx *sqlx.Tx) (bool, error) {
			return existsTx(ctx, tx, `
				SELECT EXISTS (
					SELECT 1 FROM distributions WHERE social_account_id = ?
					UNION ALL
					SELECT 1 FROM moderation_cases WHERE social_account_id = ?
					UNION ALL
					SELECT 1 FROM moderation_targets WHERE target_type = 'account' AND entity_id = ?
				)`, accountID, accountID, accountID)
		},
	}, time.Now())
}

func (s *Store) SetCredentialOverride(ctx context.Context, workspaceID, accountID, method, loginID, passwordCipher, notesCipher string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	result, err := s.Write.ExecContext(ctx, `
		UPDATE social_accounts
		SET override_login_method = ?, override_login_identifier = ?,
		    override_password_ciphertext = ?, override_credential_notes_ciphertext = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`,
		nullableString(method), nullableString(loginID), nullableString(passwordCipher),
		nullableString(notesCipher), ts, accountID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) ClearCredentialOverride(ctx context.Context, workspaceID, accountID string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	result, err := s.Write.ExecContext(ctx, `
		UPDATE social_accounts
		SET override_login_method = NULL, override_login_identifier = NULL,
		    override_password_ciphertext = NULL, override_credential_notes_ciphertext = NULL,
		    updated_at = ?
		WHERE id = ? AND workspace_id = ?`, ts, accountID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) ListGroups(ctx context.Context, workspaceID string) ([]models.AccountGroup, error) {
	return s.queryGroups(ctx, workspaceID, 0, 0)
}

func (s *Store) ListGroupsPage(ctx context.Context, workspaceID string, limit, offset int) ([]models.AccountGroup, int, error) {
	var total int
	if err := s.Read.GetContext(ctx, &total, `SELECT COUNT(*) FROM account_groups WHERE workspace_id = ?`, workspaceID); err != nil {
		return nil, 0, err
	}
	groups, err := s.queryGroups(ctx, workspaceID, limit, offset)
	return groups, total, err
}

func (s *Store) queryGroups(ctx context.Context, workspaceID string, limit, offset int) ([]models.AccountGroup, error) {
	query := `
		SELECT id, name, archived_at IS NOT NULL FROM account_groups
		WHERE workspace_id = ? ORDER BY archived_at IS NOT NULL, name`
	args := []any{workspaceID}
	if limit > 0 {
		query += " LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	}
	rows, err := s.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := make([]models.AccountGroup, 0)
	for rows.Next() {
		var g models.AccountGroup
		var archived int
		if err := rows.Scan(&g.ID, &g.Name, &archived); err != nil {
			return nil, err
		}
		g.Archived = archived == 1
		g.AccountIDs = make([]string, 0)
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range groups {
		memberRows, err := s.Read.QueryContext(ctx, `
			SELECT account_id FROM account_group_members WHERE group_id = ? ORDER BY account_id`, groups[i].ID)
		if err != nil {
			return nil, err
		}
		for memberRows.Next() {
			var id string
			if err := memberRows.Scan(&id); err != nil {
				_ = memberRows.Close()
				return nil, err
			}
			groups[i].AccountIDs = append(groups[i].AccountIDs, id)
		}
		if err := memberRows.Err(); err != nil {
			_ = memberRows.Close()
			return nil, err
		}
		_ = memberRows.Close()
	}
	return groups, nil
}

func (s *Store) GetGroup(ctx context.Context, workspaceID, groupID string) (models.AccountGroup, error) {
	groups, err := s.ListGroups(ctx, workspaceID)
	if err != nil {
		return models.AccountGroup{}, err
	}
	for _, g := range groups {
		if g.ID == groupID {
			return g, nil
		}
	}
	return models.AccountGroup{}, ErrNotFound
}

func (s *Store) CreateGroup(ctx context.Context, workspaceID, id, name string, accountIDs []string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO account_groups (id, workspace_id, name, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`, id, workspaceID, name, ts, ts); err != nil {
		return err
	}
	for _, accountID := range uniqueStrings(accountIDs) {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO account_group_members (group_id, account_id)
			SELECT ?, id FROM social_accounts WHERE id = ? AND workspace_id = ?`,
			id, accountID, workspaceID)
		if err != nil {
			return err
		}
		if err := requireOneRow(result); err != nil {
			return fmt.Errorf("account %s not found", accountID)
		}
	}
	return tx.Commit()
}

func (s *Store) UpdateGroup(ctx context.Context, workspaceID, groupID, name string, archived bool, accountIDs []string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	var archivedAt any
	if archived {
		archivedAt = ts
	}
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `
		UPDATE account_groups SET name = ?, archived_at = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`, name, archivedAt, ts, groupID, workspaceID)
	if err != nil {
		return err
	}
	if err := requireOneRow(result); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM account_group_members WHERE group_id = ?`, groupID); err != nil {
		return err
	}
	for _, accountID := range uniqueStrings(accountIDs) {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO account_group_members (group_id, account_id)
			SELECT ?, id FROM social_accounts WHERE id = ? AND workspace_id = ?`,
			groupID, accountID, workspaceID)
		if err != nil {
			return err
		}
		if err := requireOneRow(result); err != nil {
			return fmt.Errorf("account %s not found", accountID)
		}
	}
	return tx.Commit()
}

func (s *Store) DeleteGroup(ctx context.Context, workspaceID, groupID string) error {
	result, err := s.Write.ExecContext(ctx, `DELETE FROM account_groups WHERE id = ? AND workspace_id = ?`, groupID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
