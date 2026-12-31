package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/felrfn/hanabi/pkg/models"
)

func nextTaskPositionTx(ctx context.Context, tx *sqlx.Tx, workspaceID string) (int, error) {
	var max sql.NullInt64
	if err := tx.GetContext(ctx, &max, `SELECT MAX(position) FROM tasks WHERE workspace_id = ?`, workspaceID); err != nil {
		return 0, err
	}
	if !max.Valid {
		return 1, nil
	}
	return int(max.Int64) + 1, nil
}

func upsertPostTaskTx(ctx context.Context, tx *sqlx.Tx, workspaceID, distributionID, ts string) error {
	var title string
	err := tx.GetContext(ctx, &title, `
		SELECT c.title FROM distributions d JOIN contents c ON c.id = d.content_id
		WHERE d.id = ? AND d.workspace_id = ?`, distributionID, workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	var existingID string
	err = tx.GetContext(ctx, &existingID, `
		SELECT id FROM tasks
		WHERE workspace_id = ? AND type = 'post' AND distribution_id = ?`, workspaceID, distributionID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE tasks SET status = 'open', title = ?, updated_at = ? WHERE id = ?`,
			title, ts, existingID)
		return err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	position, err := nextTaskPositionTx(ctx, tx, workspaceID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO tasks (id, workspace_id, type, status, position, title, distribution_id, created_at, updated_at)
		VALUES (?, ?, 'post', 'open', ?, ?, ?, ?, ?)`,
		uuid.NewString(), workspaceID, position, title, distributionID, ts, ts)
	return err
}

func closePostTaskTx(ctx context.Context, tx *sqlx.Tx, workspaceID, distributionID, ts string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE tasks SET status = 'done', updated_at = ?
		WHERE workspace_id = ? AND type = 'post' AND distribution_id = ? AND status = 'open'`,
		ts, workspaceID, distributionID)
	return err
}

func upsertCommentTaskTx(ctx context.Context, tx *sqlx.Tx, workspaceID, distributionID, commentID, title, ts string) error {
	var stage string
	err := tx.GetContext(ctx, &stage, `
		SELECT stage FROM distributions WHERE id = ? AND workspace_id = ?`, distributionID, workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if stage != "cart" && stage != "posted" {
		return nil
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "Comment update"
	}
	if commentID != "" {
		var existingID string
		err = tx.GetContext(ctx, &existingID, `
			SELECT id FROM tasks
			WHERE workspace_id = ? AND type = 'comment' AND distribution_id = ? AND comment_id = ?`,
			workspaceID, distributionID, commentID)
		if err == nil {
			_, err = tx.ExecContext(ctx, `
				UPDATE tasks SET status = 'open', title = ?, updated_at = ? WHERE id = ?`,
				title, ts, existingID)
			return err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	position, err := nextTaskPositionTx(ctx, tx, workspaceID)
	if err != nil {
		return err
	}
	var commentArg any
	if commentID != "" {
		commentArg = commentID
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO tasks (id, workspace_id, type, status, position, title, distribution_id, comment_id, created_at, updated_at)
		VALUES (?, ?, 'comment', 'open', ?, ?, ?, ?, ?, ?)`,
		uuid.NewString(), workspaceID, position, title, distributionID, commentArg, ts, ts)
	return err
}

func (s *Store) EnsurePostTask(ctx context.Context, workspaceID, distributionID string, now time.Time) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ts := now.UTC().Format(time.RFC3339Nano)
	if err := upsertPostTaskTx(ctx, tx, workspaceID, distributionID, ts); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ClosePostTask(ctx context.Context, workspaceID, distributionID string, now time.Time) error {
	_, err := s.Write.ExecContext(ctx, `
		UPDATE tasks SET status = 'done', updated_at = ?
		WHERE workspace_id = ? AND type = 'post' AND distribution_id = ? AND status = 'open'`,
		now.UTC().Format(time.RFC3339Nano), workspaceID, distributionID)
	return err
}

