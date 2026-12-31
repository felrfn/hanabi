package tasks

import (
	"context"
	"errors"
	"strings"
	"time"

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

type Service struct {
	store *sqlite.Store
}

func NewService(store *sqlite.Store) *Service {
	return &Service{store: store}
}

func (s *Service) List(ctx context.Context, workspaceID, status string, limit int) ([]models.Task, error) {
	status = strings.TrimSpace(status)
	if status != "" && status != "open" && status != "done" {
		return nil, invalid("invalid_task_status", "status", "task status must be open or done")
	}
	return s.store.ListTasks(ctx, workspaceID, status, limit)
}

type UpdateInput struct {
	Status *string `json:"status"`
	Done   *bool   `json:"done"`
}

func (s *Service) Update(ctx context.Context, workspaceID, actor, taskID string, input UpdateInput) (models.Task, error) {
	current, err := s.store.GetTask(ctx, workspaceID, taskID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Task{}, invalid("not_found", "", "task not found")
		}
		return models.Task{}, err
	}
	status := current.Status
	if input.Status != nil {
		status = strings.TrimSpace(*input.Status)
	}
	if input.Done != nil {
		if *input.Done {
			status = "done"
		} else {
			status = "open"
		}
	}
	if status != "open" && status != "done" {
		return models.Task{}, invalid("invalid_task_status", "status", "task status must be open or done")
	}
	if err := s.store.UpdateTaskStatus(ctx, workspaceID, taskID, status, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Task{}, invalid("not_found", "", "task not found")
		}
		return models.Task{}, err
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "task.updated", "task", taskID, map[string]any{"status": status})
	return s.store.GetTask(ctx, workspaceID, taskID)
}

func (s *Service) Reorder(ctx context.Context, workspaceID, actor string, orderedIDs []string) ([]models.Task, error) {
	if len(orderedIDs) == 0 {
		return nil, invalid("invalid_task_order", "task_ids", "task order cannot be empty")
	}
	if err := s.store.ReorderTasks(ctx, workspaceID, orderedIDs, time.Now()); err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return nil, invalid("task_not_found", "task_ids", "task not found")
		}
		return nil, invalid("invalid_task_order", "task_ids", err.Error())
	}
	_ = s.store.LogActivity(ctx, workspaceID, actor, "tasks.reordered", "task", "", map[string]any{"task_ids": orderedIDs})
	return s.store.ListTasks(ctx, workspaceID, "", 0)
}
