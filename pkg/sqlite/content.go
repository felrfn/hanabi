package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/felrfn/hanabi/pkg/deletion"
	"github.com/felrfn/hanabi/pkg/models"
)

type MediaRecord struct {
	ID            string
	WorkspaceID   string
	Kind          string
	RelativePath  string
	ThumbnailPath string
	OriginalName  string
	MimeType      string
	SizeBytes     int64
	CreatedAt     time.Time
	CreatedBy     string
}

func (s *Store) CreateMediaAsset(ctx context.Context, rec MediaRecord) error {
	_, err := s.Write.ExecContext(ctx, `
		INSERT INTO media_assets (id, workspace_id, kind, relative_path, thumbnail_path, original_name, mime_type, size_bytes, created_at, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.WorkspaceID, rec.Kind, rec.RelativePath, rec.ThumbnailPath, rec.OriginalName, rec.MimeType, rec.SizeBytes,
		rec.CreatedAt.UTC().Format(time.RFC3339Nano), rec.CreatedBy)
	return err
}

func (s *Store) GetMediaRecord(ctx context.Context, workspaceID, mediaID string) (MediaRecord, error) {
	var rec MediaRecord
	var created string
	err := s.Read.QueryRowContext(ctx, `
		SELECT id, workspace_id, kind, relative_path, thumbnail_path, original_name, mime_type, size_bytes, created_at, created_by
		FROM media_assets WHERE id = ? AND workspace_id = ?`, mediaID, workspaceID).
		Scan(&rec.ID, &rec.WorkspaceID, &rec.Kind, &rec.RelativePath, &rec.ThumbnailPath, &rec.OriginalName, &rec.MimeType, &rec.SizeBytes, &created, &rec.CreatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return rec, ErrNotFound
	}
	if err != nil {
		return rec, err
	}
	rec.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return rec, nil
}

type ContentRecord struct {
	ID          string
	WorkspaceID string
	Title       string
	Caption     string
	Notes       string
	MediaIDs    []string
	PublicCode  string
	CreatedAt   time.Time
}

func (s *Store) CreateContent(ctx context.Context, rec ContentRecord) error {
	ts := rec.CreatedAt.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO contents (id, workspace_id, title, caption, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, rec.ID, rec.WorkspaceID, rec.Title, rec.Caption, rec.Notes, ts, ts); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO public_refs (code, workspace_id, entity_type, entity_id, created_at)
		VALUES (?, ?, 'content', ?, ?)`, rec.PublicCode, rec.WorkspaceID, rec.ID, ts); err != nil {
		return err
	}
	if err := replaceListedMediaTx(ctx, tx, "content_media_items", "content_id", rec.ID, rec.MediaIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceListedMediaTx(ctx context.Context, tx sqlxExecer, table, ownerCol, ownerID string, mediaIDs []string) error {
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s WHERE %s = ?`, table, ownerCol), ownerID); err != nil {
		return err
	}
	for pos, mediaID := range mediaIDs {
		result, err := tx.ExecContext(ctx, fmt.Sprintf(`
			INSERT INTO %s (id, %s, media_id, position)
			SELECT ?, ?, id, ? FROM media_assets WHERE id = ?`, table, ownerCol), uuid.NewString(), ownerID, pos, mediaID)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("media %s not found", mediaID)
		}
	}
	return nil
}

func (s *Store) GetContent(ctx context.Context, workspaceID, contentID string) (models.Content, error) {
	var content models.Content
	var created, updated string
	err := s.Read.QueryRowContext(ctx, `
		SELECT c.id, c.title, c.caption, c.notes, c.archived_at IS NOT NULL, c.created_at, c.updated_at,
		       COALESCE((SELECT code FROM public_refs WHERE entity_type = 'content' AND entity_id = c.id), '')
		FROM contents c WHERE c.id = ? AND c.workspace_id = ?`, contentID, workspaceID).
		Scan(&content.ID, &content.Title, &content.Caption, &content.Notes, &content.Archived, &created, &updated, &content.PublicCode)
	if errors.Is(err, sql.ErrNoRows) {
		return content, ErrNotFound
	}
	if err != nil {
		return content, err
	}
	content.CreatedAt, content.UpdatedAt = created, updated
	content.Media, err = s.mediaItems(ctx, "content_media_items", "content_id", content.ID)
	if err != nil {
		return content, err
	}
	content.Variants, err = s.contentVariants(ctx, content.ID)
	if err != nil {
		return content, err
	}
	content.Distributions, err = s.contentDistributions(ctx, workspaceID, content.ID)
	if err != nil {
		return content, err
	}
	content.Comments, err = s.contentCommentsForContent(ctx, content.ID)
	if err != nil {
		return content, err
	}
	return content, nil
}

func (s *Store) ListContents(ctx context.Context, workspaceID string) ([]models.Content, error) {
	items, _, err := s.ListContentsPage(ctx, workspaceID, "", 0, 0)
	return items, err
}

func (s *Store) ListArchivedContents(ctx context.Context, workspaceID string) ([]models.Content, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id FROM contents WHERE workspace_id = ? AND archived_at IS NOT NULL
		ORDER BY archived_at DESC, title`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Content, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		item, err := s.GetContent(ctx, workspaceID, id)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) ListContentsPage(ctx context.Context, workspaceID, stage string, limit, offset int) ([]models.Content, int, error) {
	where := ` WHERE workspace_id = ? AND archived_at IS NULL`
	args := []any{workspaceID}
	switch stage {
	case "plan":
		where += ` AND EXISTS (SELECT 1 FROM distributions d WHERE d.content_id = contents.id AND d.stage = 'plan')`
	case "cart":
		where += ` AND EXISTS (SELECT 1 FROM distributions d WHERE d.content_id = contents.id AND d.stage = 'cart')`
	case "posted":
		where += ` AND EXISTS (SELECT 1 FROM distributions d WHERE d.content_id = contents.id AND d.stage = 'posted')
			AND NOT EXISTS (SELECT 1 FROM distributions d WHERE d.content_id = contents.id AND d.stage IN ('plan', 'cart'))`
	}
	var total int
	if err := s.Read.GetContext(ctx, &total, `SELECT COUNT(*) FROM contents`+where, args...); err != nil {
		return nil, 0, err
	}
	order := ` ORDER BY updated_at DESC, title`
	if stage == "plan" || stage == "cart" {
		order = ` ORDER BY
			(SELECT MIN(d.planned_date) FROM distributions d
			 WHERE d.content_id = contents.id AND d.stage IN ('plan', 'cart') AND d.planned_date IS NOT NULL AND d.planned_date != '') IS NULL,
			(SELECT MIN(d.planned_date) FROM distributions d
			 WHERE d.content_id = contents.id AND d.stage IN ('plan', 'cart') AND d.planned_date IS NOT NULL AND d.planned_date != '') ASC,
			updated_at DESC, title`
	}
	query := `SELECT id FROM contents` + where + order
	queryArgs := append([]any{}, args...)
	if limit > 0 {
		query += ` LIMIT ? OFFSET ?`
		queryArgs = append(queryArgs, limit, offset)
	}
	rows, err := s.Read.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return nil, 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, 0, err
	}
	_ = rows.Close()
	out := make([]models.Content, 0, len(ids))
	for _, id := range ids {
		content, err := s.GetContent(ctx, workspaceID, id)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, content)
	}
	return out, total, nil
}

