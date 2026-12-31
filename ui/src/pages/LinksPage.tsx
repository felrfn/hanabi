import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { type DeleteResult, deletionOutcomeMessage } from "src/core/deletion";
import { useErrorMessage } from "src/core/i18n";
import type { ModerationCase } from "src/core/moderation";
import type { Link } from "src/core/publishing";

export function LinksPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState<Link | null>(null);
  const [showCreate, setShowCreate] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const links = useQuery({
    queryKey: ["links"],
    queryFn: () => apiFetch<{ links: Link[] }>("/api/v1/links"),
  });
  const moderationCases = useQuery({
    queryKey: ["moderation-cases"],
    queryFn: () => apiFetch<{ cases: ModerationCase[] }>("/api/v1/moderation/cases?status=open"),
  });
  const affectedLinkIDs = new Set<string>();
  for (const item of moderationCases.data?.cases ?? []) {
    for (const target of item.targets) {
      if (target.target_type !== "link_usage") continue;
      const snapshot = target.snapshot as {
        link_usage?: { link_id?: string };
      };
      if (snapshot.link_usage?.link_id) affectedLinkIDs.add(snapshot.link_usage.link_id);
    }
  }
  const save = useMutation({
    mutationFn: (input: {
      id?: string;
      name: string;
      url: string;
      notes: string;
      archived: boolean;
    }) => {
      const { id, ...body } = input;
      return id
        ? apiJSON(`/api/v1/links/${id}`, "PATCH", body)
        : apiJSON("/api/v1/links", "POST", body);
    },
    onSuccess: async () => {
      setError("");
      setEditing(null);
      setShowCreate(false);
      await queryClient.invalidateQueries({ queryKey: ["links"] });
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const archive = useMutation({
    mutationFn: (link: Link) =>
      apiJSON(`/api/v1/links/${link.id}`, "PATCH", {
        name: link.name,
        url: link.url,
        notes: link.notes,
        archived: true,
      }),
    onSuccess: async () => {
      setError("");
      setNotice(intl.formatMessage({ id: "common.archived" }));
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["links"] }),
        queryClient.invalidateQueries({ queryKey: ["archive"] }),
      ]);
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const remove = useMutation({
    mutationFn: (id: string) => apiFetch<DeleteResult>(`/api/v1/links/${id}`, { method: "DELETE" }),
    onSuccess: async (result) => {
      setError("");
      setNotice(deletionOutcomeMessage(intl, result.outcome));
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["links"] }),
        queryClient.invalidateQueries({ queryKey: ["archive"] }),
      ]);
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const activeLinks = (links.data?.links ?? []).filter((link) => !link.archived);

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <p className="hb-muted">{intl.formatMessage({ id: "links.description" })}</p>
        </div>
      </div>
      {notice && (
        <Alert variant="success" dismissible onClose={() => setNotice("")}>
          {notice}
        </Alert>
      )}
      {error && (
        <Alert variant="danger" dismissible onClose={() => setError("")}>
          {error}
        </Alert>
      )}
      <div className="hb-account-grid">
        <button
          type="button"
          className="hb-card hb-create-card"
          onClick={() => {
            setError("");
            setShowCreate(true);
          }}
        >
          <span className="hb-create-card__plus" aria-hidden="true">
            +
          </span>
          <span>{intl.formatMessage({ id: "links.create" })}</span>
        </button>
        {activeLinks.map((link) => (
          <article key={link.id} className="hb-card">
            <div className="hb-card__title-row">
              <h3>{link.name}</h3>
              {affectedLinkIDs.has(link.id) && (
                <span className="hb-badge hb-badge--warning">
                  {intl.formatMessage({ id: "moderation.badge.affected" })}
                </span>
              )}
            </div>
            <p>
              <a href={link.url} target="_blank" rel="noopener noreferrer">
                {link.url}
              </a>
            </p>
            {link.notes && <p className="hb-muted">{link.notes}</p>}
            <div className="hb-actions">
              <Button
                size="sm"
                variant="secondary"
                onClick={() => {
                  setError("");
                  setEditing(link);
                }}
              >
                {intl.formatMessage({ id: "common.edit" })}
              </Button>
              <Button
                size="sm"
                variant="secondary"
                disabled={archive.isPending}
                onClick={() => archive.mutate(link)}
              >
                {intl.formatMessage({ id: "links.archive" })}
              </Button>
              <Button
                size="sm"
                variant="danger"
                disabled={remove.isPending}
                onClick={() => remove.mutate(link.id)}
              >
                {intl.formatMessage({ id: "common.delete" })}
              </Button>
            </div>
          </article>
        ))}
      </div>
      {activeLinks.length === 0 && (
        <p className="hb-muted">{intl.formatMessage({ id: "links.empty" })}</p>
      )}
      {(showCreate || editing) && (
        <LinkModal
          link={editing}
          onClose={() => {
            setEditing(null);
            setShowCreate(false);
          }}
          onSave={(input) => {
            setError("");
            save.mutate(input);
          }}
          pending={save.isPending}
          serverError={error}
        />
      )}
    </div>
  );
}

