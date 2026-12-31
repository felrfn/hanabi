package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/felrfn/hanabi/pkg/deletion"
	"github.com/felrfn/hanabi/pkg/models"
)

type LinkRecord struct {
	ID          string
	WorkspaceID string
	Name        string
	URL         string
	Notes       string
	Archived    bool
	Now         time.Time
}

func (s *Store) ListLinks(ctx context.Context, workspaceID string) ([]models.Link, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, name, url, notes, archived_at IS NOT NULL
		FROM links WHERE workspace_id = ? ORDER BY archived_at IS NOT NULL, name`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Link, 0)
	for rows.Next() {
		var link models.Link
		var archived int
		if err := rows.Scan(&link.ID, &link.Name, &link.URL, &link.Notes, &archived); err != nil {
			return nil, err
		}
		link.Archived = archived == 1
		out = append(out, link)
	}
	return out, rows.Err()
}

func (s *Store) CreateLink(ctx context.Context, rec LinkRecord) error {
	ts := rec.Now.UTC().Format(time.RFC3339Nano)
	_, err := s.Write.ExecContext(ctx, `
		INSERT INTO links (id, workspace_id, name, url, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, rec.ID, rec.WorkspaceID, rec.Name, rec.URL, rec.Notes, ts, ts)
	return err
}

