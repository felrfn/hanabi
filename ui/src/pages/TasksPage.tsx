import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { useErrorMessage } from "src/core/i18n";
import type { Task } from "src/core/publishing";

type TaskTab = "open" | "done";

export function TasksPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const [tab, setTab] = useState<TaskTab>("open");
  const [error, setError] = useState("");
  const tasks = useQuery({
    queryKey: ["tasks", tab],
    queryFn: () => apiFetch<{ tasks: Task[] }>(`/api/v1/tasks?status=${tab}`),
  });
  const refresh = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["tasks"] }),
      queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
      queryClient.invalidateQueries({ queryKey: ["contents"] }),
      queryClient.invalidateQueries({ queryKey: ["content"] }),
    ]);
  };
  const updateStatus = useMutation({
    mutationFn: ({ id, status }: { id: string; status: TaskTab }) =>
      apiJSON(`/api/v1/tasks/${id}`, "PATCH", { status }),
    onSuccess: async () => {
      setError("");
      await refresh();
    },
    onError: (err) => setError(taskError(intl, errorMessage, err)),
  });
  const reorder = useMutation({
    mutationFn: (taskIds: string[]) =>
      apiJSON<{ tasks: Task[] }>("/api/v1/tasks/order", "PUT", { task_ids: taskIds }),
    onSuccess: refresh,
    onError: (err) => setError(taskError(intl, errorMessage, err)),
  });
  const items = tasks.data?.tasks ?? [];
  const moveTask = (index: number, direction: -1 | 1) => {
    const target = index + direction;
    if (target < 0 || target >= items.length) return;
    const ids = items.map((item) => item.id);
    [ids[index], ids[target]] = [ids[target], ids[index]];
    reorder.mutate(ids);
  };

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <p className="hb-muted">{intl.formatMessage({ id: "tasks.description" })}</p>
      </div>
      <div className="hb-tabs" role="tablist">
        {(
          [
            ["open", "tasks.tabs.open"],
            ["done", "tasks.tabs.done"],
          ] as [TaskTab, string][]
        ).map(([key, label]) => (
          <button
            key={key}
            type="button"
            role="tab"
            aria-selected={tab === key}
            className={tab === key ? "is-active" : ""}
            onClick={() => {
              setTab(key);
              setError("");
            }}
          >
            {intl.formatMessage({ id: label })}
          </button>
        ))}
      </div>
      {error && (
        <Alert variant="danger" dismissible onClose={() => setError("")}>
          {error}
        </Alert>
      )}
      {tasks.isError && (
        <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
      )}
      {items.length === 0 ? (
        <div className="hb-card hb-empty">
          <p>{intl.formatMessage({ id: "tasks.empty" })}</p>
        </div>
      ) : (
        <div className="hb-list">
          {items.map((task, index) => (
            <TaskRow
              key={task.id}
              task={task}
              canMoveUp={tab === "open" && index > 0 && !reorder.isPending}
              canMoveDown={tab === "open" && index < items.length - 1 && !reorder.isPending}
              pending={updateStatus.isPending}
              onMoveUp={() => moveTask(index, -1)}
              onMoveDown={() => moveTask(index, 1)}
              onToggle={() =>
                updateStatus.mutate({ id: task.id, status: tab === "open" ? "done" : "open" })
              }
            />
          ))}
        </div>
      )}
    </div>
  );
}

function TaskRow({
  task,
  canMoveUp,
  canMoveDown,
  pending,
  onMoveUp,
  onMoveDown,
  onToggle,
}: {
  task: Task;
  canMoveUp: boolean;
  canMoveDown: boolean;
  pending: boolean;
  onMoveUp: () => void;
  onMoveDown: () => void;
  onToggle: () => void;
}) {
  const intl = useIntl();
  const title = task.content_title || task.title || intl.formatMessage({ id: "content.untitled" });
  const account =
    task.account_handle ||
    task.account_name ||
    (task.distribution_id ? task.distribution_id.slice(0, 8) : "");
  const target =
    task.distribution_id && task.distribution_id !== ""
      ? `/distributions/${task.distribution_id}`
      : task.content_id && task.content_id !== ""
        ? `/content/${task.content_id}`
        : "";
  const description =
    task.type === "comment"
      ? task.comment_body || task.title
      : task.type === "link"
        ? task.link_name || task.link_url || task.title
        : task.title;
  return (
    <article className="hb-list__row hb-task-row">
      <div className="hb-task-row__main">
        <span className={`hb-badge hb-task-type hb-task-type--${task.type}`}>
          {intl.formatMessage({ id: `tasks.type.${task.type}` })}
        </span>
        <div>
          {target ? (
            <Link to={target} className="hb-list__link hb-task-row__title">
              {title}
            </Link>
          ) : (
            <strong>{title}</strong>
          )}
          <div className="hb-muted">
            {[task.platform, account].filter(Boolean).join(" · ")}
            {description && description !== title ? ` · ${description}` : ""}
          </div>
        </div>
      </div>
      <div className="hb-actions">
        {task.status === "open" && (
          <>
            <Button
              size="sm"
              variant="secondary"
              disabled={!canMoveUp}
              aria-label={intl.formatMessage({ id: "queue.moveUp" })}
              title={intl.formatMessage({ id: "queue.moveUp" })}
              onClick={onMoveUp}
            >
              ↑
            </Button>
            <Button
              size="sm"
              variant="secondary"
              disabled={!canMoveDown}
              aria-label={intl.formatMessage({ id: "queue.moveDown" })}
              title={intl.formatMessage({ id: "queue.moveDown" })}
              onClick={onMoveDown}
            >
              ↓
            </Button>
          </>
        )}
        <Button size="sm" disabled={pending} onClick={onToggle}>
          {intl.formatMessage({
            id: task.status === "open" ? "tasks.markDone" : "tasks.reopen",
          })}
        </Button>
      </div>
    </article>
  );
}

function taskError(
  intl: ReturnType<typeof useIntl>,
  errorMessage: (code?: string, fallback?: string) => string,
  err: unknown,
) {
  return err instanceof ApiError
    ? errorMessage(err.code, err.message)
    : intl.formatMessage({ id: "error.generic" });
}
