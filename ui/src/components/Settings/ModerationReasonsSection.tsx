import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { useErrorMessage } from "src/core/i18n";
import type { ModerationReasonCategory } from "src/core/moderation";

export function ModerationReasonsSection() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const [newName, setNewName] = useState("");
  const [editingID, setEditingID] = useState("");
  const [editName, setEditName] = useState("");
  const [error, setError] = useState("");
  const categories = useQuery({
    queryKey: ["moderation-categories"],
    queryFn: () =>
      apiFetch<{ categories: ModerationReasonCategory[] }>("/api/v1/moderation/categories"),
  });
  const create = useMutation({
    mutationFn: () =>
      apiJSON<{ category: ModerationReasonCategory }>("/api/v1/moderation/categories", "POST", {
        name: newName,
      }),
    onSuccess: async () => {
      setNewName("");
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["moderation-categories"] });
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const update = useMutation({
    mutationFn: (payload: { id: string; name: string; archived: boolean }) =>
      apiJSON(`/api/v1/moderation/categories/${payload.id}`, "PATCH", {
        name: payload.name,
        archived: payload.archived,
      }),
    onSuccess: async () => {
      setEditingID("");
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["moderation-categories"] });
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });

  return (
    <section className="hb-card">
      <h2>{intl.formatMessage({ id: "settings.moderation.section" })}</h2>
      <p className="hb-muted">{intl.formatMessage({ id: "settings.moderation.help" })}</p>
      {error && <Alert variant="danger">{error}</Alert>}
      <ul className="hb-list">
        {(categories.data?.categories ?? []).map((category) => (
          <li key={category.id} className="hb-list__row">
            {editingID === category.id ? (
              <Form.Control
                size="sm"
                value={editName}
                onChange={(event) => setEditName(event.target.value)}
                aria-label={intl.formatMessage({ id: "moderation.category.name" })}
              />
            ) : (
              <span>
                {category.name}{" "}
                {category.archived && (
                  <span className="hb-badge hb-badge--muted">
                    {intl.formatMessage({ id: "moderation.category.archived" })}
                  </span>
                )}
              </span>
            )}
            <div className="hb-actions">
              {editingID === category.id ? (
                <>
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={!editName.trim() || update.isPending}
                    onClick={() =>
                      update.mutate({
                        id: category.id,
                        name: editName,
                        archived: category.archived,
                      })
                    }
                  >
                    {intl.formatMessage({ id: "common.save" })}
                  </Button>
                  <Button size="sm" variant="ghost" onClick={() => setEditingID("")}>
                    {intl.formatMessage({ id: "common.cancel" })}
                  </Button>
                </>
              ) : (
                <>
                  <Button
                    size="sm"
                    variant="secondary"
                    onClick={() => {
                      setEditingID(category.id);
                      setEditName(category.name);
                    }}
                  >
                    {intl.formatMessage({ id: "moderation.category.edit" })}
                  </Button>
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={update.isPending}
                    onClick={() =>
                      update.mutate({
                        id: category.id,
                        name: category.name,
                        archived: !category.archived,
                      })
                    }
                  >
                    {intl.formatMessage({
                      id: category.archived
                        ? "moderation.category.restore"
                        : "moderation.category.archive",
                    })}
                  </Button>
                </>
              )}
            </div>
          </li>
        ))}
      </ul>
      <div className="hb-toolbar mt-3">
        <Form.Control
          value={newName}
          placeholder={intl.formatMessage({ id: "moderation.category.name" })}
          aria-label={intl.formatMessage({ id: "moderation.category.name" })}
          onChange={(event) => setNewName(event.target.value)}
        />
        <Button
          className="mt-2"
          disabled={!newName.trim() || create.isPending}
          onClick={() => create.mutate()}
        >
          {intl.formatMessage({ id: "moderation.category.add" })}
        </Button>
      </div>
    </section>
  );
}
