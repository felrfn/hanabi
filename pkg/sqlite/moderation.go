package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/felrfn/hanabi/pkg/deletion"
	"github.com/felrfn/hanabi/pkg/models"
)

var DefaultModerationReasons = []string{
	"copyright",
	"community guidelines",
	"spam",
	"misleading",
	"sensitive",
	"account issue",
	"unknown",
	"other",
}

func seedModerationReasonsTx(ctx context.Context, exec sqlxExecer, workspaceID, ts string) error {
	for _, name := range DefaultModerationReasons {
		if _, err := exec.ExecContext(ctx, `
			INSERT OR IGNORE INTO moderation_reason_categories
			(id, workspace_id, name, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)`, uuid.NewString(), workspaceID, name, ts, ts); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CreateModerationCase(ctx context.Context, rec ModerationCaseRecord) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := rec.CreatedAt
	if now.IsZero() {
		now = time.Now()
	}
	if err := createModerationCaseTx(ctx, tx, rec, now.UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit()
}

type ModerationTargetRecord struct {
	ID           string
	TargetType   string
	EntityID     string
	SnapshotJSON string
}

type ModerationCaseRecord struct {
	ID               string
	WorkspaceID      string
	CaseType         string
	Status           string
	ReasonCategoryID string
	Notes            string
	DetectedAt       string
	EvidenceURL      string
	EvidenceNote     string
	DistributionID   string
	SocialAccountID  string
	Targets          []ModerationTargetRecord
	CreatedAt        time.Time
}

func createModerationCaseTx(ctx context.Context, exec sqlxExecer, rec ModerationCaseRecord, ts string) error {
	status := rec.Status
	if status == "" {
		status = "open"
	}
	if _, err := exec.ExecContext(ctx, `
		INSERT INTO moderation_cases
		(id, workspace_id, case_type, status, reason_category_id, notes, detected_at,
		 evidence_url, evidence_note, distribution_id, social_account_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.WorkspaceID, rec.CaseType, status, rec.ReasonCategoryID, rec.Notes,
		rec.DetectedAt, rec.EvidenceURL, rec.EvidenceNote,
		nullableString(rec.DistributionID), nullableString(rec.SocialAccountID), ts, ts); err != nil {
		return err
	}
	for _, target := range rec.Targets {
		if _, err := exec.ExecContext(ctx, `
			INSERT INTO moderation_targets
			(id, case_id, target_type, entity_id, snapshot_json, created_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			target.ID, rec.ID, target.TargetType, target.EntityID, target.SnapshotJSON, ts); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListModerationCategories(ctx context.Context, workspaceID string) ([]models.ModerationReasonCategory, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, name, archived_at IS NOT NULL
		FROM moderation_reason_categories
		WHERE workspace_id = ? ORDER BY archived_at IS NOT NULL, name`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.ModerationReasonCategory, 0)
	for rows.Next() {
		var item models.ModerationReasonCategory
		var archived int
		if err := rows.Scan(&item.ID, &item.Name, &archived); err != nil {
			return nil, err
		}
		item.Archived = archived == 1
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) GetModerationCategory(ctx context.Context, workspaceID, id string) (models.ModerationReasonCategory, error) {
	var item models.ModerationReasonCategory
	var archived int
	err := s.Read.QueryRowContext(ctx, `
		SELECT id, name, archived_at IS NOT NULL
		FROM moderation_reason_categories WHERE id = ? AND workspace_id = ?`, id, workspaceID).
		Scan(&item.ID, &item.Name, &archived)
	if errors.Is(err, sql.ErrNoRows) {
		return item, ErrNotFound
	}
	if err != nil {
		return item, err
	}
	item.Archived = archived == 1
	return item, nil
}

func (s *Store) CreateModerationCategory(ctx context.Context, workspaceID, id, name string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	_, err := s.Write.ExecContext(ctx, `
		INSERT INTO moderation_reason_categories
		(id, workspace_id, name, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`, id, workspaceID, name, ts, ts)
	return err
}

func (s *Store) UpdateModerationCategory(ctx context.Context, workspaceID, id, name string, archived bool, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	var archivedAt any
	if archived {
		archivedAt = ts
	}
	result, err := s.Write.ExecContext(ctx, `
		UPDATE moderation_reason_categories SET name = ?, archived_at = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`, name, archivedAt, ts, id, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) DeleteModerationCategory(ctx context.Context, workspaceID, id string) (deletion.Outcome, error) {
	return s.deleteOrArchive(ctx, workspaceID, id, deleteSpec{
		table:      "moderation_reason_categories",
		archivable: true,
		referenced: func(ctx context.Context, tx *sqlx.Tx) (bool, error) {
			return existsTx(ctx, tx, `
				SELECT EXISTS (SELECT 1 FROM moderation_cases WHERE reason_category_id = ?)`, id)
		},
	}, time.Now())
}

type ModerationFilter struct {
	CaseID           string
	Status           string
	CaseType         string
	TargetType       string
	ReasonCategoryID string
	Platform         string
	AccountID        string
	DistributionID   string
	From             string
	To               string
	Query            string
	Limit            int
	Offset           int
}

const moderationCaseFrom = `
	FROM moderation_cases c
	JOIN moderation_reason_categories rc ON rc.id = c.reason_category_id
	LEFT JOIN distributions d ON d.id = c.distribution_id
	LEFT JOIN contents ct ON ct.id = d.content_id
	LEFT JOIN content_variants v ON v.id = d.variant_id
	LEFT JOIN social_accounts sa ON sa.id = COALESCE(c.social_account_id, d.social_account_id)`

const moderationCaseSelect = `
	SELECT c.id, c.case_type, c.status, c.reason_category_id, rc.name, c.notes,
	       c.detected_at, c.evidence_url, c.evidence_note,
	       COALESCE(c.distribution_id, ''), COALESCE(c.social_account_id, ''),
	       COALESCE(d.content_id, ''), COALESCE(ct.title, ''),
	       COALESCE(sa.platform, v.platform, ''), COALESCE(sa.handle, ''),
	       COALESCE(sa.display_name, ''), COALESCE(c.resolved_at, ''),
	       c.created_at, c.updated_at` + moderationCaseFrom

func moderationCaseWhere(workspaceID string, filter ModerationFilter) (string, []any) {
	where := ` WHERE c.workspace_id = ?`
	args := []any{workspaceID}
	add := func(clause string, values ...any) {
		where += " AND " + clause
		args = append(args, values...)
	}
	if filter.CaseID != "" {
		add("c.id = ?", filter.CaseID)
	}
	if filter.Status != "" {
		add("c.status = ?", filter.Status)
	}
	if filter.CaseType != "" {
		add("c.case_type = ?", filter.CaseType)
	}
	if filter.ReasonCategoryID != "" {
		add("c.reason_category_id = ?", filter.ReasonCategoryID)
	}
	if filter.TargetType != "" {
		add("EXISTS (SELECT 1 FROM moderation_targets mt WHERE mt.case_id = c.id AND mt.target_type = ?)", filter.TargetType)
	}
	if filter.Platform != "" {
		add("COALESCE(sa.platform, v.platform, '') = ?", filter.Platform)
	}
	if filter.AccountID != "" {
		add("COALESCE(c.social_account_id, d.social_account_id, '') = ?", filter.AccountID)
	}
	if filter.DistributionID != "" {
		add(`(c.distribution_id = ? OR EXISTS (
			SELECT 1 FROM moderation_case_distributions mcd
			WHERE mcd.case_id = c.id AND mcd.distribution_id = ?))`, filter.DistributionID, filter.DistributionID)
	}
	if filter.From != "" {
		add("c.detected_at >= ?", filter.From)
	}
	if filter.To != "" {
		add("c.detected_at <= ?", filter.To)
	}
	if filter.Query != "" {
		like := "%" + strings.ToLower(filter.Query) + "%"
		add(`(LOWER(c.notes) LIKE ? OR LOWER(rc.name) LIKE ? OR LOWER(COALESCE(ct.title, '')) LIKE ?
			OR LOWER(COALESCE(sa.handle, '')) LIKE ? OR LOWER(COALESCE(sa.display_name, '')) LIKE ?)`,
			like, like, like, like, like)
	}
	return where, args
}

func (s *Store) CountModerationCases(ctx context.Context, workspaceID string, filter ModerationFilter) (int, error) {
	where, args := moderationCaseWhere(workspaceID, filter)
	var total int
	err := s.Read.GetContext(ctx, &total, `SELECT COUNT(*)`+moderationCaseFrom+where, args...)
	return total, err
}

func (s *Store) ListModerationCases(ctx context.Context, workspaceID string, filter ModerationFilter) ([]models.ModerationCase, error) {
	where, args := moderationCaseWhere(workspaceID, filter)
	query := moderationCaseSelect + where + ` ORDER BY CASE c.status WHEN 'open' THEN 0 WHEN 'resolved' THEN 1 ELSE 2 END,
		c.detected_at DESC, c.created_at DESC`
	if filter.Limit > 0 {
		query += ` LIMIT ? OFFSET ?`
		args = append(args, filter.Limit, filter.Offset)
	}
	rows, err := s.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.ModerationCase, 0)
	for rows.Next() {
		var item models.ModerationCase
		if err := rows.Scan(
			&item.ID, &item.CaseType, &item.Status, &item.ReasonCategoryID, &item.ReasonName,
			&item.Notes, &item.DetectedAt, &item.EvidenceURL, &item.EvidenceNote,
			&item.DistributionID, &item.SocialAccountID, &item.ContentID, &item.ContentTitle,
			&item.Platform, &item.AccountHandle, &item.AccountName, &item.ResolvedAt,
			&item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := s.hydrateModerationCase(ctx, workspaceID, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Store) GetModerationCase(ctx context.Context, workspaceID, caseID string) (models.ModerationCase, error) {
	cases, err := s.ListModerationCases(ctx, workspaceID, ModerationFilter{CaseID: caseID})
	if err != nil {
		return models.ModerationCase{}, err
	}
	if len(cases) == 0 {
		return models.ModerationCase{}, ErrNotFound
	}
	return cases[0], nil
}

func (s *Store) hydrateModerationCase(ctx context.Context, workspaceID string, item *models.ModerationCase) error {
	targets, err := s.moderationTargets(ctx, item.ID)
	if err != nil {
		return err
	}
	item.Targets = targets
	item.Replacements = make([]models.ModerationReplacement, 0)
	item.CommentReplacements = make([]models.Comment, 0)
	if item.DistributionID != "" {
		replacements, err := s.ModerationReplacementsForDistribution(ctx, workspaceID, item.DistributionID)
		if err != nil {
			return err
		}
		item.Replacements = replacements
		comments, err := s.ListComments(ctx, workspaceID, item.DistributionID)
		if err != nil {
			return err
		}
		oldCommentIDs := s.moderationCommentTargetIDs(ctx, item.ID)
		for _, comment := range comments {
			if comment.ReplacesCommentID != "" && oldCommentIDs[comment.ReplacesCommentID] {
				item.CommentReplacements = append(item.CommentReplacements, comment)
			}
		}
	}
	item.AffectedDistributions = make([]models.Distribution, 0)
	if item.CaseType == "account_banned" && item.SocialAccountID != "" {
		affected, err := s.PublishedDistributionsByAccount(ctx, workspaceID, item.SocialAccountID)
		if err != nil {
			return err
		}
		item.AffectedDistributions = affected
	}
	linked, err := s.LinkedDistributionsForCase(ctx, workspaceID, item.ID)
	if err != nil {
		return err
	}
	seenDistribution := map[string]bool{}
	for _, distribution := range item.AffectedDistributions {
		seenDistribution[distribution.ID] = true
	}
	for _, distribution := range linked {
		if !seenDistribution[distribution.ID] {
			item.AffectedDistributions = append(item.AffectedDistributions, distribution)
		}
	}
	if len(item.AffectedDistributions) == 0 {
		item.AffectedDistributions = nil
	}
	item.HasReplacement = len(item.Replacements) > 0 || len(item.CommentReplacements) > 0
	return nil
}

func (s *Store) moderationCommentTargetIDs(ctx context.Context, caseID string) map[string]bool {
	out := map[string]bool{}
	rows, err := s.Read.QueryContext(ctx, `
		SELECT CASE WHEN mt.target_type = 'comment' THEN mt.entity_id ELSE lu.comment_id END
		FROM moderation_targets mt
		LEFT JOIN link_usages lu ON mt.target_type = 'link_usage' AND lu.id = mt.entity_id
		WHERE mt.case_id = ? AND mt.target_type IN ('comment', 'link_usage')`, caseID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id sql.NullString
		if err := rows.Scan(&id); err == nil && id.Valid && id.String != "" {
			out[id.String] = true
		}
	}
	return out
}

func (s *Store) moderationTargets(ctx context.Context, caseID string) ([]models.ModerationTarget, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, case_id, target_type, entity_id, snapshot_json, created_at
		FROM moderation_targets WHERE case_id = ? ORDER BY created_at, id`, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.ModerationTarget, 0)
	for rows.Next() {
		var item models.ModerationTarget
		var snapshot string
		if err := rows.Scan(&item.ID, &item.CaseID, &item.TargetType, &item.EntityID, &snapshot, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.Snapshot = json.RawMessage(snapshot)
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) ModerationReplacementsForDistribution(ctx context.Context, workspaceID, distributionID string) ([]models.ModerationReplacement, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT d.id, d.status, v.platform, sa.handle, sa.display_name,
		       COALESCE(d.planned_date, ''), d.created_at
		FROM distributions d
		JOIN content_variants v ON v.id = d.variant_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		WHERE d.workspace_id = ? AND d.replaces_distribution_id = ?
		ORDER BY d.created_at DESC`, workspaceID, distributionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.ModerationReplacement, 0)
	for rows.Next() {
		var item models.ModerationReplacement
		if err := rows.Scan(&item.ID, &item.Status, &item.Platform, &item.AccountHandle,
			&item.AccountName, &item.PlannedDate, &item.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) PublishedDistributionsByAccount(ctx context.Context, workspaceID, accountID string) ([]models.Distribution, error) {
	distributions, err := s.contentDistributions(ctx, workspaceID, "")
	if err != nil {
		return nil, err
	}
	out := make([]models.Distribution, 0)
	for _, distribution := range distributions {
		if distribution.SocialAccountID == accountID && distribution.Status == "published" {
			out = append(out, distribution)
		}
	}
	return out, nil
}

func (s *Store) LinkedDistributionsForCase(ctx context.Context, workspaceID, caseID string) ([]models.Distribution, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT distribution_id FROM moderation_case_distributions
		WHERE case_id = ? ORDER BY created_at`, caseID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()
	out := make([]models.Distribution, 0, len(ids))
	for _, id := range ids {
		distribution, err := s.GetDistribution(ctx, workspaceID, id)
		if err == nil {
			out = append(out, distribution)
		}
	}
	return out, nil
}

func (s *Store) LinkModerationCaseDistribution(ctx context.Context, workspaceID, caseID, distributionID string, now time.Time) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var caseCount int
	if err := tx.GetContext(ctx, &caseCount, `
		SELECT COUNT(*) FROM moderation_cases WHERE id = ? AND workspace_id = ?`, caseID, workspaceID); err != nil {
		return err
	}
	if caseCount == 0 {
		return ErrNotFound
	}
	var distCount int
	if err := tx.GetContext(ctx, &distCount, `
		SELECT COUNT(*) FROM distributions WHERE id = ? AND workspace_id = ?`, distributionID, workspaceID); err != nil {
		return err
	}
	if distCount == 0 {
		return ErrNotFound
	}
	ts := now.UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO moderation_case_distributions (case_id, distribution_id, created_at)
		VALUES (?, ?, ?)`, caseID, distributionID, ts); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE moderation_cases SET updated_at = ? WHERE id = ? AND workspace_id = ?`,
		ts, caseID, workspaceID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpdateModerationCaseStatus(ctx context.Context, workspaceID, caseID, status string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	var resolvedAt any
	if status == "resolved" {
		resolvedAt = ts
	}
	result, err := s.Write.ExecContext(ctx, `
		UPDATE moderation_cases SET status = ?, resolved_at = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`, status, resolvedAt, ts, caseID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) ResolveModerationCasesForDistribution(ctx context.Context, workspaceID, actor, distributionID string, now time.Time) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ts := now.UTC().Format(time.RFC3339Nano)
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM moderation_cases
		WHERE workspace_id = ? AND status = 'open' AND distribution_id = ?`, workspaceID, distributionID)
	if err != nil {
		return err
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	_ = rows.Close()
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `
			UPDATE moderation_cases SET status = 'resolved', resolved_at = ?, updated_at = ?
			WHERE id = ? AND workspace_id = ?`, ts, ts, id, workspaceID); err != nil {
			return err
		}
		if err := logActivityTx(ctx, tx, workspaceID, actor, "moderation_case.resolved", "moderation_case", id,
			map[string]any{"automatic": true, "distribution_id": distributionID}, ts); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ResolveModerationCasesForComment(ctx context.Context, workspaceID, actor, oldCommentID string, now time.Time) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ts := now.UTC().Format(time.RFC3339Nano)
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT c.id FROM moderation_cases c
		JOIN moderation_targets mt ON mt.case_id = c.id
		LEFT JOIN link_usages lu ON mt.target_type = 'link_usage' AND lu.id = mt.entity_id
		WHERE c.workspace_id = ? AND c.status = 'open'
		  AND ((mt.target_type = 'comment' AND mt.entity_id = ?)
		    OR (mt.target_type = 'link_usage' AND lu.comment_id = ?))`,
		workspaceID, oldCommentID, oldCommentID)
	if err != nil {
		return err
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	_ = rows.Close()
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `
			UPDATE moderation_cases SET status = 'resolved', resolved_at = ?, updated_at = ?
			WHERE id = ? AND workspace_id = ?`, ts, ts, id, workspaceID); err != nil {
			return err
		}
		if err := logActivityTx(ctx, tx, workspaceID, actor, "moderation_case.resolved", "moderation_case", id,
			map[string]any{"automatic": true, "comment_id": oldCommentID}, ts); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) GetLinkUsage(ctx context.Context, workspaceID, usageID string) (models.LinkUsage, error) {
	var usage models.LinkUsage
	err := s.Read.QueryRowContext(ctx, `
		SELECT lu.id, lu.comment_id, lu.link_id, l.name, l.url, lu.status, c.distribution_id
		FROM link_usages lu
		JOIN comments c ON c.id = lu.comment_id
		JOIN links l ON l.id = lu.link_id
		WHERE lu.id = ? AND c.workspace_id = ?`, usageID, workspaceID).
		Scan(&usage.ID, &usage.CommentID, &usage.LinkID, &usage.Name, &usage.URL, &usage.Status, &usage.DistributionID)
	if errors.Is(err, sql.ErrNoRows) {
		return usage, ErrNotFound
	}
	return usage, err
}

func (s *Store) UpdateSocialAccountWithModeration(ctx context.Context, workspaceID, accountID, handle, displayName, platformStatus string, archived bool, intervalUnit string, intervalValue int, categoryIDs []string, categoriesOverridden bool, moderation *ModerationCaseRecord, now time.Time) error {
	return s.updateSocialAccount(ctx, workspaceID, accountID, handle, displayName, platformStatus, archived, intervalUnit, intervalValue, categoryIDs, categoriesOverridden, moderation, now)
}

func (s *Store) updateSocialAccount(ctx context.Context, workspaceID, accountID, handle, displayName, platformStatus string, archived bool, intervalUnit string, intervalValue int, categoryIDs []string, categoriesOverridden bool, moderation *ModerationCaseRecord, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	var archivedAt any
	if archived {
		archivedAt = ts
	}
	var unit any
	var value any
	if intervalUnit != "" {
		unit = intervalUnit
		value = intervalValue
	}
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `
		UPDATE social_accounts
		SET handle = ?, display_name = ?, platform_status = ?, archived_at = ?,
		    upload_interval_unit = ?, upload_interval_value = ?, categories_overridden = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`,
		handle, displayName, platformStatus, archivedAt, unit, value, boolInt(categoriesOverridden), ts, accountID, workspaceID)
	if err != nil {
		return err
	}
	if err := requireOneRow(result); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM social_account_categories WHERE social_account_id = ?`, accountID); err != nil {
		return err
	}
	for _, categoryID := range uniqueStrings(categoryIDs) {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO social_account_categories (social_account_id, category_id)
			SELECT ?, id FROM account_categories WHERE id = ? AND workspace_id = ?`,
			accountID, categoryID, workspaceID); err != nil {
			return err
		}
	}
	if moderation != nil {
		if err := createModerationCaseTx(ctx, tx, *moderation, ts); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type CommentCopyRecord struct {
	ID       string
	Body     string
	MediaIDs []string
	LinkIDs  []string
}

type ReplacementDistributionRecord struct {
	ID                     string
	WorkspaceID            string
	ContentID              string
	VariantID              string
	NewVariant             *CreateVariantRecord
	SocialAccountID        string
	Status                 string
	PlannedDate            *string
	Caption                string
	MediaIDs               []string
	PublicCode             string
	ReplacesDistributionID string
	Comments               []CommentCopyRecord
	Now                    time.Time
}

func (s *Store) CreateReplacementDistribution(ctx context.Context, rec ReplacementDistributionRecord) error {
	ts := rec.Now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	variantID := rec.VariantID
	if rec.NewVariant != nil {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO content_variants (id, content_id, platform, caption, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			rec.NewVariant.ID, rec.NewVariant.ContentID, rec.NewVariant.Platform,
			rec.NewVariant.Caption, ts, ts); err != nil {
			return err
		}
		if err := replaceListedMediaTx(ctx, tx, "variant_media_items", "variant_id", rec.NewVariant.ID, rec.NewVariant.MediaIDs); err != nil {
			return err
		}
		variantID = rec.NewVariant.ID
	}
	queuePosition := 0
	if rec.Status == "queued" {
		var max sql.NullInt64
		if err := tx.GetContext(ctx, &max, `
			SELECT MAX(queue_position) FROM distributions
			WHERE social_account_id = ? AND status = 'queued'`, rec.SocialAccountID); err != nil {
			return err
		}
		if max.Valid {
			queuePosition = int(max.Int64) + 1
		} else {
			queuePosition = 1
		}
	}
	var planned any
	if rec.PlannedDate != nil {
		planned = *rec.PlannedDate
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO distributions
		(id, workspace_id, content_id, variant_id, social_account_id, status, queue_position,
		 planned_date, caption_override, media_overridden, replaces_distribution_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?)`,
		rec.ID, rec.WorkspaceID, rec.ContentID, variantID, rec.SocialAccountID, rec.Status,
		queuePosition, planned, rec.Caption, rec.ReplacesDistributionID, ts, ts); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO public_refs (code, workspace_id, entity_type, entity_id, created_at)
		VALUES (?, ?, 'distribution', ?, ?)`, rec.PublicCode, rec.WorkspaceID, rec.ID, ts); err != nil {
		return err
	}
	if err := replaceListedMediaTx(ctx, tx, "distribution_media_items", "distribution_id", rec.ID, rec.MediaIDs); err != nil {
		return err
	}
	for index, comment := range rec.Comments {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO comments
			(id, workspace_id, distribution_id, body, position, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 'pending', ?, ?)`,
			comment.ID, rec.WorkspaceID, rec.ID, comment.Body, index+1, ts, ts); err != nil {
			return err
		}
		if err := replaceListedMediaTx(ctx, tx, "comment_media_items", "comment_id", comment.ID, comment.MediaIDs); err != nil {
			return err
		}
		if err := s.syncCommentLinks(ctx, tx, rec.WorkspaceID, comment.ID, comment.LinkIDs, rec.Now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