func (s *Store) mediaItems(ctx context.Context, table, ownerCol, ownerID string) ([]models.MediaItem, error) {
	rows, err := s.Read.QueryContext(ctx, fmt.Sprintf(`
		SELECT i.id, m.id, m.kind, m.original_name, m.mime_type, m.size_bytes, m.thumbnail_path
		FROM %s i JOIN media_assets m ON m.id = i.media_id
		WHERE i.%s = ? ORDER BY i.position`, table, ownerCol), ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]models.MediaItem, 0)
	for rows.Next() {
		var item models.MediaItem
		var thumbnailPath string
		if err := rows.Scan(&item.ID, &item.Media.ID, &item.Media.Kind, &item.Media.OriginalName, &item.Media.MimeType, &item.Media.SizeBytes, &thumbnailPath); err != nil {
			return nil, err
		}
		item.Media.URL = "/api/v1/media/" + item.Media.ID
		if thumbnailPath != "" {
			item.Media.ThumbnailURL = "/api/v1/media/" + item.Media.ID + "/thumbnail"
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) contentVariants(ctx context.Context, contentID string) ([]models.ContentVariant, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, platform, caption FROM content_variants WHERE content_id = ? ORDER BY platform`, contentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	variants := make([]models.ContentVariant, 0)
	for rows.Next() {
		var v models.ContentVariant
		if err := rows.Scan(&v.ID, &v.Platform, &v.Caption); err != nil {
			return nil, err
		}
		variants = append(variants, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range variants {
		media, err := s.mediaItems(ctx, "variant_media_items", "variant_id", variants[i].ID)
		if err != nil {
			return nil, err
		}
		variants[i].Media = media
	}
	return variants, nil
}

func (s *Store) contentDistributions(ctx context.Context, workspaceID, contentID string) ([]models.Distribution, error) {
	query := `
		SELECT d.id, d.content_id, d.variant_id, d.social_account_id, v.platform,
		       sa.handle, sa.display_name, d.status, d.stage, d.queue_position, COALESCE(d.planned_date, ''),
		       d.caption_override, d.media_overridden,
		       COALESCE((SELECT code FROM public_refs WHERE entity_type = 'distribution' AND entity_id = d.id), ''),
		       c.title, c.caption, d.updated_at, COALESCE(d.replaces_distribution_id, ''),
		       d.target_group_names
		FROM distributions d
		JOIN content_variants v ON v.id = d.variant_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		JOIN contents c ON c.id = d.content_id
		WHERE d.workspace_id = ?`
	args := []any{workspaceID}
	if contentID != "" {
		query += " AND d.content_id = ?"
		args = append(args, contentID)
	}
	query += " ORDER BY v.platform, sa.handle, d.queue_position, d.created_at"
	rows, err := s.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Distribution, 0)
	for rows.Next() {
		var d models.Distribution
		var captionOverride sql.NullString
		var mediaOverridden int
		var groupNamesJSON string
		if err := rows.Scan(&d.ID, &d.ContentID, &d.VariantID, &d.SocialAccountID, &d.Platform,
			&d.AccountHandle, &d.AccountName, &d.Status, &d.Stage, &d.QueuePosition, &d.PlannedDate,
			&captionOverride, &mediaOverridden, &d.PublicCode, &d.ContentTitle, &d.ContentCaption,
			&d.UpdatedAt, &d.ReplacesDistributionID, &groupNamesJSON); err != nil {
			return nil, err
		}
		if captionOverride.Valid {
			value := captionOverride.String
			d.CaptionOverride = &value
		}
		d.MediaOverridden = mediaOverridden == 1
		if groupNamesJSON != "" && groupNamesJSON != "[]" {
			_ = json.Unmarshal([]byte(groupNamesJSON), &d.TargetGroupNames)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].MediaOverridden {
			media, err := s.mediaItems(ctx, "distribution_media_items", "distribution_id", out[i].ID)
			if err != nil {
				return nil, err
			}
			out[i].Media = media
		}
	}
	return out, nil
}

func (s *Store) SetContentArchived(ctx context.Context, workspaceID, contentID string, archived bool, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	var archivedAt any
	if archived {
		archivedAt = ts
	}
	result, err := s.Write.ExecContext(ctx, `
		UPDATE contents SET archived_at = COALESCE(?, archived_at), updated_at = ?
		WHERE id = ? AND workspace_id = ?`,
		archivedAt, ts, contentID, workspaceID)
	if err != nil {
		return err
	}
	if !archived {
		if _, err := s.Write.ExecContext(ctx, `
			UPDATE contents SET archived_at = NULL, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			ts, contentID, workspaceID); err != nil {
			return err
		}
	}
	return requireOneRow(result)
}

