import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useParams } from "react-router-dom";
import { MediaUploader } from "src/components/MediaUploader/MediaUploader";
import { CommentReplacementModal } from "src/components/Moderation/CommentReplacementModal";
import { ReportIssueModal } from "src/components/Moderation/ReportIssueModal";
import { CopyButton } from "src/components/Shared/CopyButton";
import { MediaPreview } from "src/components/Shared/MediaPreview";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { type ContentItem, type MediaAsset, mediaAssets } from "src/core/content";
import { type DeleteResult, deletionOutcomeMessage } from "src/core/deletion";
import { useErrorMessage, useLocale } from "src/core/i18n";
import type { Comment, DistributionDetail, Link as LinkModel } from "src/core/publishing";
import { formatDateTime, localDateTimeToUtc } from "src/core/time";
import { useTimeZone } from "src/core/timezone";

export function DistributionDetailPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const { locale } = useLocale();
  const { timeZone } = useTimeZone();
  const queryClient = useQueryClient();
  const { distributionId } = useParams();
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [commentModal, setCommentModal] = useState<{ comment: Comment | null } | null>(null);
  const [publishModal, setPublishModal] = useState(false);
  const [reportModal, setReportModal] = useState(false);
  const [commentReplacement, setCommentReplacement] = useState<{
    caseID: string;
    commentID: string;
  } | null>(null);

  const detail = useQuery({
    queryKey: ["distribution", distributionId],
    queryFn: () => apiFetch<DistributionDetail>(`/api/v1/distributions/${distributionId}`),
  });
  const links = useQuery({
    queryKey: ["links"],
    queryFn: () => apiFetch<{ links: LinkModel[] }>("/api/v1/links"),
  });
  const contentID = detail.data?.distribution.content_id;
  const content = useQuery({
    queryKey: ["content", contentID],
    queryFn: () => apiFetch<{ content: ContentItem }>(`/api/v1/contents/${contentID}`),
    enabled: Boolean(contentID),
  });

  const refresh = async () => {
    await queryClient.invalidateQueries({ queryKey: ["distribution", distributionId] });
    await queryClient.invalidateQueries({ queryKey: ["contents"] });
    await queryClient.invalidateQueries({ queryKey: ["content"] });
    await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    await queryClient.invalidateQueries({ queryKey: ["history"] });
    await queryClient.invalidateQueries({ queryKey: ["calendar"] });
    await queryClient.invalidateQueries({ queryKey: ["archive"] });
  };
  const deleteComment = useMutation({
    mutationFn: (id: string) =>
      apiFetch<DeleteResult>(`/api/v1/comments/${id}`, { method: "DELETE" }),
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
  const archiveComment = useMutation({
    mutationFn: (id: string) => apiJSON(`/api/v1/comments/${id}`, "PATCH", { archived: true }),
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
  const updateComment = useMutation({
    mutationFn: ({ id, status }: { id: string; status: "pending" | "done" }) =>
      apiJSON(`/api/v1/comments/${id}`, "PATCH", { status }),
    onSuccess: refresh,
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const updateLinkUsage = useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) =>
      apiJSON(`/api/v1/link-usages/${id}`, "PATCH", { status }),
    onSuccess: refresh,
  });
  const reorder = useMutation({
    mutationFn: (ids: string[]) =>
      apiJSON(`/api/v1/distributions/${distributionId}/comments/order`, "PUT", {
        comment_ids: ids,
      }),
    onSuccess: refresh,
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });

  if (detail.isLoading) return <p>{intl.formatMessage({ id: "common.loading" })}</p>;
  if (detail.isError || !detail.data) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const { distribution, comments, publication_record, moderation } = detail.data;
  const contentItem = content.data?.content;
  const variant = contentItem?.variants.find((item) => item.id === distribution.variant_id);
  const caption = distribution.caption_override ?? variant?.caption ?? "";
  const effectiveMedia = distribution.media_overridden
    ? (distribution.media ?? [])
    : (variant?.media ?? []);
  const moderationCaseForComment = (comment: Comment) => {
    const usageIDs = new Set(comment.links.map((usage) => usage.id));
    return moderation.open_cases.find((item) =>
      item.targets.some(
        (target) =>
          (target.target_type === "comment" && target.entity_id === comment.id) ||
          (target.target_type === "link_usage" && usageIDs.has(target.entity_id)),
      ),
    );
  };

  const moveComment = (index: number, direction: -1 | 1) => {
    const target = index + direction;
    if (target < 0 || target >= comments.length) return;
    const ids = comments.map((item) => item.id);
    [ids[index], ids[target]] = [ids[target], ids[index]];
    reorder.mutate(ids);
  };

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <h2>{intl.formatMessage({ id: "distribution.title" })}</h2>
          <p className="hb-muted">
            {distribution.platform} ·{" "}
            {distribution.account_handle ||
              distribution.account_name ||
              distribution.social_account_id}
          </p>
        </div>
        <div className="hb-actions">
          <Link className="btn btn-secondary" to={`/content/${distribution.content_id}`}>
            {intl.formatMessage({ id: "distribution.back" })}
          </Link>
          {distribution.status === "published" && (
            <Button variant="secondary" onClick={() => setReportModal(true)}>
              {intl.formatMessage({ id: "moderation.reportIssue" })}
            </Button>
          )}
          {!publication_record && (
            <Button onClick={() => setPublishModal(true)}>
              {intl.formatMessage({ id: "distribution.publish" })}
            </Button>
          )}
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

      {moderation.open_cases.length > 0 && (
        <section className="hb-card hb-moderation-banner">
          <h3>{intl.formatMessage({ id: "moderation.banner.title" })}</h3>
          {moderation.open_cases.map((item) => (
            <div key={item.id} className="hb-moderation-banner__case">
              <div>
                <strong>
                  {intl.formatMessage({ id: `moderation.caseType.${item.case_type}` })}
                </strong>{" "}
                · {item.reason_name}
                <div className="hb-muted">
                  {Array.from(
                    new Set(
                      item.targets.map((target) =>
                        intl.formatMessage({ id: `moderation.target.${target.target_type}` }),
                      ),
                    ),
                  ).join(", ")}
                </div>
              </div>
              <div className="hb-actions">
                <Link className="btn btn-sm btn-secondary" to={`/moderation/${item.id}`}>
                  {intl.formatMessage({ id: "moderation.detail.title" })}
                </Link>
                <Link
                  className="btn btn-sm btn-primary"
                  to={`/moderation/cases/${item.id}/replacement?distribution=${distribution.id}`}
                >
                  {intl.formatMessage({ id: "moderation.detail.createReplacement" })}
                </Link>
              </div>
            </div>
          ))}
        </section>
      )}

      {distribution.replaces_distribution_id && (
        <p className="hb-muted">
          {intl.formatMessage({ id: "moderation.sourceIsReplacement" })}:{" "}
          <Link to={`/distributions/${distribution.replaces_distribution_id}`}>
            {distribution.replaces_distribution_id}
          </Link>
        </p>
      )}

      {moderation.replacements.length > 0 && (
        <section className="hb-card">
          <h3>{intl.formatMessage({ id: "moderation.detail.replacements" })}</h3>
          <div className="hb-list">
            {moderation.replacements.map((replacement) => (
              <Link
                key={replacement.id}
                to={`/distributions/${replacement.id}`}
                className="hb-list__row hb-list__link"
              >
                <span>
                  {replacement.platform} ·{" "}
                  {replacement.account_handle || replacement.account_name || replacement.id}
                </span>
                <span className="hb-badge hb-badge--muted">{replacement.status}</span>
              </Link>
            ))}
          </div>
        </section>
      )}

      <section className="hb-card">
        <div className="hb-chip-row">
          <span className={`hb-badge hb-badge--${distribution.status}`}>{distribution.status}</span>
          <code>{distribution.public_code}</code>
          <CopyButton
            value={distribution.public_code}
            label={intl.formatMessage({ id: "content.copyCode" })}
          />
          <span className="hb-badge hb-badge--muted">
            {distribution.planned_date || intl.formatMessage({ id: "content.noDate" })}
          </span>
        </div>
        <div className="hb-card__title-row">
          <h3>{intl.formatMessage({ id: "distribution.caption" })}</h3>
          {caption && (
            <CopyButton
              value={caption}
              label={intl.formatMessage({ id: "distribution.copyCaption" })}
            />
          )}
        </div>
        <p className="hb-pre-line">{caption || "—"}</p>
        <h3>{intl.formatMessage({ id: "distribution.media" })}</h3>
        <div className="hb-media-gallery">
          {effectiveMedia.map((item) => (
            <MediaPreview
              key={item.id}
              src={item.media.url}
              mimeType={item.media.mime_type}
              name={item.media.original_name}
            />
          ))}
        </div>
      </section>

      {publication_record && (
        <section className="hb-card">
          <h3>{intl.formatMessage({ id: "distribution.publishedRecord" })}</h3>
          <dl className="hb-location-list">
            <dt>{intl.formatMessage({ id: "distribution.publishedAt" })}</dt>
            <dd>{formatDateTime(publication_record.published_at, locale, timeZone)}</dd>
            <dt>{intl.formatMessage({ id: "distribution.publicationUrl" })}</dt>
            <dd>{publication_record.url || "—"}</dd>
            <dt>{intl.formatMessage({ id: "distribution.publicationNote" })}</dt>
            <dd>{publication_record.note || "—"}</dd>
            <dt>{intl.formatMessage({ id: "distribution.snapshot" })}</dt>
            <dd className="hb-pre-line">{publication_record.snapshot_caption || "—"}</dd>
          </dl>
        </section>
      )}

      <section className="hb-card">
        <div className="hb-card__title-row">
          <h3>{intl.formatMessage({ id: "distribution.comments" })}</h3>
          <Button size="sm" onClick={() => setCommentModal({ comment: null })}>
            {intl.formatMessage({ id: "distribution.addComment" })}
          </Button>
        </div>
        {comments.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "distribution.noComments" })}</p>
        ) : (
          comments.map((comment, index) => {
            const affected = moderation.affected_comment_ids.includes(comment.id);
            const affectedCase = affected ? moderationCaseForComment(comment) : undefined;
            return (
              <article key={comment.id} className="hb-comment-card">
                <div className="hb-card__title-row">
                  <div className="hb-actions">
                    <span
                      className={`hb-badge hb-badge--${comment.status === "done" ? "active" : "muted"}`}
                    >
                      {intl.formatMessage({
                        id:
                          comment.status === "done"
                            ? "distribution.status.done"
                            : "distribution.status.pending",
                      })}
                    </span>
                    {affected && (
                      <span className="hb-badge hb-badge--danger">
                        {intl.formatMessage({ id: "moderation.badge.deleted" })}
                      </span>
                    )}
                    {comment.overridden && (
                      <span className="hb-badge hb-badge--warning">
                        {intl.formatMessage({ id: "distribution.overriddenComment" })}
                      </span>
                    )}
                    <span className="hb-muted">#{comment.position}</span>
                  </div>
                  <div className="hb-actions">
                    <Button
                      size="sm"
                      variant="secondary"
                      disabled={index === 0 || reorder.isPending}
                      aria-label={intl.formatMessage({ id: "queue.moveUp" })}
                      onClick={() => moveComment(index, -1)}
                    >
                      ↑
                    </Button>
                    <Button
                      size="sm"
                      variant="secondary"
                      disabled={index === comments.length - 1 || reorder.isPending}
                      aria-label={intl.formatMessage({ id: "queue.moveDown" })}
                      onClick={() => moveComment(index, 1)}
                    >
                      ↓
                    </Button>
                  </div>
                </div>
                <div className="hb-card__title-row">
                  <p className="hb-pre-line mb-0">{comment.body || "—"}</p>
                  {comment.body && (
                    <CopyButton
                      value={comment.body}
                      label={intl.formatMessage({ id: "distribution.copyComment" })}
                    />
                  )}
                </div>
                {comment.media.length > 0 && (
                  <div className="hb-media-gallery">
                    {comment.media.map((item) => (
                      <MediaPreview
                        key={item.id}
                        src={item.media.url}
                        mimeType={item.media.mime_type}
                        name={item.media.original_name}
                      />
                    ))}
                  </div>
                )}
                {comment.links.length > 0 && (
                  <div className="hb-comment-links">
                    {comment.links.map((usage) => (
                      <div key={usage.id} className="hb-link-usage-row">
                        <a href={usage.url} target="_blank" rel="noopener noreferrer">
                          {usage.name}
                        </a>
                        {moderation.affected_link_usage_ids.includes(usage.id) && (
                          <span className="hb-badge hb-badge--danger">
                            {intl.formatMessage({ id: "moderation.badge.deleted" })}
                          </span>
                        )}
                        <Form.Select
                          size="sm"
                          value={usage.status}
                          aria-label={intl.formatMessage({ id: "distribution.commentLinks" })}
                          onChange={(event) =>
                            updateLinkUsage.mutate({ id: usage.id, status: event.target.value })
                          }
                        >
                          {["planned", "posted", "missing", "failed_verification"].map((status) => (
                            <option key={status} value={status}>
                              {intl.formatMessage({ id: `distribution.linkStatus.${status}` })}
                            </option>
                          ))}
                        </Form.Select>
                      </div>
                    ))}
                  </div>
                )}
                <div className="hb-actions hb-actions--wrap">
                  <Button
                    size="sm"
                    variant="secondary"
                    onClick={() => setCommentModal({ comment })}
                  >
                    {intl.formatMessage({ id: "common.edit" })}
                  </Button>
                  {affectedCase && (
                    <Button
                      size="sm"
                      variant="secondary"
                      onClick={() =>
                        setCommentReplacement({ caseID: affectedCase.id, commentID: comment.id })
                      }
                    >
                      {intl.formatMessage({ id: "moderation.detail.addReplacementComment" })}
                    </Button>
                  )}
                  <Button
                    size="sm"
                    variant="secondary"
                    onClick={() =>
                      updateComment.mutate({
                        id: comment.id,
                        status: comment.status === "done" ? "pending" : "done",
                      })
                    }
                  >
                    {intl.formatMessage({
                      id:
                        comment.status === "done"
                          ? "distribution.markPending"
                          : "distribution.markDone",
                    })}
                  </Button>
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={archiveComment.isPending}
                    onClick={() => archiveComment.mutate(comment.id)}
                  >
                    {intl.formatMessage({ id: "common.archive" })}
                  </Button>
                  <Button
                    size="sm"
                    variant="danger"
                    disabled={deleteComment.isPending}
                    onClick={() => deleteComment.mutate(comment.id)}
                  >
                    {intl.formatMessage({ id: "common.delete" })}
                  </Button>
                </div>
              </article>
            );
          })
        )}
      </section>

      {commentModal && (
        <CommentModal
          distributionID={distribution.id}
          comment={commentModal.comment}
          links={links.data?.links ?? []}
          onClose={() => setCommentModal(null)}
          onSaved={async () => {
            setCommentModal(null);
            await refresh();
          }}
          errorMessage={errorMessage}
        />
      )}

      {publishModal && (
        <PublishModal
          distributionID={distribution.id}
          onClose={() => setPublishModal(false)}
          onSaved={async () => {
            setPublishModal(false);
            await refresh();
          }}
          errorMessage={errorMessage}
        />
      )}

      {reportModal && (
        <ReportIssueModal distributionId={distribution.id} onClose={() => setReportModal(false)} />
      )}

      {commentReplacement && (
        <CommentReplacementModal
          caseID={commentReplacement.caseID}
          commentID={commentReplacement.commentID}
          onClose={() => setCommentReplacement(null)}
        />
      )}
    </div>
  );
}

