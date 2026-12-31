import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link as RouterLink, useParams } from "react-router-dom";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { useErrorMessage, useLocale } from "src/core/i18n";
import type {
  LinkDetail,
  LinkReplacementPreview,
  LinkReplacementResult,
  LinkUsage,
} from "src/core/publishing";
import { formatDateTime } from "src/core/time";
import { useTimeZone } from "src/core/timezone";

export function LinkDetailPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const { locale } = useLocale();
  const { timeZone } = useTimeZone();
  const queryClient = useQueryClient();
  const { linkId } = useParams();
  const [mode, setMode] = useState<"existing" | "new">("existing");
  const [targetID, setTargetID] = useState("");
  const [newName, setNewName] = useState("");
  const [newUrl, setNewUrl] = useState("");
  const [newNotes, setNewNotes] = useState("");
  const [preview, setPreview] = useState<LinkReplacementPreview | null>(null);
  const [selectedUsageIDs, setSelectedUsageIDs] = useState<string[]>([]);
  const [result, setResult] = useState<LinkReplacementResult | null>(null);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const detail = useQuery({
    queryKey: ["link", linkId],
    queryFn: () => apiFetch<LinkDetail>(`/api/v1/links/${linkId}`),
  });
  const activeLinks = useQuery({
    queryKey: ["links", "active-options"],
    queryFn: () =>
      apiFetch<{ links: LinkDetail["link"][] }>("/api/v1/links?filter=active&sort=name_asc"),
  });
  const candidates = (activeLinks.data?.links ?? []).filter((link) => link.id !== linkId);
  useEffect(() => {
    if (!targetID && candidates.length > 0) {
      setTargetID(candidates[0].id);
    }
  }, [candidates, targetID]);

  const payload = () => {
    if (mode === "existing") {
      return { new_link_id: targetID };
    }
    return { new_link: { name: newName, url: newUrl, notes: newNotes } };
  };
  const previewMutation = useMutation({
    mutationFn: () =>
      apiJSON<{ preview: LinkReplacementPreview }>(
        `/api/v1/links/${linkId}/replacement-preview`,
        "POST",
        payload(),
      ),
    onSuccess: (data) => {
      setError("");
      setResult(null);
      setNotice("");
      setPreview(data.preview);
      setSelectedUsageIDs(data.preview.usages.map((usage) => usage.id));
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const replaceMutation = useMutation({
    mutationFn: () =>
      apiJSON<{ result: LinkReplacementResult }>(`/api/v1/links/${linkId}/replace`, "POST", {
        ...payload(),
        usage_ids: selectedUsageIDs,
      }),
    onSuccess: async (data) => {
      setError("");
      setPreview(null);
      setResult(data.result);
      setNotice(
        intl.formatMessage(
          { id: "links.replacement.applied" },
          { applied: data.result.applied_count, tasks: data.result.task_count },
        ),
      );
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["link"] }),
        queryClient.invalidateQueries({ queryKey: ["links"] }),
        queryClient.invalidateQueries({ queryKey: ["archive"] }),
        queryClient.invalidateQueries({ queryKey: ["tasks"] }),
        queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
        queryClient.invalidateQueries({ queryKey: ["history"] }),
        queryClient.invalidateQueries({ queryKey: ["distribution"] }),
        queryClient.invalidateQueries({ queryKey: ["content"] }),
      ]);
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const toggleUsage = (id: string) =>
    setSelectedUsageIDs((current) =>
      current.includes(id) ? current.filter((item) => item !== id) : [...current, id],
    );

  if (detail.isLoading) return <p>{intl.formatMessage({ id: "common.loading" })}</p>;
  if (detail.isError || !detail.data) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const { link, usages, replacements } = detail.data;

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <h2>{link.name}</h2>
          <p className="hb-muted mb-1">
            <a href={link.url} target="_blank" rel="noopener noreferrer">
              {link.url}
            </a>
          </p>
          {link.notes && <p className="hb-muted">{link.notes}</p>}
        </div>
        <div className="hb-actions">
          {link.archived && (
            <span className="hb-badge hb-badge--muted">
              {intl.formatMessage({ id: "links.archivedBadge" })}
            </span>
          )}
          <span className="hb-badge hb-badge--muted">
            {intl.formatMessage({ id: "links.usageCount" }, { count: usages.length })}
          </span>
          <RouterLink className="btn btn-secondary" to="/links">
            {intl.formatMessage({ id: "links.back" })}
          </RouterLink>
        </div>
      </div>
      {notice && (
        <Alert variant="success" dismissible onClose={() => setNotice("")}>
          {notice}
          {result && (
            <>
              {" "}
              <RouterLink to={`/links/${result.new_link_id}`}>
                {intl.formatMessage({ id: "links.replacement.openNew" })}
              </RouterLink>
            </>
          )}
        </Alert>
      )}
      {error && (
        <Alert variant="danger" dismissible onClose={() => setError("")}>
          {error}
        </Alert>
      )}

      <section className="hb-card">
        <h3>{intl.formatMessage({ id: "links.detail.usages" })}</h3>
        {usages.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "links.detail.noUsages" })}</p>
        ) : (
          <UsageGroups usages={usages} />
        )}
      </section>

      <section className="hb-card">
        <h3>{intl.formatMessage({ id: "links.replacement.title" })}</h3>
        <p className="hb-muted">{intl.formatMessage({ id: "links.replacement.help" })}</p>
        <div className="hb-form-grid">
          <Form.Group controlId="replacement-mode">
            <Form.Label>{intl.formatMessage({ id: "links.replacement.source" })}</Form.Label>
            <Form.Select
              value={mode}
              onChange={(event) => {
                setMode(event.target.value as "existing" | "new");
                setPreview(null);
                setSelectedUsageIDs([]);
              }}
            >
              <option value="existing">
                {intl.formatMessage({ id: "links.replacement.useExisting" })}
              </option>
              <option value="new">
                {intl.formatMessage({ id: "links.replacement.createNew" })}
              </option>
            </Form.Select>
          </Form.Group>
          {mode === "existing" ? (
            <Form.Group controlId="replacement-link-id">
              <Form.Label>{intl.formatMessage({ id: "links.replacement.targetLink" })}</Form.Label>
              <Form.Select
                value={targetID}
                onChange={(event) => {
                  setTargetID(event.target.value);
                  setPreview(null);
                  setSelectedUsageIDs([]);
                }}
              >
                {candidates.length === 0 && (
                  <option value="">
                    {intl.formatMessage({ id: "links.replacement.noActiveLinks" })}
                  </option>
                )}
                {candidates.map((candidate) => (
                  <option key={candidate.id} value={candidate.id}>
                    {candidate.name} — {candidate.url}
                  </option>
                ))}
              </Form.Select>
            </Form.Group>
          ) : (
            <>
              <Form.Group controlId="replacement-link-name">
                <Form.Label>{intl.formatMessage({ id: "links.form.name" })}</Form.Label>
                <Form.Control
                  value={newName}
                  onChange={(event) => setNewName(event.target.value)}
                />
              </Form.Group>
              <Form.Group controlId="replacement-link-url">
                <Form.Label>{intl.formatMessage({ id: "links.form.url" })}</Form.Label>
                <Form.Control value={newUrl} onChange={(event) => setNewUrl(event.target.value)} />
              </Form.Group>
              <Form.Group controlId="replacement-link-notes">
                <Form.Label>{intl.formatMessage({ id: "links.form.notes" })}</Form.Label>
                <Form.Control
                  value={newNotes}
                  onChange={(event) => setNewNotes(event.target.value)}
                />
              </Form.Group>
            </>
          )}
        </div>
        <div className="hb-form-actions">
          <Button
            variant="secondary"
            disabled={
              previewMutation.isPending ||
              (mode === "existing" ? !targetID : !newName.trim() || !newUrl.trim())
            }
            onClick={() => previewMutation.mutate()}
          >
            {intl.formatMessage({ id: "links.replacement.preview" })}
          </Button>
        </div>

        {preview && (
          <div className="hb-link-preview">
            <h4>{intl.formatMessage({ id: "links.replacement.previewTitle" })}</h4>
            <p>
              <strong>{preview.old_link.name}</strong> → <strong>{preview.new_link.name}</strong>{" "}
              <span className="hb-muted">{preview.new_link.url}</span>
            </p>
            <p className="hb-muted">
              {intl.formatMessage({ id: "links.replacement.previewHelp" })}
            </p>
            {preview.usages.length === 0 ? (
              <p className="hb-muted">{intl.formatMessage({ id: "links.detail.noUsages" })}</p>
            ) : (
              <div className="hb-replacement-usages">
                {preview.usages.map((usage) => {
                  const posted = isPostedUsage(usage);
                  return (
                    <div key={usage.id} className="hb-replacement-usage">
                      <Form.Check
                        type="checkbox"
                        id={`replacement-usage-${usage.id}`}
                        checked={selectedUsageIDs.includes(usage.id)}
                        onChange={() => toggleUsage(usage.id)}
                        aria-label={intl.formatMessage(
                          { id: "links.replacement.selectUsage" },
                          {
                            title:
                              usage.content_title || intl.formatMessage({ id: "content.untitled" }),
                            account: usage.account_handle || usage.account_name || "",
                          },
                        )}
                      />
                      <span>
                        <strong>
                          {usage.content_title || intl.formatMessage({ id: "content.untitled" })}
                        </strong>
                        <span className="hb-muted">
                          {" "}
                          · {usage.platform} · {usage.account_handle || usage.account_name}
                        </span>
                        <span className="hb-pre-line hb-replacement-usage__body">
                          {usage.comment_body || "—"}
                        </span>
                      </span>
                      <span
                        className={`hb-badge ${posted ? "hb-badge--warning" : "hb-badge--muted"}`}
                      >
                        {intl.formatMessage({
                          id: posted
                            ? "links.replacement.actionCommentTask"
                            : "links.replacement.actionApply",
                        })}
                      </span>
                    </div>
                  );
                })}
              </div>
            )}
            <div className="hb-form-actions">
              <Button disabled={replaceMutation.isPending} onClick={() => replaceMutation.mutate()}>
                {intl.formatMessage({ id: "links.replacement.apply" })}
              </Button>
            </div>
          </div>
        )}
      </section>

      <section className="hb-card">
        <h3>{intl.formatMessage({ id: "links.detail.history" })}</h3>
        {replacements.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "links.detail.noHistory" })}</p>
        ) : (
          <div className="hb-list">
            {replacements.map((item) => (
              <div key={item.id} className="hb-list__row hb-link-history-row">
                <div>
                  <RouterLink to={`/links/${item.old_link_id}`}>{item.old_link_name}</RouterLink>
                  {" → "}
                  <RouterLink to={`/links/${item.new_link_id}`}>{item.new_link_name}</RouterLink>
                  <div className="hb-muted">
                    {formatDateTime(item.created_at, locale, timeZone)} · {item.created_by} ·{" "}
                    {intl.formatMessage(
                      { id: "links.replacement.historyCounts" },
                      { applied: item.applied_count, tasks: item.task_count },
                    )}
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}

function UsageGroups({ usages }: { usages: LinkUsage[] }) {
  const intl = useIntl();
  const groups = new Map<string, LinkUsage[]>();
  for (const usage of usages) {
    const label = [
      usage.platform,
      usage.account_handle || usage.account_name || usage.distribution_id,
    ]
      .filter(Boolean)
      .join(" · ");
    const list = groups.get(label) ?? [];
    list.push(usage);
    groups.set(label, list);
  }
  return (
    <div className="hb-link-usage-groups">
      {Array.from(groups.entries()).map(([label, items]) => (
        <section key={label} className="hb-link-usage-group">
          <h4>{label}</h4>
          <div className="hb-list">
            {items.map((usage) => (
              <div key={usage.id} className="hb-list__row">
                <div>
                  <strong>
                    {usage.content_title || intl.formatMessage({ id: "content.untitled" })}
                  </strong>
                  <div className="hb-muted">
                    #{usage.comment_position ?? "—"} · {usage.comment_body || "—"}
                  </div>
                  <div className="hb-chip-row">
                    <span className="hb-badge hb-badge--muted">
                      {intl.formatMessage({
                        id: `distribution.linkStatus.${usage.status}`,
                        defaultMessage: usage.status,
                      })}
                    </span>
                    {usage.comment_status && (
                      <span
                        className={`hb-badge ${
                          usage.comment_status === "done" ? "hb-badge--active" : "hb-badge--muted"
                        }`}
                      >
                        {intl.formatMessage({
                          id:
                            usage.comment_status === "done"
                              ? "distribution.status.done"
                              : "distribution.status.pending",
                        })}
                      </span>
                    )}
                    {usage.comment_archived && (
                      <span className="hb-badge hb-badge--muted">
                        {intl.formatMessage({ id: "links.usageArchivedComment" })}
                      </span>
                    )}
                  </div>
                </div>
                {usage.distribution_id && (
                  <RouterLink
                    className="btn btn-sm btn-secondary"
                    to={`/distributions/${usage.distribution_id}`}
                  >
                    {intl.formatMessage({ id: "common.open" })}
                  </RouterLink>
                )}
              </div>
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}

function isPostedUsage(usage: LinkUsage) {
  return usage.comment_status === "done" || usage.status === "posted";
}