func (s *Store) DeleteContent(ctx context.Context, workspaceID, contentID string) (deletion.Outcome, error) {
	return s.deleteOrArchive(ctx, workspaceID, contentID, deleteSpec{
		table:      "contents",
		archivable: true,
		referenced: func(ctx context.Context, tx *sqlx.Tx) (bool, error) {
			return existsTx(ctx, tx, `
				SELECT EXISTS (
					SELECT 1 FROM content_variants WHERE content_id = ?
					UNION ALL
					SELECT 1 FROM distributions WHERE content_id = ?
				)`, contentID, contentID)
		},
		cleanup: func(ctx context.Context, tx *sqlx.Tx) error {
			_, err := tx.ExecContext(ctx, `
				DELETE FROM public_refs WHERE entity_type = 'content' AND entity_id = ?`, contentID)
			return err
		},
	}, time.Now())
}

func (s *Store) MoveContentTargetsToCart(ctx context.Context, workspaceID string, contentIDs []string, now time.Time) (int, error) {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	moved := 0
	for _, contentID := range uniqueStrings(contentIDs) {
		rows, err := tx.QueryContext(ctx, `
			SELECT id FROM distributions
			WHERE workspace_id = ? AND content_id = ? AND stage = 'plan'`, workspaceID, contentID)
		if err != nil {
			return 0, err
		}
		var targetIDs []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return 0, err
			}
			targetIDs = append(targetIDs, id)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return 0, err
		}
		_ = rows.Close()
		if len(targetIDs) == 0 {
			continue
		}
		result, err := tx.ExecContext(ctx, `
			UPDATE distributions
			SET stage = 'cart', status = 'queued', updated_at = ?
			WHERE workspace_id = ? AND content_id = ? AND stage = 'plan'`,
			ts, workspaceID, contentID)
		if err != nil {
			return 0, err
		}
		affected, _ := result.RowsAffected()
		moved += int(affected)
		for _, targetID := range targetIDs {
			if err := upsertPostTaskTx(ctx, tx, workspaceID, targetID, ts); err != nil {
				return 0, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return moved, nil
}

func (s *Store) SearchPublishedDistributions(ctx context.Context, workspaceID, query string, limit, offset int) ([]models.Distribution, int, error) {
	where := ` WHERE d.workspace_id = ? AND d.status = 'published'`
	args := []any{workspaceID}
	if search := strings.TrimSpace(strings.ToLower(query)); search != "" {
		where += ` AND (LOWER(c.title) LIKE ? OR LOWER(COALESCE(pr.code, '')) LIKE ?
			OR LOWER(COALESCE(sa.handle, '')) LIKE ? OR LOWER(COALESCE(sa.display_name, '')) LIKE ?)`
		like := "%" + search + "%"
		args = append(args, like, like, like, like)
	}
	var total int
	if err := s.Read.GetContext(ctx, &total, `
		SELECT COUNT(*) FROM distributions d
		JOIN contents c ON c.id = d.content_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		LEFT JOIN public_refs pr ON pr.entity_type = 'distribution' AND pr.entity_id = d.id`+where, args...); err != nil {
		return nil, 0, err
	}
	querySQL := `
		SELECT d.id, d.content_id, d.variant_id, d.social_account_id, v.platform,
		       sa.handle, sa.display_name, d.status, d.queue_position, COALESCE(d.planned_date, ''),
		       d.caption_override, d.media_overridden, COALESCE(pr.code, ''),
		       c.title, c.caption, d.updated_at, COALESCE(d.replaces_distribution_id, '')
		FROM distributions d
		JOIN content_variants v ON v.id = d.variant_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		JOIN contents c ON c.id = d.content_id
		LEFT JOIN public_refs pr ON pr.entity_type = 'distribution' AND pr.entity_id = d.id` + where + `
		ORDER BY d.updated_at DESC, c.title, d.id`
	queryArgs := append([]any{}, args...)
	if limit > 0 {
		querySQL += ` LIMIT ? OFFSET ?`
		queryArgs = append(queryArgs, limit, offset)
	}
	rows, err := s.Read.QueryContext(ctx, querySQL, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]models.Distribution, 0)
	for rows.Next() {
		var d models.Distribution
		var captionOverride sql.NullString
		var mediaOverridden int
		if err := rows.Scan(&d.ID, &d.ContentID, &d.VariantID, &d.SocialAccountID, &d.Platform,
			&d.AccountHandle, &d.AccountName, &d.Status, &d.QueuePosition, &d.PlannedDate,
			&captionOverride, &mediaOverridden, &d.PublicCode, &d.ContentTitle, &d.ContentCaption,
			&d.UpdatedAt, &d.ReplacesDistributionID); err != nil {
			return nil, 0, err
		}
		if captionOverride.Valid {
			value := captionOverride.String
			d.CaptionOverride = &value
		}
		d.MediaOverridden = mediaOverridden == 1
		out = append(out, d)
	}
	return out, total, rows.Err()
}