func (s *Store) UpdateLink(ctx context.Context, workspaceID, linkID, name, url, notes string, archived bool, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	var archivedAt any
	if archived {
		archivedAt = ts
	}
	result, err := s.Write.ExecContext(ctx, `
		UPDATE links SET name = ?, url = ?, notes = ?, archived_at = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?`, name, url, notes, archivedAt, ts, linkID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) DeleteLink(ctx context.Context, workspaceID, linkID string) (deletion.Outcome, error) {
	return s.deleteOrArchive(ctx, workspaceID, linkID, deleteSpec{
		table:      "links",
		archivable: true,
		referenced: func(ctx context.Context, tx *sqlx.Tx) (bool, error) {
			return existsTx(ctx, tx, `SELECT EXISTS (SELECT 1 FROM link_usages WHERE link_id = ?)`, linkID)
		},
	}, time.Now())
}

func (s *Store) commentLinks(ctx context.Context, commentID string) ([]models.LinkUsage, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT lu.id, lu.comment_id, lu.link_id, l.name, l.url, lu.status
		FROM link_usages lu JOIN links l ON l.id = lu.link_id
		WHERE lu.comment_id = ? ORDER BY lu.created_at, lu.id`, commentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	links := make([]models.LinkUsage, 0)
	for rows.Next() {
		var link models.LinkUsage
		if err := rows.Scan(&link.ID, &link.CommentID, &link.LinkID, &link.Name, &link.URL, &link.Status); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, rows.Err()
}

func (s *Store) GetComment(ctx context.Context, workspaceID, commentID string) (models.Comment, error) {
	var c models.Comment
	var archived int
	err := s.Read.QueryRowContext(ctx, `
		SELECT id, distribution_id, body, position, status, COALESCE(replaces_comment_id, ''),
		       archived_at IS NOT NULL, COALESCE(source_comment_id, ''), overridden
		FROM comments
		WHERE id = ? AND workspace_id = ?`, commentID, workspaceID).
		Scan(&c.ID, &c.DistributionID, &c.Body, &c.Position, &c.Status, &c.ReplacesCommentID, &archived, &c.SourceCommentID, &c.Overridden)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNotFound
	}
	if err != nil {
		return c, err
	}
	c.Archived = archived == 1
	c.Media, err = s.mediaItems(ctx, "comment_media_items", "comment_id", c.ID)
	if err != nil {
		return c, err
	}
	c.Links, err = s.commentLinks(ctx, c.ID)
	return c, err
}

func (s *Store) ListComments(ctx context.Context, workspaceID, distributionID string) ([]models.Comment, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, distribution_id, body, position, status, COALESCE(replaces_comment_id, ''),
		       archived_at IS NOT NULL, COALESCE(source_comment_id, ''), overridden
		FROM comments
		WHERE workspace_id = ? AND distribution_id = ? AND archived_at IS NULL
		ORDER BY position, created_at`, workspaceID, distributionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	comments := make([]models.Comment, 0)
	for rows.Next() {
		var c models.Comment
		var archived int
		if err := rows.Scan(&c.ID, &c.DistributionID, &c.Body, &c.Position, &c.Status, &c.ReplacesCommentID, &archived, &c.SourceCommentID, &c.Overridden); err != nil {
			return nil, err
		}
		c.Archived = archived == 1
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range comments {
		media, err := s.mediaItems(ctx, "comment_media_items", "comment_id", comments[i].ID)
		if err != nil {
			return nil, err
		}
		comments[i].Media = media
		links, err := s.commentLinks(ctx, comments[i].ID)
		if err != nil {
			return nil, err
		}
		comments[i].Links = links
	}
	return comments, nil
}

func (s *Store) ListArchivedComments(ctx context.Context, workspaceID string) ([]models.Comment, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT c.id, c.distribution_id, c.body, c.position, c.status,
		       COALESCE(c.replaces_comment_id, ''), c.archived_at IS NOT NULL,
		       ct.title, v.platform, sa.handle
		FROM comments c
		JOIN distributions d ON d.id = c.distribution_id
		JOIN contents ct ON ct.id = d.content_id
		JOIN content_variants v ON v.id = d.variant_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		WHERE c.workspace_id = ? AND c.archived_at IS NOT NULL
		ORDER BY c.updated_at DESC, c.id`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Comment, 0)
	for rows.Next() {
		var c models.Comment
		var archived int
		if err := rows.Scan(&c.ID, &c.DistributionID, &c.Body, &c.Position, &c.Status,
			&c.ReplacesCommentID, &archived, &c.ContentTitle, &c.Platform, &c.AccountHandle); err != nil {
			return nil, err
		}
		c.Archived = archived == 1
		c.Media = make([]models.MediaItem, 0)
		c.Links = make([]models.LinkUsage, 0)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) NextCommentPosition(ctx context.Context, distributionID string) (int, error) {
	var max sql.NullInt64
	if err := s.Read.GetContext(ctx, &max, `SELECT MAX(position) FROM comments WHERE distribution_id = ?`, distributionID); err != nil {
		return 0, err
	}
	if !max.Valid {
		return 1, nil
	}
	return int(max.Int64) + 1, nil
}

func (s *Store) syncCommentLinks(ctx context.Context, tx queryExecer, workspaceID, commentID string, linkIDs []string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	unique := uniqueStrings(linkIDs)
	keep := map[string]bool{}
	for _, id := range unique {
		keep[id] = true
	}
	existing, err := tx.QueryContext(ctx, `SELECT id, link_id FROM link_usages WHERE comment_id = ?`, commentID)
	if err != nil {
		return err
	}
	var remove []string
	existingSet := map[string]bool{}
	for existing.Next() {
		var id, linkID string
		if err := existing.Scan(&id, &linkID); err != nil {
			_ = existing.Close()
			return err
		}
		if !keep[linkID] {
			remove = append(remove, id)
		} else {
			existingSet[linkID] = true
		}
	}
	_ = existing.Close()
	for _, id := range remove {
		if _, err := tx.ExecContext(ctx, `DELETE FROM link_usages WHERE id = ?`, id); err != nil {
			return err
		}
	}
	for _, linkID := range unique {
		if existingSet[linkID] {
			continue
		}
		result, err := tx.ExecContext(ctx, `
			INSERT INTO link_usages (id, comment_id, link_id, status, created_at, updated_at)
			SELECT ?, ?, id, 'planned', ?, ? FROM links WHERE id = ? AND workspace_id = ?`,
			uuid.NewString(), commentID, ts, ts, linkID, workspaceID)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("link %s not found", linkID)
		}
	}
	return nil
}

type queryExecer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func (s *Store) CreateComment(ctx context.Context, workspaceID, distributionID, id, body string, position int, mediaIDs, linkIDs []string, replacesCommentID string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.GetContext(ctx, &count, `SELECT COUNT(*) FROM distributions WHERE id = ? AND workspace_id = ?`, distributionID, workspaceID); err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	if replacesCommentID != "" {
		var replacementCount int
		if err := tx.GetContext(ctx, &replacementCount, `
			SELECT COUNT(*) FROM comments
			WHERE id = ? AND workspace_id = ? AND distribution_id = ?`,
			replacesCommentID, workspaceID, distributionID); err != nil {
			return err
		}
		if replacementCount == 0 {
			return fmt.Errorf("replaces_comment_id does not belong to this distribution")
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO comments (id, workspace_id, distribution_id, body, position, status, replaces_comment_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'pending', ?, ?, ?)`, id, workspaceID, distributionID, body, position, nullableString(replacesCommentID), ts, ts); err != nil {
		return err
	}
	if err := replaceListedMediaTx(ctx, tx, "comment_media_items", "comment_id", id, mediaIDs); err != nil {
		return err
	}
	if err := s.syncCommentLinks(ctx, tx, workspaceID, id, linkIDs, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpdateComment(ctx context.Context, workspaceID, commentID string, body *string, mediaIDs *[]string, linkIDs *[]string, status *string, archived *bool, overridden bool, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.GetContext(ctx, &count, `SELECT COUNT(*) FROM comments WHERE id = ? AND workspace_id = ?`, commentID, workspaceID); err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	if body != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE comments SET body = ?, updated_at = ? WHERE id = ?`, *body, ts, commentID); err != nil {
			return err
		}
	}
	if status != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE comments SET status = ?, updated_at = ? WHERE id = ?`, *status, ts, commentID); err != nil {
			return err
		}
	}
	if mediaIDs != nil {
		if err := replaceListedMediaTx(ctx, tx, "comment_media_items", "comment_id", commentID, *mediaIDs); err != nil {
			return err
		}
	}
	if linkIDs != nil {
		if err := s.syncCommentLinks(ctx, tx, workspaceID, commentID, *linkIDs, now); err != nil {
			return err
		}
	}
	if overridden {
		if _, err := tx.ExecContext(ctx, `
			UPDATE comments SET overridden = 1, updated_at = ? WHERE id = ?`, ts, commentID); err != nil {
			return err
		}
	}
	if archived != nil {
		if _, err := tx.ExecContext(ctx, `
			UPDATE comments
			SET archived_at = CASE WHEN ? = 1 THEN COALESCE(archived_at, ?) ELSE NULL END,
			    updated_at = ?
			WHERE id = ?`, boolInt(*archived), ts, ts, commentID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE comments SET updated_at = ? WHERE id = ?`, ts, commentID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteComment(ctx context.Context, workspaceID, commentID string) (deletion.Outcome, error) {
	return s.deleteOrArchive(ctx, workspaceID, commentID, deleteSpec{
		table:      "comments",
		archivable: true,
		referenced: func(ctx context.Context, tx *sqlx.Tx) (bool, error) {
			return existsTx(ctx, tx, `
				SELECT EXISTS (
					SELECT 1 FROM comments WHERE replaces_comment_id = ?
					UNION ALL
					SELECT 1 FROM moderation_targets
					WHERE target_type = 'comment' AND entity_id = ?
					UNION ALL
					SELECT 1 FROM moderation_targets
					WHERE target_type = 'link_usage'
					  AND entity_id IN (SELECT id FROM link_usages WHERE comment_id = ?)
				)`, commentID, commentID, commentID)
		},
	}, time.Now())
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (s *Store) ReorderComments(ctx context.Context, workspaceID, distributionID string, orderedIDs []string, now time.Time) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id FROM comments WHERE workspace_id = ? AND distribution_id = ? AND archived_at IS NULL`, workspaceID, distributionID)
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
	if len(existing) != len(orderedIDs) {
		return fmt.Errorf("comment order must include all comments")
	}
	for _, id := range orderedIDs {
		if !existing[id] {
			return fmt.Errorf("comment %s not found on distribution", id)
		}
	}
	ts := now.UTC().Format(time.RFC3339Nano)
	for idx, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE comments SET position = ?, updated_at = ? WHERE id = ?`, idx+1, ts, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpdateLinkUsage(ctx context.Context, workspaceID, usageID, status string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	result, err := s.Write.ExecContext(ctx, `
		UPDATE link_usages SET status = ?, updated_at = ?
		WHERE id = ? AND comment_id IN (SELECT id FROM comments WHERE workspace_id = ? AND archived_at IS NULL)`,
		status, ts, usageID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) CreatePublicationRecord(ctx context.Context, workspaceID string, rec models.PublicationRecord, snapshotMediaJSON string, id string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var distCount int
	if err := tx.GetContext(ctx, &distCount, `SELECT COUNT(*) FROM distributions WHERE id = ? AND workspace_id = ?`, rec.DistributionID, workspaceID); err != nil {
		return err
	}
	if distCount == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO publication_records
		(id, distribution_id, published_at, url, note, snapshot_caption, snapshot_media_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, rec.DistributionID, rec.PublishedAt, rec.URL, rec.Note, rec.SnapshotCaption, snapshotMediaJSON, ts, ts); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE distributions SET status = 'published', stage = 'posted', queue_position = 0, updated_at = ?
		WHERE id = ? AND workspace_id = ?`, ts, rec.DistributionID, workspaceID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO publication_attempts (id, distribution_id, action, note, created_at)
		VALUES (?, ?, 'manual_publish', ?, ?)`, uuid.NewString(), rec.DistributionID, rec.Note, ts); err != nil {
		return err
	}
	if err := closePostTaskTx(ctx, tx, workspaceID, rec.DistributionID, ts); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpdatePublicationRecord(ctx context.Context, workspaceID, recordID, publishedAt, url, note string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	result, err := s.Write.ExecContext(ctx, `
		UPDATE publication_records SET published_at = ?, url = ?, note = ?, updated_at = ?
		WHERE id = ? AND distribution_id IN (SELECT id FROM distributions WHERE workspace_id = ?)`,
		publishedAt, url, note, ts, recordID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) PublicationRecord(ctx context.Context, workspaceID, distributionID string) (models.PublicationRecord, error) {
	var rec models.PublicationRecord
	var mediaJSON string
	err := s.Read.QueryRowContext(ctx, `
		SELECT id, distribution_id, published_at, url, note, snapshot_caption, snapshot_media_json, created_at, updated_at
		FROM publication_records
		WHERE distribution_id = ? AND distribution_id IN (SELECT id FROM distributions WHERE workspace_id = ?)`,
		distributionID, workspaceID).
		Scan(&rec.ID, &rec.DistributionID, &rec.PublishedAt, &rec.URL, &rec.Note, &rec.SnapshotCaption, &mediaJSON, &rec.CreatedAt, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return rec, ErrNotFound
	}
	if err != nil {
		return rec, err
	}
	rec.SnapshotMedia = decodeMediaItems(mediaJSON)
	return rec, nil
}

func (s *Store) PublicationRecordByID(ctx context.Context, workspaceID, recordID string) (models.PublicationRecord, error) {
	var rec models.PublicationRecord
	var mediaJSON string
	err := s.Read.QueryRowContext(ctx, `
		SELECT pr.id, pr.distribution_id, pr.published_at, pr.url, pr.note, pr.snapshot_caption,
		       pr.snapshot_media_json, pr.created_at, pr.updated_at
		FROM publication_records pr
		JOIN distributions d ON d.id = pr.distribution_id
		WHERE pr.id = ? AND d.workspace_id = ?`, recordID, workspaceID).
		Scan(&rec.ID, &rec.DistributionID, &rec.PublishedAt, &rec.URL, &rec.Note, &rec.SnapshotCaption,
			&mediaJSON, &rec.CreatedAt, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return rec, ErrNotFound
	}
	if err != nil {
		return rec, err
	}
	rec.SnapshotMedia = decodeMediaItems(mediaJSON)
	return rec, nil
}

func decodeMediaItems(raw string) []models.MediaItem {
	items := make([]models.MediaItem, 0)
	if raw == "" {
		return items
	}
	_ = json.Unmarshal([]byte(raw), &items)
	return items
}

func (s *Store) ListPublicationHistory(ctx context.Context, workspaceID string) ([]models.PublicationHistoryItem, error) {
	items, _, err := s.ListPublicationHistoryPage(ctx, workspaceID, 0, 0)
	return items, err
}

func (s *Store) ListPublicationHistoryPage(ctx context.Context, workspaceID string, limit, offset int) ([]models.PublicationHistoryItem, int, error) {
	var total int
	if err := s.Read.GetContext(ctx, &total, `
		SELECT COUNT(*) FROM publication_records pr
		JOIN distributions d ON d.id = pr.distribution_id
		WHERE d.workspace_id = ?`, workspaceID); err != nil {
		return nil, 0, err
	}
	query := `
		SELECT pr.id, pr.published_at, pr.url, pr.note, c.title, v.platform, sa.handle, d.id
		FROM publication_records pr
		JOIN distributions d ON d.id = pr.distribution_id
		JOIN contents c ON c.id = d.content_id
		JOIN content_variants v ON v.id = d.variant_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		WHERE d.workspace_id = ? ORDER BY pr.published_at DESC, pr.created_at DESC`
	args := []any{workspaceID}
	if limit > 0 {
		query += ` LIMIT ? OFFSET ?`
		args = append(args, limit, offset)
	}
	rows, err := s.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]models.PublicationHistoryItem, 0)
	for rows.Next() {
		var item models.PublicationHistoryItem
		if err := rows.Scan(&item.ID, &item.PublishedAt, &item.URL, &item.Note, &item.ContentTitle, &item.Platform, &item.AccountHandle, &item.DistributionID); err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, total, rows.Err()
}

func (s *Store) ListActivity(ctx context.Context, workspaceID string, limit int) ([]models.ActivityLogItem, error) {
	items, _, err := s.ListActivityPage(ctx, workspaceID, limit, 0)
	return items, err
}

func (s *Store) ListActivityPage(ctx context.Context, workspaceID string, limit, offset int) ([]models.ActivityLogItem, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var total int
	if err := s.Read.GetContext(ctx, &total, `SELECT COUNT(*) FROM activity_logs WHERE workspace_id = ?`, workspaceID); err != nil {
		return nil, 0, err
	}
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, actor, action, entity_type, COALESCE(entity_id, ''), created_at
		FROM activity_logs WHERE workspace_id = ? ORDER BY id DESC LIMIT ? OFFSET ?`, workspaceID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]models.ActivityLogItem, 0)
	for rows.Next() {
		var item models.ActivityLogItem
		if err := rows.Scan(&item.ID, &item.Actor, &item.Action, &item.EntityType, &item.EntityID, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, total, rows.Err()
}

func (s *Store) PendingComments(ctx context.Context, workspaceID string) ([]models.Comment, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT c.id, c.distribution_id, c.body, c.position, c.status, ct.title, v.platform, sa.handle
		FROM comments c
		JOIN distributions d ON d.id = c.distribution_id
		JOIN contents ct ON ct.id = d.content_id
		JOIN content_variants v ON v.id = d.variant_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		WHERE c.workspace_id = ? AND c.status = 'pending' AND c.archived_at IS NULL AND d.status = 'published'
		ORDER BY d.updated_at DESC LIMIT 50`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Comment, 0)
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.DistributionID, &c.Body, &c.Position, &c.Status, &c.ContentTitle, &c.Platform, &c.AccountHandle); err != nil {
			return nil, err
		}
		c.Media = make([]models.MediaItem, 0)
		c.Links = make([]models.LinkUsage, 0)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) LinksToCheck(ctx context.Context, workspaceID string) ([]models.LinkUsage, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT lu.id, lu.comment_id, lu.link_id, l.name, l.url, lu.status,
		       d.id, ct.title, v.platform, sa.handle
		FROM link_usages lu
		JOIN comments c ON c.id = lu.comment_id
		JOIN links l ON l.id = lu.link_id
		JOIN distributions d ON d.id = c.distribution_id
		JOIN contents ct ON ct.id = d.content_id
		JOIN content_variants v ON v.id = d.variant_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		WHERE c.workspace_id = ? AND c.archived_at IS NULL AND d.status = 'published'
		  AND lu.status IN ('planned', 'missing', 'failed_verification')
		ORDER BY d.updated_at DESC LIMIT 50`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.LinkUsage, 0)
	for rows.Next() {
		var l models.LinkUsage
		if err := rows.Scan(&l.ID, &l.CommentID, &l.LinkID, &l.Name, &l.URL, &l.Status,
			&l.DistributionID, &l.ContentTitle, &l.Platform, &l.AccountHandle); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) PublicLinksForDistribution(ctx context.Context, workspaceID, distributionID string) ([]models.LinkUsage, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT lu.id, lu.comment_id, lu.link_id, l.name, l.url, lu.status
		FROM link_usages lu
		JOIN comments c ON c.id = lu.comment_id
		JOIN links l ON l.id = lu.link_id
		WHERE c.workspace_id = ? AND c.distribution_id = ? AND c.archived_at IS NULL
		ORDER BY c.position, lu.created_at, lu.id`, workspaceID, distributionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.LinkUsage, 0)
	for rows.Next() {
		var l models.LinkUsage
		if err := rows.Scan(&l.ID, &l.CommentID, &l.LinkID, &l.Name, &l.URL, &l.Status); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) PublicLinksForContent(ctx context.Context, workspaceID, contentID string) ([]models.LinkUsage, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT lu.id, lu.comment_id, lu.link_id, l.name, l.url, lu.status
		FROM link_usages lu
		JOIN comments c ON c.id = lu.comment_id
		JOIN links l ON l.id = lu.link_id
		JOIN distributions d ON d.id = c.distribution_id
		WHERE c.workspace_id = ? AND c.archived_at IS NULL AND d.content_id = ? AND d.status = 'published'
		ORDER BY d.created_at, c.position, lu.created_at, lu.id`, workspaceID, contentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.LinkUsage, 0)
	for rows.Next() {
		var l models.LinkUsage
		if err := rows.Scan(&l.ID, &l.CommentID, &l.LinkID, &l.Name, &l.URL, &l.Status); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
