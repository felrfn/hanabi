package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/felrfn/hanabi/pkg/models"
)

type ContentCommentRecord struct {
	ID          string
	WorkspaceID string
	ContentID   string
	Body        string
	MediaIDs    []string
	LinkIDs     []string
	Now         time.Time
}

func (s *Store) contentCommentsForContent(ctx context.Context, contentID string) ([]models.ContentComment, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT id, content_id, body, position
		FROM content_comments WHERE content_id = ? ORDER BY position, created_at`, contentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.ContentComment, 0)
	for rows.Next() {
		var item models.ContentComment
		if err := rows.Scan(&item.ID, &item.ContentID, &item.Body, &item.Position); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		media, err := s.mediaItems(ctx, "content_comment_media_items", "content_comment_id", out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Media = media
		links, err := s.contentCommentLinks(ctx, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Links = links
	}
	return out, nil
}

func (s *Store) contentCommentLinks(ctx context.Context, commentID string) ([]models.LinkUsage, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT l.id, l.name, l.url
		FROM content_comment_links ccl
		JOIN links l ON l.id = ccl.link_id
		WHERE ccl.content_comment_id = ? ORDER BY l.name`, commentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.LinkUsage, 0)
	for rows.Next() {
		var item models.LinkUsage
		if err := rows.Scan(&item.LinkID, &item.Name, &item.URL); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func replaceContentCommentLinks(ctx context.Context, tx sqlxExecer, workspaceID, commentID string, linkIDs []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM content_comment_links WHERE content_comment_id = ?`, commentID); err != nil {
		return err
	}
	for _, linkID := range uniqueStrings(linkIDs) {
		result, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO content_comment_links (content_comment_id, link_id)
			SELECT ?, id FROM links WHERE id = ? AND workspace_id = ?`,
			commentID, linkID, workspaceID)
		if err != nil {
			return err
		}
		if err := requireOneRow(result); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CreateContentComment(ctx context.Context, rec ContentCommentRecord) error {
	ts := rec.Now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM contents WHERE id = ? AND workspace_id = ?`,
		rec.ContentID, rec.WorkspaceID); err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	var maxPosition sql.NullInt64
	if err := tx.GetContext(ctx, &maxPosition, `
		SELECT MAX(position) FROM content_comments WHERE content_id = ?`, rec.ContentID); err != nil {
		return err
	}
	position := 1
	if maxPosition.Valid {
		position = int(maxPosition.Int64) + 1
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO content_comments (id, workspace_id, content_id, body, position, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.WorkspaceID, rec.ContentID, rec.Body, position, ts, ts); err != nil {
		return err
	}
	if err := replaceListedMediaTx(ctx, tx, "content_comment_media_items", "content_comment_id", rec.ID, rec.MediaIDs); err != nil {
		return err
	}
	if err := replaceContentCommentLinks(ctx, tx, rec.WorkspaceID, rec.ID, rec.LinkIDs); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, stage FROM distributions WHERE content_id = ? AND workspace_id = ? AND status != 'cancelled'`,
		rec.ContentID, rec.WorkspaceID)
	if err != nil {
		return err
	}
	type target struct{ id, stage string }
	var targets []target
	for rows.Next() {
		var item target
		if err := rows.Scan(&item.id, &item.stage); err != nil {
			_ = rows.Close()
			return err
		}
		targets = append(targets, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, item := range targets {
		instanceID, err := insertCommentInstanceTx(ctx, tx, rec.WorkspaceID, item.id, rec.ID, rec.Body, rec.MediaIDs, rec.LinkIDs, ts)
		if err != nil {
			return err
		}
		if item.stage == "cart" || item.stage == "posted" {
			if err := upsertCommentTaskTx(ctx, tx, rec.WorkspaceID, item.id, instanceID, rec.Body, ts); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func insertCommentInstanceTx(ctx context.Context, tx *sqlx.Tx, workspaceID, distributionID, sourceID, body string, mediaIDs, linkIDs []string, ts string) (string, error) {
	var maxPosition sql.NullInt64
	if err := tx.GetContext(ctx, &maxPosition, `
		SELECT MAX(position) FROM comments WHERE distribution_id = ?`, distributionID); err != nil {
		return "", err
	}
	position := 1
	if maxPosition.Valid {
		position = int(maxPosition.Int64) + 1
	}
	commentID := uuid.NewString()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO comments
		(id, workspace_id, distribution_id, body, position, status, source_comment_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'pending', ?, ?, ?)`,
		commentID, workspaceID, distributionID, body, position, sourceID, ts, ts); err != nil {
		return "", err
	}
	if err := replaceListedMediaTx(ctx, tx, "comment_media_items", "comment_id", commentID, mediaIDs); err != nil {
		return "", err
	}
	now, _ := time.Parse(time.RFC3339Nano, ts)
	s := &Store{}
	if err := s.syncCommentLinks(ctx, tx, workspaceID, commentID, linkIDs, now); err != nil {
		return "", err
	}
	return commentID, nil
}

func (s *Store) contentCommentMediaIDs(ctx context.Context, exec *sqlx.Tx, commentID string) ([]string, error) {
	rows, err := exec.QueryContext(ctx, `
		SELECT media_id FROM content_comment_media_items WHERE content_comment_id = ? ORDER BY position`, commentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Store) contentCommentLinkIDs(ctx context.Context, exec *sqlx.Tx, commentID string) ([]string, error) {
	rows, err := exec.QueryContext(ctx, `
		SELECT link_id FROM content_comment_links WHERE content_comment_id = ?`, commentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Store) UpdateContentComment(ctx context.Context, workspaceID, contentID, commentID, body string, mediaIDs, linkIDs []string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `
		UPDATE content_comments SET body = ?, updated_at = ?
		WHERE id = ? AND content_id = ? AND workspace_id = ?`,
		body, ts, commentID, contentID, workspaceID)
	if err != nil {
		return err
	}
	if err := requireOneRow(result); err != nil {
		return err
	}
	if err := replaceListedMediaTx(ctx, tx, "content_comment_media_items", "content_comment_id", commentID, mediaIDs); err != nil {
		return err
	}
	if err := replaceContentCommentLinks(ctx, tx, workspaceID, commentID, linkIDs); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT c.id, c.distribution_id, d.stage FROM comments c
		JOIN distributions d ON d.id = c.distribution_id
		WHERE c.source_comment_id = ? AND c.overridden = 0 AND c.archived_at IS NULL
		  AND d.workspace_id = ?`, commentID, workspaceID)
	if err != nil {
		return err
	}
	type instance struct{ id, distributionID, stage string }
	var instances []instance
	for rows.Next() {
		var item instance
		if err := rows.Scan(&item.id, &item.distributionID, &item.stage); err != nil {
			_ = rows.Close()
			return err
		}
		instances = append(instances, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, item := range instances {
		if _, err := tx.ExecContext(ctx, `
			UPDATE comments SET body = ?, updated_at = ? WHERE id = ?`, body, ts, item.id); err != nil {
			return err
		}
		if err := replaceListedMediaTx(ctx, tx, "comment_media_items", "comment_id", item.id, mediaIDs); err != nil {
			return err
		}
		if err := s.syncCommentLinks(ctx, tx, workspaceID, item.id, linkIDs, now); err != nil {
			return err
		}
		if item.stage == "cart" || item.stage == "posted" {
			if err := upsertCommentTaskTx(ctx, tx, workspaceID, item.distributionID, item.id, body, ts); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) DeleteContentComment(ctx context.Context, workspaceID, contentID, commentID string) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM content_comments
		WHERE id = ? AND content_id = ? AND workspace_id = ?`,
		commentID, contentID, workspaceID); err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT c.id, c.distribution_id, d.stage, c.body FROM comments c
		JOIN distributions d ON d.id = c.distribution_id
		WHERE c.source_comment_id = ? AND c.overridden = 0 AND c.archived_at IS NULL
		  AND d.workspace_id = ?`, commentID, workspaceID)
	if err != nil {
		return err
	}
	type removedInstance struct{ id, distributionID, stage, body string }
	var removed []removedInstance
	for rows.Next() {
		var item removedInstance
		if err := rows.Scan(&item.id, &item.distributionID, &item.stage, &item.body); err != nil {
			_ = rows.Close()
			return err
		}
		removed = append(removed, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, item := range removed {
		if item.stage == "cart" || item.stage == "posted" {
			if err := upsertCommentTaskTx(ctx, tx, workspaceID, item.distributionID, item.id, "Removed: "+item.body, now); err != nil {
				return err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM comments WHERE source_comment_id = ? AND overridden = 0`, commentID); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `
		DELETE FROM content_comments WHERE id = ? AND content_id = ? AND workspace_id = ?`,
		commentID, contentID, workspaceID)
	if err != nil {
		return err
	}
	if err := requireOneRow(result); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) CopyContentCommentsToDistribution(ctx context.Context, workspaceID, contentID, distributionID string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `
		SELECT id, body FROM content_comments
		WHERE content_id = ? AND workspace_id = ? ORDER BY position, created_at`, contentID, workspaceID)
	if err != nil {
		return err
	}
	type template struct {
		id   string
		body string
	}
	templates := make([]template, 0)
	for rows.Next() {
		var item template
		if err := rows.Scan(&item.id, &item.body); err != nil {
			_ = rows.Close()
			return err
		}
		templates = append(templates, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, item := range templates {
		mediaIDs, err := s.contentCommentMediaIDs(ctx, tx, item.id)
		if err != nil {
			return err
		}
		linkIDs, err := s.contentCommentLinkIDs(ctx, tx, item.id)
		if err != nil {
			return err
		}
		if _, err := insertCommentInstanceTx(ctx, tx, workspaceID, distributionID, item.id, item.body, mediaIDs, linkIDs, ts); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) GetCommentSource(ctx context.Context, workspaceID, commentID string) (sourceID string, overridden bool, err error) {
	var source sql.NullString
	var overriddenInt int
	err = s.Read.QueryRowContext(ctx, `
		SELECT source_comment_id, overridden FROM comments
		WHERE id = ? AND workspace_id = ?`, commentID, workspaceID).Scan(&source, &overriddenInt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, ErrNotFound
	}
	if err != nil {
		return "", false, err
	}
	return source.String, overriddenInt == 1, nil
}