func (s *Store) GetDistribution(ctx context.Context, workspaceID, distributionID string) (models.Distribution, error) {
	list, err := s.contentDistributions(ctx, workspaceID, "")
	if err != nil {
		return models.Distribution{}, err
	}
	for _, d := range list {
		if d.ID == distributionID {
			return d, nil
		}
	}
	return models.Distribution{}, ErrNotFound
}

func (s *Store) UpdateContentSource(ctx context.Context, workspaceID, contentID, title string, caption *string, notes *string, mediaIDs *[]string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `
		UPDATE contents SET title = ?, notes = COALESCE(?, notes), updated_at = ?
		WHERE id = ? AND workspace_id = ?`,
		title, nullableStringPtr(notes), ts, contentID, workspaceID)
	if err != nil {
		return err
	}
	if err := requireOneRow(result); err != nil {
		return err
	}
	if caption != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE contents SET caption = ? WHERE id = ?`, *caption, contentID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE content_variants SET caption = ?, updated_at = ? WHERE content_id = ?`, *caption, ts, contentID); err != nil {
			return err
		}
	}
	if mediaIDs != nil {
		if err := replaceListedMediaTx(ctx, tx, "content_media_items", "content_id", contentID, *mediaIDs); err != nil {
			return err
		}
		variants, err := s.contentVariants(ctx, contentID)
		if err != nil {
			return err
		}
		for _, variant := range variants {
			if err := replaceListedMediaTx(ctx, tx, "variant_media_items", "variant_id", variant.ID, *mediaIDs); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func nullableStringPtr(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

type CreateVariantRecord struct {
	ID        string
	ContentID string
	Platform  string
	Caption   string
	MediaIDs  []string
	Now       time.Time
}

func (s *Store) CreateVariant(ctx context.Context, workspaceID string, rec CreateVariantRecord) error {
	ts := rec.Now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var contentWorkspace string
	if err := tx.GetContext(ctx, &contentWorkspace, `SELECT workspace_id FROM contents WHERE id = ?`, rec.ContentID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if contentWorkspace != workspaceID {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO content_variants (id, content_id, platform, caption, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`, rec.ID, rec.ContentID, rec.Platform, rec.Caption, ts, ts); err != nil {
		return err
	}
	if err := replaceListedMediaTx(ctx, tx, "variant_media_items", "variant_id", rec.ID, rec.MediaIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpdateVariant(ctx context.Context, workspaceID, variantID string, caption *string, mediaIDs *[]string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM content_variants v JOIN contents c ON c.id = v.content_id
		WHERE v.id = ? AND c.workspace_id = ?`, variantID, workspaceID); err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	if caption != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE content_variants SET caption = ?, updated_at = ? WHERE id = ?`, *caption, ts, variantID); err != nil {
			return err
		}
	}
	if mediaIDs != nil {
		if err := replaceListedMediaTx(ctx, tx, "variant_media_items", "variant_id", variantID, *mediaIDs); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type DistributionRecord struct {
	ID               string
	WorkspaceID      string
	ContentID        string
	VariantID        string
	SocialAccountID  string
	Status           string
	QueuePosition    int
	PlannedDate      *string
	PublicCode       string
	TargetGroupNames []string
	CreatedAt        time.Time
}

func (s *Store) CreateDistributions(ctx context.Context, records []DistributionRecord) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	for _, rec := range records {
		if rec.CreatedAt.IsZero() {
			rec.CreatedAt = time.Now()
		}
		var planned any
		if rec.PlannedDate != nil {
			planned = *rec.PlannedDate
		}
		groupNames := rec.TargetGroupNames
		if groupNames == nil {
			groupNames = []string{}
		}
		groupNamesJSON, err := json.Marshal(groupNames)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO distributions
			(id, workspace_id, content_id, variant_id, social_account_id, status, queue_position, planned_date, target_group_names, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			rec.ID, rec.WorkspaceID, rec.ContentID, rec.VariantID, rec.SocialAccountID, rec.Status,
			rec.QueuePosition, planned, string(groupNamesJSON), rec.CreatedAt.UTC().Format(time.RFC3339Nano), ts); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO public_refs (code, workspace_id, entity_type, entity_id, created_at)
			VALUES (?, ?, 'distribution', ?, ?)`, rec.PublicCode, rec.WorkspaceID, rec.ID, ts); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) NextQueuePosition(ctx context.Context, accountID string) (int, error) {
	var max sql.NullInt64
	if err := s.Read.GetContext(ctx, &max, `
		SELECT MAX(queue_position) FROM distributions WHERE social_account_id = ? AND status = 'queued'`, accountID); err != nil {
		return 0, err
	}
	if !max.Valid {
		return 1, nil
	}
	return int(max.Int64) + 1, nil
}

func (s *Store) LatestPlannedDate(ctx context.Context, accountID string) (*string, error) {
	var value sql.NullString
	err := s.Read.QueryRowContext(ctx, `
		SELECT planned_date FROM distributions
		WHERE social_account_id = ? AND status = 'queued' AND planned_date IS NOT NULL
		ORDER BY queue_position DESC, created_at DESC LIMIT 1`, accountID).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !value.Valid {
		return nil, nil
	}
	out := value.String
	return &out, nil
}

func (s *Store) UpdateDistributionOverrides(ctx context.Context, workspaceID, distributionID string, captionSet bool, caption *string, mediaSet, clearMedia bool, mediaIDs []string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM distributions WHERE id = ? AND workspace_id = ?`,
		distributionID, workspaceID); err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	if captionSet {
		if _, err := tx.ExecContext(ctx, `
			UPDATE distributions SET caption_override = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			caption, ts, distributionID, workspaceID); err != nil {
			return err
		}
	}
	if clearMedia {
		if _, err := tx.ExecContext(ctx, `
			UPDATE distributions SET media_overridden = 0, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			ts, distributionID, workspaceID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM distribution_media_items WHERE distribution_id = ?`, distributionID); err != nil {
			return err
		}
	} else if mediaSet {
		if _, err := tx.ExecContext(ctx, `
			UPDATE distributions SET media_overridden = 1, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			ts, distributionID, workspaceID); err != nil {
			return err
		}
		if err := replaceListedMediaTx(ctx, tx, "distribution_media_items", "distribution_id", distributionID, mediaIDs); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpdateDistribution(ctx context.Context, workspaceID, distributionID string, status *string, stage *string, plannedDateSet bool, plannedDate *string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	sets := make([]string, 0, 4)
	args := make([]any, 0, 5)
	if status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *status)
	}
	if stage != nil {
		sets = append(sets, "stage = ?")
		args = append(args, *stage)
		if status == nil {
			switch *stage {
			case "skipped":
				sets = append(sets, "status = 'cancelled'")
			case "plan", "cart":
				sets = append(sets, "status = 'queued'")
			}
		}
	}
	if plannedDateSet {
		var planned any
		if plannedDate != nil {
			planned = *plannedDate
		}
		sets = append(sets, "planned_date = ?")
		args = append(args, planned)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = ?")
	args = append(args, ts, distributionID, workspaceID)
	result, err := s.Write.ExecContext(ctx,
		`UPDATE distributions SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`,
		args...)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) ReorderQueue(ctx context.Context, workspaceID, accountID string, orderedIDs []string, now time.Time) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM distributions
		WHERE workspace_id = ? AND social_account_id = ? AND status = 'queued'
		ORDER BY queue_position, created_at`, workspaceID, accountID)
	if err != nil {
		return err
	}
	existing := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		existing[id] = true
	}
	_ = rows.Close()
	if len(orderedIDs) != len(existing) {
		return fmt.Errorf("queue reorder must include all queued distributions")
	}
	for _, id := range orderedIDs {
		if !existing[id] {
			return fmt.Errorf("distribution %s is not in this queue", id)
		}
	}
	ts := now.UTC().Format(time.RFC3339Nano)
	for idx, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx, `
			UPDATE distributions SET queue_position = ?, updated_at = ?
			WHERE id = ? AND workspace_id = ?`, idx+1, ts, id, workspaceID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListQueue(ctx context.Context, workspaceID, accountID string) ([]models.Distribution, error) {
	list, err := s.contentDistributions(ctx, workspaceID, "")
	if err != nil {
		return nil, err
	}
	out := make([]models.Distribution, 0)
	for _, d := range list {
		if d.SocialAccountID == accountID && d.Status == "queued" {
			out = append(out, d)
		}
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].QueuePosition < out[j-1].QueuePosition; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out, nil
}

func (s *Store) Dashboard(ctx context.Context, workspaceID, today string) (models.DashboardData, error) {
	list, err := s.contentDistributions(ctx, workspaceID, "")
	if err != nil {
		return models.DashboardData{}, err
	}
	data := models.DashboardData{Ready: make([]models.Distribution, 0), Scheduled: make([]models.Distribution, 0)}
	for _, d := range list {
		if d.Status == "published" || d.Stage == "posted" || d.Stage == "skipped" {
			continue
		}
		if d.Stage == "cart" {
			data.Ready = append(data.Ready, d)
			continue
		}
		if d.Stage == "plan" && d.PlannedDate != "" && d.PlannedDate >= today {
			data.Scheduled = append(data.Scheduled, d)
		}
	}
	return data, nil
}

func (s *Store) Calendar(ctx context.Context, workspaceID, from, to string) ([]models.Distribution, error) {
	list, err := s.contentDistributions(ctx, workspaceID, "")
	if err != nil {
		return nil, err
	}
	out := make([]models.Distribution, 0)
	for _, d := range list {
		if d.Status == "cancelled" || d.PlannedDate == "" {
			continue
		}
		if d.PlannedDate >= from && d.PlannedDate <= to {
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *Store) PublicReference(ctx context.Context, code string) (workspaceID, entityType, entityID string, err error) {
	err = s.Read.QueryRowContext(ctx, `
		SELECT workspace_id, entity_type, entity_id FROM public_refs WHERE code = ?`, code).
		Scan(&workspaceID, &entityType, &entityID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", ErrNotFound
	}
	return workspaceID, entityType, entityID, err
}

func (s *Store) CodeExists(ctx context.Context, code string) (bool, error) {
	var count int
	if err := s.Read.GetContext(ctx, &count, `SELECT COUNT(*) FROM public_refs WHERE code = ?`, code); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) UpdateWorkspaceOptions(ctx context.Context, workspaceID string, maxUploadBytes *int64, allowedMIME *string, intervalUnit *string, intervalValue *int, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	settings, err := s.WorkspaceSettings(ctx, workspaceID)
	if err != nil {
		return err
	}
	maxBytes := settings.MaxUploadBytes
	if maxUploadBytes != nil {
		maxBytes = *maxUploadBytes
	}
	allowed := settings.AllowedMIMETypes
	if allowedMIME != nil {
		allowed = *allowedMIME
	}
	unit := settings.UploadIntervalUnit
	value := settings.UploadIntervalValue
	if intervalUnit != nil {
		unit = *intervalUnit
		if unit == "" {
			value = 0
		}
	}
	if intervalValue != nil {
		value = *intervalValue
	}
	var unitArg, valueArg any
	if unit != "" {
		unitArg, valueArg = unit, value
	}
	result, err := s.Write.ExecContext(ctx, `
		UPDATE workspace_settings
		SET max_upload_bytes = ?, allowed_mime_types = ?, upload_interval_unit = ?,
		    upload_interval_value = ?, updated_at = ?
		WHERE workspace_id = ?`, maxBytes, allowed, unitArg, valueArg, ts, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) BulkCreatePublicationRecords(ctx context.Context, workspaceID string, records []models.PublicationRecord, snapshotMediaJSON []string, now time.Time) error {
	if len(records) == 0 {
		return nil
	}
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, rec := range records {
		var distCount int
		if err := tx.GetContext(ctx, &distCount, `
			SELECT COUNT(*) FROM distributions WHERE id = ? AND workspace_id = ?`,
			rec.DistributionID, workspaceID); err != nil {
			return err
		}
		if distCount == 0 {
			return ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO publication_records
			(id, distribution_id, published_at, url, note, snapshot_caption, snapshot_media_json, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			rec.ID, rec.DistributionID, rec.PublishedAt, rec.URL, rec.Note, rec.SnapshotCaption, snapshotMediaJSON[i], ts, ts); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE distributions SET status = 'published', stage = 'posted', queue_position = 0, updated_at = ?
			WHERE id = ? AND workspace_id = ?`, ts, rec.DistributionID, workspaceID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO publication_attempts (id, distribution_id, action, note, created_at)
			VALUES (?, ?, 'bulk_publish', ?, ?)`, uuid.NewString(), rec.DistributionID, rec.Note, ts); err != nil {
			return err
		}
		if err := closePostTaskTx(ctx, tx, workspaceID, rec.DistributionID, ts); err != nil {
			return err
		}
	}
	return tx.Commit()
}
