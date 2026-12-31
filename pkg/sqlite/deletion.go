package sqlite

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/felrfn/hanabi/pkg/deletion"
)

type deleteSpec struct {
	table      string
	archivable bool
	referenced func(context.Context, *sqlx.Tx) (bool, error)
	cleanup    func(context.Context, *sqlx.Tx) error
}

func (s *Store) deleteOrArchive(ctx context.Context, workspaceID, id string, spec deleteSpec, now time.Time) (deletion.Outcome, error) {
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var count int
	if err := tx.GetContext(ctx, &count,
		fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE id = ? AND workspace_id = ?`, spec.table),
		id, workspaceID); err != nil {
		return "", err
	}
	if count == 0 {
		return "", ErrNotFound
	}

	referenced, err := spec.referenced(ctx, tx)
	if err != nil {
		return "", err
	}
	ts := now.UTC().Format(time.RFC3339Nano)
	if referenced {
		if !spec.archivable {
			return "", errors.New("referenced row cannot be archived")
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`
			UPDATE %s SET archived_at = COALESCE(archived_at, ?), updated_at = ?
			WHERE id = ? AND workspace_id = ?`, spec.table),
			ts, ts, id, workspaceID); err != nil {
			return "", err
		}
		if err := tx.Commit(); err != nil {
			return "", err
		}
		return deletion.Archived, nil
	}

	if spec.cleanup != nil {
		if err := spec.cleanup(ctx, tx); err != nil {
			return "", err
		}
	}
	result, err := tx.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE id = ? AND workspace_id = ?`, spec.table),
		id, workspaceID)
	if err != nil {
		return "", err
	}
	if err := requireOneRow(result); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return deletion.Deleted, nil
}

func existsTx(ctx context.Context, tx *sqlx.Tx, query string, args ...any) (bool, error) {
	var exists int
	if err := tx.GetContext(ctx, &exists, query, args...); err != nil {
		return false, err
	}
	return exists == 1, nil
}
