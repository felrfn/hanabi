import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link as RouterLink } from "react-router-dom";
import { Pagination } from "src/components/Shared/Pagination/Pagination";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { type DeleteResult, deletionOutcomeMessage } from "src/core/deletion";
import { useErrorMessage } from "src/core/i18n";
import type { ModerationCase } from "src/core/moderation";
import type { PaginationInfo } from "src/core/pagination";
import type { Link } from "src/core/publishing";

const PAGE_SIZE = 12;

export function LinksPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState<Link | null>(null);
  const [showCreate, setShowCreate] = useState(false);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState<"active" | "archived" | "all">("active");
  const [sort, setSort] = useState("name_asc");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const links = useQuery({
    queryKey: ["links", "list", page, search, filter, sort],
    queryFn: () =>
      apiFetch<{ links: Link[]; pagination: PaginationInfo }>(
        `/api/v1/links?page=${page}&page_size=${PAGE_SIZE}&filter=${filter}&sort=${sort}&query=${encodeURIComponent(search.trim())}`,
      ),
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
  const refresh = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["links"] }),
      queryClient.invalidateQueries({ queryKey: ["archive"] }),
      queryClient.invalidateQueries({ queryKey: ["tasks"] }),
      queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
    ]);
  };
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
      await refresh();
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
      await refresh();
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const restore = useMutation({
    mutationFn: (link: Link) =>
      apiJSON(`/api/v1/links/${link.id}`, "PATCH", {
        name: link.name,
        url: link.url,
        notes: link.notes,
        archived: false,
      }),
    onSuccess: async () => {
      setError("");
      setNotice(intl.formatMessage({ id: "common.restored" }));
      await refresh();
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
      await refresh();
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const items = links.data?.links ?? [];
  const pagination = links.data?.pagination;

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
      <div className="hb-filter-grid hb-link-filters">
        <Form.Group controlId="links-search">
          <Form.Label>{intl.formatMessage({ id: "links.filter.search" })}</Form.Label>
          <Form.Control
            value={search}
            placeholder={intl.formatMessage({ id: "links.filter.searchPlaceholder" })}
            onChange={(event) => {
              setSearch(event.target.value);
              setPage(1);
            }}
          />
        </Form.Group>
        <Form.Group controlId="links-filter">
          <Form.Label>{intl.formatMessage({ id: "links.filter.status" })}</Form.Label>
          <Form.Select
            value={filter}
            onChange={(event) => {
              setFilter(event.target.value as "active" | "archived" | "all");
              setPage(1);
            }}
          >
            <option value="active">{intl.formatMessage({ id: "links.filter.active" })}</option>
            <option value="archived">{intl.formatMessage({ id: "links.filter.archived" })}</option>
            <option value="all">{intl.formatMessage({ id: "links.filter.all" })}</option>
          </Form.Select>
        </Form.Group>
        <Form.Group controlId="links-sort">
          <Form.Label>{intl.formatMessage({ id: "links.filter.sort" })}</Form.Label>
          <Form.Select
            value={sort}
            onChange={(event) => {
              setSort(event.target.value);
              setPage(1);
            }}
          >
            <option value="name_asc">{intl.formatMessage({ id: "links.sort.nameAsc" })}</option>
            <option value="name_desc">{intl.formatMessage({ id: "links.sort.nameDesc" })}</option>
            <option value="usage_desc">{intl.formatMessage({ id: "links.sort.usageDesc" })}</option>
            <option value="usage_asc">{intl.formatMessage({ id: "links.sort.usageAsc" })}</option>
            <option value="newest">{intl.formatMessage({ id: "links.sort.newest" })}</option>
          </Form.Select>
        </Form.Group>
      </div>
      {links.isError && (
        <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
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
        {items.map((link) => (
          <article key={link.id} className="hb-card">
            <div className="hb-card__title-row">
              <h3>
                <RouterLink to={`/links/${link.id}`} className="hb-card__title-link">
                  {link.name}
                </RouterLink>
              </h3>
              <div className="hb-chip-row">
                {link.archived && (
                  <span className="hb-badge hb-badge--muted">
                    {intl.formatMessage({ id: "links.archivedBadge" })}
                  </span>
                )}
                {affectedLinkIDs.has(link.id) && (
                  <span className="hb-badge hb-badge--warning">
                    {intl.formatMessage({ id: "moderation.badge.affected" })}
                  </span>
                )}
                <span className="hb-badge hb-badge--muted">
                  {intl.formatMessage({ id: "links.usageCount" }, { count: link.usage_count })}
                </span>
              </div>
            </div>
            <p>
              <a href={link.url} target="_blank" rel="noopener noreferrer">
                {link.url}
              </a>
            </p>
            {link.notes && <p className="hb-muted">{link.notes}</p>}
            {(link.usage_locations?.length ?? 0) > 0 && (
              <div className="hb-link-locations">
                {uniqueLocations(link).map((location) => (
                  <span key={location} className="hb-badge hb-badge--muted">
                    {location}
                  </span>
                ))}
              </div>
            )}
            <div className="hb-actions hb-actions--wrap">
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
              {!link.archived ? (
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={archive.isPending}
                  onClick={() => archive.mutate(link)}
                >
                  {intl.formatMessage({ id: "links.archive" })}
                </Button>
              ) : (
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={restore.isPending}
                  onClick={() => restore.mutate(link)}
                >
                  {intl.formatMessage({ id: "common.restore" })}
                </Button>
              )}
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
      {!links.isLoading && items.length === 0 && (
        <p className="hb-muted">{intl.formatMessage({ id: "links.empty" })}</p>
      )}
      {pagination && (
        <Pagination page={pagination.page} totalPages={pagination.total_pages} onChange={setPage} />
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

function uniqueLocations(link: Link) {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const usage of link.usage_locations ?? []) {
    const account = usage.account_handle || usage.account_name || usage.platform || "";
    const label = [account, usage.content_title].filter(Boolean).join(" · ");
    if (label && !seen.has(label)) {
      seen.add(label);
      out.push(label);
    }
  }
  return out.slice(0, 4);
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