func (s *Store) EnsureCommentTaskForComment(ctx context.Context, workspaceID, commentID, title string, now time.Time) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var distributionID string
	err = tx.GetContext(ctx, &distributionID, `
		SELECT distribution_id FROM comments WHERE id = ? AND workspace_id = ?`, commentID, workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := upsertCommentTaskTx(ctx, tx, workspaceID, distributionID, commentID, title, now.UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit()
}

func taskQuery(where string) string {
	return `
		SELECT t.id, t.type, t.status, t.position, t.title,
		       COALESCE(t.distribution_id, ''), COALESCE(d.content_id, ''), COALESCE(c.title, ''),
		       COALESCE(v.platform, ''), COALESCE(sa.handle, ''), COALESCE(sa.display_name, ''),
		       COALESCE(t.comment_id, ''), COALESCE(cm.body, ''),
		       COALESCE(t.link_id, ''), COALESCE(t.link_usage_id, ''),
		       COALESCE(l.name, ''), COALESCE(l.url, ''), t.created_at, t.updated_at
		FROM tasks t
		LEFT JOIN distributions d ON d.id = t.distribution_id
		LEFT JOIN contents c ON c.id = d.content_id
		LEFT JOIN content_variants v ON v.id = d.variant_id
		LEFT JOIN social_accounts sa ON sa.id = d.social_account_id
		LEFT JOIN comments cm ON cm.id = t.comment_id
		LEFT JOIN link_usages lu ON lu.id = t.link_usage_id
		LEFT JOIN links l ON l.id = COALESCE(t.link_id, lu.link_id)
		` + where
}

func scanTask(scanner interface{ Scan(...any) error }) (models.Task, error) {
	var task models.Task
	err := scanner.Scan(
		&task.ID, &task.Type, &task.Status, &task.Position, &task.Title,
		&task.DistributionID, &task.ContentID, &task.ContentTitle,
		&task.Platform, &task.AccountHandle, &task.AccountName,
		&task.CommentID, &task.CommentBody,
		&task.LinkID, &task.LinkUsageID, &task.LinkName, &task.LinkURL,
		&task.CreatedAt, &task.UpdatedAt,
	)
	return task, err
}

func (s *Store) ListTasks(ctx context.Context, workspaceID, status string, limit int) ([]models.Task, error) {
	where := `WHERE t.workspace_id = ?`
	args := []any{workspaceID}
	if status == "open" || status == "done" {
		where += ` AND t.status = ?`
		args = append(args, status)
	}
	query := taskQuery(where) + `
		ORDER BY CASE t.status WHEN 'open' THEN 0 ELSE 1 END, t.position, t.created_at, t.id`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := s.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, task)
	}
	return out, rows.Err()
}

func (s *Store) GetTask(ctx context.Context, workspaceID, taskID string) (models.Task, error) {
	row := s.Read.QueryRowContext(ctx, taskQuery(`WHERE t.workspace_id = ? AND t.id = ?`), workspaceID, taskID)
	task, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return task, ErrNotFound
	}
	return task, err
}

func (s *Store) UpdateTaskStatus(ctx context.Context, workspaceID, taskID, status string, now time.Time) error {
	result, err := s.Write.ExecContext(ctx, `
		UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		status, now.UTC().Format(time.RFC3339Nano), taskID, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) ReorderTasks(ctx context.Context, workspaceID string, orderedIDs []string, now time.Time) error {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	seen := map[string]bool{}
	ids := make([]string, 0, len(orderedIDs))
	for _, id := range orderedIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	ts := now.UTC().Format(time.RFC3339Nano)
	for idx, id := range ids {
		result, err := tx.ExecContext(ctx, `
			UPDATE tasks SET position = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			idx+1, ts, id, workspaceID)
		if err != nil {
			return err
		}
		if err := requireOneRow(result); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func insertLinkTaskTx(ctx context.Context, tx *sqlx.Tx, workspaceID, distributionID, commentID, linkUsageID, linkID, title, ts string) error {
	position, err := nextTaskPositionTx(ctx, tx, workspaceID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(title) == "" {
		title = "Link replacement follow-up"
	}
	var commentArg, usageArg, linkArg any
	if commentID != "" {
		commentArg = commentID
	}
	if linkUsageID != "" {
		usageArg = linkUsageID
	}
	if linkID != "" {
		linkArg = linkID
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO tasks (id, workspace_id, type, status, position, title, distribution_id, comment_id, link_usage_id, link_id, created_at, updated_at)
		VALUES (?, ?, 'link', 'open', ?, ?, ?, ?, ?, ?, ?, ?)`,
		uuid.NewString(), workspaceID, position, title, distributionID, commentArg, usageArg, linkArg, ts, ts)
	return err
}