function CommentModal({
  distributionID,
  comment,
  links,
  onClose,
  onSaved,
  errorMessage,
}: {
  distributionID: string;
  comment: Comment | null;
  links: LinkModel[];
  onClose: () => void;
  onSaved: () => Promise<void>;
  errorMessage: (code?: string, fallback?: string) => string;
}) {
  const intl = useIntl();
  const [body, setBody] = useState(comment?.body ?? "");
  const [media, setMedia] = useState<MediaAsset[]>(comment ? mediaAssets(comment.media) : []);
  const [linkIDs, setLinkIDs] = useState<string[]>(
    comment?.links.map((usage) => usage.link_id) ?? [],
  );
  const [error, setError] = useState("");
  const save = useMutation({
    mutationFn: () => {
      const payload = {
        body,
        media_ids: media.map((asset) => asset.id),
        link_ids: linkIDs,
      };
      return comment
        ? apiJSON(`/api/v1/comments/${comment.id}`, "PATCH", payload)
        : apiJSON(`/api/v1/distributions/${distributionID}/comments`, "POST", payload);
    },
    onSuccess: onSaved,
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const toggleLink = (id: string) =>
    setLinkIDs((current) =>
      current.includes(id) ? current.filter((item) => item !== id) : [...current, id],
    );
  return (
    <Modal show onHide={onClose} centered size="lg">
      <Form
        onSubmit={(event) => {
          event.preventDefault();
          setError("");
          save.mutate();
        }}
      >
        <Modal.Header closeButton>
          <Modal.Title>
            {intl.formatMessage({
              id: comment ? "distribution.editComment" : "distribution.addComment",
            })}
          </Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {error && <Alert variant="danger">{error}</Alert>}
          <Form.Group className="mb-3" controlId="comment-body">
            <Form.Label>{intl.formatMessage({ id: "distribution.commentBody" })}</Form.Label>
            <Form.Control
              as="textarea"
              rows={4}
              value={body}
              onChange={(event) => setBody(event.target.value)}
            />
          </Form.Group>
          <Form.Group className="mb-3">
            <Form.Label>{intl.formatMessage({ id: "distribution.commentMedia" })}</Form.Label>
            <MediaUploader kind="comment" value={media} onChange={setMedia} />
          </Form.Group>
          <Form.Group className="mb-3">
            <Form.Label>{intl.formatMessage({ id: "distribution.commentLinks" })}</Form.Label>
            <div className="hb-checkbox-list">
              {links
                .filter((link) => !link.archived)
                .map((link) => (
                  <Form.Check
                    key={link.id}
                    type="checkbox"
                    id={`comment-link-${link.id}`}
                    checked={linkIDs.includes(link.id)}
                    onChange={() => toggleLink(link.id)}
                    label={`${link.name} — ${link.url}`}
                  />
                ))}
            </div>
          </Form.Group>
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" type="button" onClick={onClose}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
          <Button type="submit" disabled={save.isPending}>
            {intl.formatMessage({ id: "distribution.saveComment" })}
          </Button>
        </Modal.Footer>
      </Form>
    </Modal>
  );
}

function PublishModal({
  distributionID,
  onClose,
  onSaved,
  errorMessage,
}: {
  distributionID: string;
  onClose: () => void;
  onSaved: () => Promise<void>;
  errorMessage: (code?: string, fallback?: string) => string;
}) {
  const intl = useIntl();
  const { timeZone } = useTimeZone();
  const [publishedAt, setPublishedAt] = useState("");
  const [url, setUrl] = useState("");
  const [note, setNote] = useState("");
  const [error, setError] = useState("");
  const save = useMutation({
    mutationFn: () =>
      apiJSON(`/api/v1/distributions/${distributionID}/publish`, "POST", {
        published_at: publishedAt ? localDateTimeToUtc(publishedAt, timeZone) : "",
        url,
        note,
      }),
    onSuccess: onSaved,
    onError: (err) =>
      setError(
        err instanceof RangeError
          ? intl.formatMessage({ id: "error.invalid_published_at" })
          : err instanceof ApiError
            ? errorMessage(err.code, err.message)
            : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  return (
    <Modal show onHide={onClose} centered>
      <Form
        onSubmit={(event) => {
          event.preventDefault();
          setError("");
          if (publishedAt) {
            try {
              localDateTimeToUtc(publishedAt, timeZone);
            } catch {
              setError(intl.formatMessage({ id: "error.invalid_published_at" }));
              return;
            }
          }
          save.mutate();
        }}
      >
        <Modal.Header closeButton>
          <Modal.Title>{intl.formatMessage({ id: "distribution.publishTitle" })}</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {error && <Alert variant="danger">{error}</Alert>}
          <Form.Group className="mb-3" controlId="publish-time">
            <Form.Label>{intl.formatMessage({ id: "distribution.publishedAt" })}</Form.Label>
            <Form.Control
              type="datetime-local"
              value={publishedAt}
              onChange={(event) => setPublishedAt(event.target.value)}
            />
          </Form.Group>
          <Form.Group className="mb-3" controlId="publish-url">
            <Form.Label>{intl.formatMessage({ id: "distribution.publicationUrl" })}</Form.Label>
            <Form.Control value={url} onChange={(event) => setUrl(event.target.value)} />
          </Form.Group>
          <Form.Group className="mb-3" controlId="publish-note">
            <Form.Label>{intl.formatMessage({ id: "distribution.publicationNote" })}</Form.Label>
            <Form.Control
              as="textarea"
              rows={2}
              value={note}
              onChange={(event) => setNote(event.target.value)}
            />
          </Form.Group>
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" type="button" onClick={onClose}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
          <Button type="submit" disabled={save.isPending}>
            {intl.formatMessage({ id: "distribution.publishSubmit" })}
          </Button>
        </Modal.Footer>
      </Form>
    </Modal>
  );
}