function LinkModal({
  link,
  onClose,
  onSave,
  pending,
  serverError,
}: {
  link: Link | null;
  onClose: () => void;
  onSave: (input: {
    id?: string;
    name: string;
    url: string;
    notes: string;
    archived: boolean;
  }) => void;
  pending: boolean;
  serverError: string;
}) {
  const intl = useIntl();
  const [name, setName] = useState(link?.name ?? "");
  const [url, setUrl] = useState(link?.url ?? "");
  const [notes, setNotes] = useState(link?.notes ?? "");
  const [archived, setArchived] = useState(link?.archived ?? false);
  const [invalid, setInvalid] = useState("");
  const submit = (event: FormEvent) => {
    event.preventDefault();
    setInvalid("");
    if (!name.trim() || !/^https?:\/\//i.test(url.trim())) {
      setInvalid(intl.formatMessage({ id: "error.invalid_link_url" }));
      return;
    }
    onSave({ id: link?.id, name, url, notes, archived });
  };
  return (
    <Modal show onHide={onClose} centered>
      <Form onSubmit={submit}>
        <Modal.Header closeButton>
          <Modal.Title>
            {intl.formatMessage({
              id: link ? "links.form.editTitle" : "links.form.createTitle",
            })}
          </Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {(invalid || serverError) && <Alert variant="danger">{invalid || serverError}</Alert>}
          <Form.Group className="mb-3" controlId="link-name">
            <Form.Label>{intl.formatMessage({ id: "links.form.name" })}</Form.Label>
            <Form.Control value={name} onChange={(event) => setName(event.target.value)} required />
          </Form.Group>
          <Form.Group className="mb-3" controlId="link-url">
            <Form.Label>{intl.formatMessage({ id: "links.form.url" })}</Form.Label>
            <Form.Control value={url} onChange={(event) => setUrl(event.target.value)} required />
          </Form.Group>
          <Form.Group className="mb-3" controlId="link-notes">
            <Form.Label>{intl.formatMessage({ id: "links.form.notes" })}</Form.Label>
            <Form.Control
              as="textarea"
              rows={3}
              value={notes}
              onChange={(event) => setNotes(event.target.value)}
            />
          </Form.Group>
          {link && (
            <Form.Check
              type="checkbox"
              id="link-archived"
              checked={archived}
              onChange={(event) => setArchived(event.target.checked)}
              label={intl.formatMessage({ id: "links.form.archived" })}
            />
          )}
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" type="button" onClick={onClose}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
          <Button type="submit" disabled={pending}>
            {intl.formatMessage({ id: "links.form.save" })}
          </Button>
        </Modal.Footer>
      </Form>
    </Modal>
  );
}
