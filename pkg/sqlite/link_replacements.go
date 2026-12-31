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

	"github.com/felrfn/hanabi/pkg/models"
)

func (s *Store) linkUsages(ctx context.Context, workspaceID, linkID string) ([]models.LinkUsage, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT lu.id, lu.comment_id, lu.link_id, l.name, l.url, lu.status,
		       d.id, d.content_id, ct.title, v.platform, sa.handle, sa.display_name,
		       cm.body, cm.status, cm.position, cm.archived_at IS NOT NULL
		FROM link_usages lu
		JOIN links l ON l.id = lu.link_id
		JOIN comments cm ON cm.id = lu.comment_id
		JOIN distributions d ON d.id = cm.distribution_id
		JOIN contents ct ON ct.id = d.content_id
		JOIN content_variants v ON v.id = d.variant_id
		JOIN social_accounts sa ON sa.id = d.social_account_id
		WHERE lu.link_id = ? AND cm.workspace_id = ?
		ORDER BY v.platform, COALESCE(sa.handle, sa.display_name), ct.title, cm.position, lu.created_at, lu.id`,
		linkID, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.LinkUsage, 0)
	for rows.Next() {
		var usage models.LinkUsage
		var archived int
		if err := rows.Scan(
			&usage.ID, &usage.CommentID, &usage.LinkID, &usage.Name, &usage.URL, &usage.Status,
			&usage.DistributionID, &usage.ContentID, &usage.ContentTitle, &usage.Platform,
			&usage.AccountHandle, &usage.AccountName,
			&usage.CommentBody, &usage.CommentStatus, &usage.CommentPosition, &archived,
		); err != nil {
			return nil, err
		}
		usage.CommentArchived = archived == 1
		out = append(out, usage)
	}
	return out, rows.Err()
}

func (s *Store) ListLinksPage(ctx context.Context, workspaceID, filter, query, sort string, limit, offset int) ([]models.Link, int, error) {
	where := ` WHERE l.workspace_id = ?`
	args := []any{workspaceID}
	switch filter {
	case "active":
		where += ` AND l.archived_at IS NULL`
	case "archived":
		where += ` AND l.archived_at IS NOT NULL`
	}
	if search := strings.ToLower(strings.TrimSpace(query)); search != "" {
		where += ` AND (LOWER(l.name) LIKE ? OR LOWER(l.url) LIKE ? OR LOWER(l.notes) LIKE ?)`
		like := "%" + search + "%"
		args = append(args, like, like, like)
	}
	var total int
	if err := s.Read.GetContext(ctx, &total, `SELECT COUNT(*) FROM links l`+where, args...); err != nil {
		return nil, 0, err
	}
	usageCount := `(SELECT COUNT(*) FROM link_usages lu JOIN comments c ON c.id = lu.comment_id WHERE lu.link_id = l.id AND c.archived_at IS NULL)`
	order := ` ORDER BY l.archived_at IS NOT NULL, l.name, l.id`
	switch sort {
	case "name_desc":
		order = ` ORDER BY l.name DESC, l.id`
	case "usage_desc":
		order = ` ORDER BY ` + usageCount + ` DESC, l.name, l.id`
	case "usage_asc":
		order = ` ORDER BY ` + usageCount + ` ASC, l.name, l.id`
	case "newest":
		order = ` ORDER BY l.created_at DESC, l.name, l.id`
	case "name_asc":
		order = ` ORDER BY l.name, l.id`
	}
	querySQL := `
		SELECT l.id, l.name, l.url, l.notes, l.archived_at IS NOT NULL, ` + usageCount + `
		FROM links l` + where + order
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
	links := make([]models.Link, 0)
	for rows.Next() {
		var link models.Link
		var archived int
		if err := rows.Scan(&link.ID, &link.Name, &link.URL, &link.Notes, &archived, &link.UsageCount); err != nil {
			return nil, 0, err
		}
		link.Archived = archived == 1
		link.UsageLocations = make([]models.LinkUsage, 0)
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for i := range links {
		usages, err := s.linkUsages(ctx, workspaceID, links[i].ID)
		if err != nil {
			return nil, 0, err
		}
		links[i].UsageLocations = usages
		links[i].UsageCount = len(usages)
	}
	return links, total, nil
}

func (s *Store) GetLink(ctx context.Context, workspaceID, linkID string) (models.Link, error) {
	var link models.Link
	var archived int
	err := s.Read.QueryRowContext(ctx, `
		SELECT id, name, url, notes, archived_at IS NOT NULL
		FROM links WHERE id = ? AND workspace_id = ?`, linkID, workspaceID).
		Scan(&link.ID, &link.Name, &link.URL, &link.Notes, &archived)
	if errors.Is(err, sql.ErrNoRows) {
		return link, ErrNotFound
	}
	if err != nil {
		return link, err
	}
	link.Archived = archived == 1
	usages, err := s.linkUsages(ctx, workspaceID, linkID)
	if err != nil {
		return link, err
	}
	link.UsageLocations = usages
	link.UsageCount = len(usages)
	return link, nil
}

func (s *Store) LinkUsagesForLink(ctx context.Context, workspaceID, linkID string) ([]models.LinkUsage, error) {
	return s.linkUsages(ctx, workspaceID, linkID)
}

func (s *Store) ListLinkReplacements(ctx context.Context, workspaceID, linkID string) ([]models.LinkReplacement, error) {
	rows, err := s.Read.QueryContext(ctx, `
		SELECT r.id, r.old_link_id, r.new_link_id, o.name, o.url, n.name, n.url,
		       r.applied_count, r.task_count, r.details, r.created_by, r.created_at
		FROM link_replacements r
		JOIN links o ON o.id = r.old_link_id
		JOIN links n ON n.id = r.new_link_id
		WHERE r.workspace_id = ? AND (r.old_link_id = ? OR r.new_link_id = ?)
		ORDER BY r.created_at DESC, r.id DESC`, workspaceID, linkID, linkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.LinkReplacement, 0)
	for rows.Next() {
		var item models.LinkReplacement
		var detailsJSON string
		if err := rows.Scan(
			&item.ID, &item.OldLinkID, &item.NewLinkID, &item.OldLinkName, &item.OldLinkURL,
			&item.NewLinkName, &item.NewLinkURL, &item.AppliedCount, &item.TaskCount,
			&detailsJSON, &item.CreatedBy, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		item.Details = make([]models.LinkReplacementDetail, 0)
		_ = json.Unmarshal([]byte(detailsJSON), &item.Details)
		out = append(out, item)
	}
	return out, rows.Err()
}

type LinkReplacementRecord struct {
	ID           string
	WorkspaceID  string
	OldLinkID    string
	NewLinkID    string
	NewLinkName  string
	NewLinkURL   string
	NewLinkNotes string
	UsageIDs     []string
	CreatedBy    string
	Now          time.Time
}

type LinkReplacementResult struct {
	ID           string
	NewLinkID    string
	AppliedCount int
	TaskCount    int
}

func (s *Store) ApplyLinkReplacement(ctx context.Context, rec LinkReplacementRecord) (LinkReplacementResult, error) {
	ts := rec.Now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return LinkReplacementResult{}, err
	}
	defer tx.Rollback()

	var oldName string
	var oldArchived int
	err = tx.QueryRowContext(ctx, `
		SELECT name, archived_at IS NOT NULL FROM links WHERE id = ? AND workspace_id = ?`,
		rec.OldLinkID, rec.WorkspaceID).Scan(&oldName, &oldArchived)
	if errors.Is(err, sql.ErrNoRows) {
		return LinkReplacementResult{}, ErrNotFound
	}
	if err != nil {
		return LinkReplacementResult{}, err
	}

	newLinkID := strings.TrimSpace(rec.NewLinkID)
	if newLinkID == "" {
		newLinkID = uuid.NewString()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO links (id, workspace_id, name, url, notes, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			newLinkID, rec.WorkspaceID, rec.NewLinkName, rec.NewLinkURL, rec.NewLinkNotes, ts, ts); err != nil {
			return LinkReplacementResult{}, err
		}
	} else {
		var active int
		if err := tx.GetContext(ctx, &active, `
			SELECT COUNT(*) FROM links
			WHERE id = ? AND workspace_id = ? AND archived_at IS NULL`, newLinkID, rec.WorkspaceID); err != nil {
			return LinkReplacementResult{}, err
		}
		if active == 0 {
			return LinkReplacementResult{}, ErrNotFound
		}
	}
	var newLinkName string
	if err := tx.GetContext(ctx, &newLinkName, `SELECT name FROM links WHERE id = ?`, newLinkID); err != nil {
		return LinkReplacementResult{}, err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT lu.id, lu.comment_id, lu.status, cm.distribution_id, cm.body, cm.status
		FROM link_usages lu
		JOIN comments cm ON cm.id = lu.comment_id
		WHERE lu.link_id = ? AND cm.workspace_id = ?
		ORDER BY cm.distribution_id, cm.position, lu.created_at, lu.id`, rec.OldLinkID, rec.WorkspaceID)
	if err != nil {
		return LinkReplacementResult{}, err
	}
	type usageInfo struct {
		id, commentID, usageStatus, distributionID, body, commentStatus string
	}
	usages := make([]usageInfo, 0)
	byID := map[string]usageInfo{}
	for rows.Next() {
		var item usageInfo
		if err := rows.Scan(&item.id, &item.commentID, &item.usageStatus, &item.distributionID, &item.body, &item.commentStatus); err != nil {
			_ = rows.Close()
			return LinkReplacementResult{}, err
		}
		usages = append(usages, item)
		byID[item.id] = item
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return LinkReplacementResult{}, err
	}
	_ = rows.Close()
	selected := rec.UsageIDs
	if len(selected) == 0 {
		selected = make([]string, 0, len(usages))
		for _, item := range usages {
			selected = append(selected, item.id)
		}
	}
	details := make([]models.LinkReplacementDetail, 0, len(selected))
	appliedCount, taskCount := 0, 0
	seen := map[string]bool{}
	for _, usageID := range selected {
		if seen[usageID] {
			continue
		}
		seen[usageID] = true
		info, ok := byID[usageID]
		if !ok {
			return LinkReplacementResult{}, fmt.Errorf("link usage %s does not belong to this link", usageID)
		}
		posted := info.commentStatus == "done" || info.usageStatus == "posted"
		if posted {
			mediaRows, err := tx.QueryContext(ctx, `
				SELECT media_id FROM comment_media_items WHERE comment_id = ? ORDER BY position`, info.commentID)
			if err != nil {
				return LinkReplacementResult{}, err
			}
			var mediaIDs []string
			for mediaRows.Next() {
				var id string
				if err := mediaRows.Scan(&id); err != nil {
					_ = mediaRows.Close()
					return LinkReplacementResult{}, err
				}
				mediaIDs = append(mediaIDs, id)
			}
			if err := mediaRows.Err(); err != nil {
				_ = mediaRows.Close()
				return LinkReplacementResult{}, err
			}
			_ = mediaRows.Close()
			var maxPos sql.NullInt64
			if err := tx.GetContext(ctx, &maxPos, `SELECT MAX(position) FROM comments WHERE distribution_id = ?`, info.distributionID); err != nil {
				return LinkReplacementResult{}, err
			}
			position := 1
			if maxPos.Valid {
				position = int(maxPos.Int64) + 1
			}
			newCommentID := uuid.NewString()
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO comments
				(id, workspace_id, distribution_id, body, position, status, overridden, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, 'pending', 1, ?, ?)`,
				newCommentID, rec.WorkspaceID, info.distributionID, info.body, position, ts, ts); err != nil {
				return LinkReplacementResult{}, err
			}
			if err := replaceListedMediaTx(ctx, tx, "comment_media_items", "comment_id", newCommentID, mediaIDs); err != nil {
				return LinkReplacementResult{}, err
			}
			newUsageID := uuid.NewString()
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO link_usages (id, comment_id, link_id, status, created_at, updated_at)
				VALUES (?, ?, ?, 'planned', ?, ?)`, newUsageID, newCommentID, newLinkID, ts, ts); err != nil {
				return LinkReplacementResult{}, err
			}
			if err := insertLinkTaskTx(ctx, tx, rec.WorkspaceID, info.distributionID, newCommentID, newUsageID, newLinkID,
				"Follow-up comment for "+newLinkName, ts); err != nil {
				return LinkReplacementResult{}, err
			}
			taskCount++
			details = append(details, models.LinkReplacementDetail{
				UsageID: info.id, CommentID: info.commentID, DistributionID: info.distributionID,
				Action: "comment_task", NewCommentID: newCommentID,
			})
		} else {
			var existingID string
			err := tx.GetContext(ctx, &existingID, `
				SELECT id FROM link_usages WHERE comment_id = ? AND link_id = ?`, info.commentID, newLinkID)
			if err == nil {
				if _, err := tx.ExecContext(ctx, `DELETE FROM link_usages WHERE id = ?`, info.id); err != nil {
					return LinkReplacementResult{}, err
				}
				if _, err := tx.ExecContext(ctx, `
					UPDATE link_usages SET status = 'planned', updated_at = ? WHERE id = ?`, ts, existingID); err != nil {
					return LinkReplacementResult{}, err
				}
			} else if errors.Is(err, sql.ErrNoRows) {
				if _, err := tx.ExecContext(ctx, `
					UPDATE link_usages SET link_id = ?, status = 'planned', updated_at = ? WHERE id = ?`,
					newLinkID, ts, info.id); err != nil {
					return LinkReplacementResult{}, err
				}
			} else {
				return LinkReplacementResult{}, err
			}
			appliedCount++
			details = append(details, models.LinkReplacementDetail{
				UsageID: info.id, CommentID: info.commentID, DistributionID: info.distributionID,
				Action: "applied",
			})
		}
	}
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return LinkReplacementResult{}, err
	}
	replacementID := rec.ID
	if replacementID == "" {
		replacementID = uuid.NewString()
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO link_replacements
		(id, workspace_id, old_link_id, new_link_id, applied_count, task_count, details, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		replacementID, rec.WorkspaceID, rec.OldLinkID, newLinkID, appliedCount, taskCount,
		string(detailsJSON), rec.CreatedBy, ts); err != nil {
		return LinkReplacementResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE links SET archived_at = COALESCE(archived_at, ?), updated_at = ?
		WHERE id = ? AND workspace_id = ?`, ts, ts, rec.OldLinkID, rec.WorkspaceID); err != nil {
		return LinkReplacementResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return LinkReplacementResult{}, err
	}
	return LinkReplacementResult{ID: replacementID, NewLinkID: newLinkID, AppliedCount: appliedCount, TaskCount: taskCount}, nil
}
