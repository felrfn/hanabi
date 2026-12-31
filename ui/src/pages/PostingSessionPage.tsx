import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { MediaUploader } from "src/components/MediaUploader/MediaUploader";
import { Avatar } from "src/components/Shared/Avatar/Avatar";
import { CopyButton } from "src/components/Shared/CopyButton";
import { MediaPreview } from "src/components/Shared/MediaPreview";
import { ApiError, apiJSON } from "src/core/api";
import {
  type MediaAsset,
  type MediaItem,
  mediaAssets,
  type PostingSession,
  type PostingTarget,
} from "src/core/content";
import { useErrorMessage, useLocale } from "src/core/i18n";
import type { Comment } from "src/core/publishing";
import { formatDateTime, localDateTimeToUtc } from "src/core/time";
import { useTimeZone } from "src/core/timezone";

type Draft = {
  caption: string;
  media: MediaAsset[];
};

export function PostingSessionPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const { locale } = useLocale();
  const { timeZone } = useTimeZone();
  const queryClient = useQueryClient();
  const { contentId } = useParams();
  const [searchParams] = useSearchParams();
  const targetIDs = useMemo(
    () => (searchParams.get("targets") ?? "").split(",").filter(Boolean),
    [searchParams],
  );
  const [drafts, setDrafts] = useState<Record<string, Draft>>({});
  const [publishedAt, setPublishedAt] = useState("");
  const [url, setUrl] = useState("");
  const [note, setNote] = useState("");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  const session = useQuery({
    queryKey: ["posting-session", contentId, targetIDs.join(",")],
    queryFn: () =>
      apiJSON<{ session: PostingSession }>(
        `/api/v1/contents/${contentId}/posting-session`,
        "POST",
        { distribution_ids: targetIDs },
      ),
    enabled: Boolean(contentId && targetIDs.length > 0),
  });

  useEffect(() => {
    if (!session.data) return;
    setDrafts(
      Object.fromEntries(
        session.data.session.targets.map((target) => [
          target.distribution.id,
          { caption: target.caption, media: mediaAssets(target.media) },
        ]),
      ),
    );
  }, [session.data]);

  const refresh = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["posting-session"] }),
      queryClient.invalidateQueries({ queryKey: ["tasks"] }),
      queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
      queryClient.invalidateQueries({ queryKey: ["content"] }),
      queryClient.invalidateQueries({ queryKey: ["contents"] }),
      queryClient.invalidateQueries({ queryKey: ["history"] }),
      queryClient.invalidateQueries({ queryKey: ["calendar"] }),
      queryClient.invalidateQueries({ queryKey: ["archive"] }),
    ]);
  };

  const saveOverrides = async (target: PostingTarget, draft: Draft) => {
    const payload: Record<string, unknown> = {};
    if (draft.caption !== target.caption) {
      payload.caption_override = draft.caption;
    }
    if (!sameMedia(draft.media, target.media)) {
      payload.media_ids = draft.media.map((asset) => asset.id);
    }
    if (Object.keys(payload).length === 0) return;
    await apiJSON(`/api/v1/distributions/${target.distribution.id}`, "PATCH", payload);
  };

  const publishPayload = (distributionIDs: string[]) => {
    let published = "";
    if (publishedAt) {
      published = localDateTimeToUtc(publishedAt, timeZone);
    }
    return {
      distribution_ids: distributionIDs,
      published_at: published,
      url,
      note,
    };
  };

  const handleError = (err: unknown) => {
    if (err instanceof RangeError) {
      setError(intl.formatMessage({ id: "error.invalid_published_at" }));
      return;
    }
    setError(
      err instanceof ApiError
        ? errorMessage(err.code, err.message)
        : intl.formatMessage({ id: "error.generic" }),
    );
  };

  const saveTarget = useMutation({
    mutationFn: async (target: PostingTarget) => {
      await saveOverrides(
        target,
        drafts[target.distribution.id] ?? {
          caption: target.caption,
          media: mediaAssets(target.media),
        },
      );
    },
    onSuccess: async () => {
      setError("");
      setNotice(intl.formatMessage({ id: "common.saved" }));
      await refresh();
    },
    onError: handleError,
  });

  const markOne = useMutation({
    mutationFn: async (target: PostingTarget) => {
      const draft = drafts[target.distribution.id] ?? {
        caption: target.caption,
        media: mediaAssets(target.media),
      };
      await saveOverrides(target, draft);
      return apiJSON(
        `/api/v1/contents/${contentId}/bulk-publish`,
        "POST",
        publishPayload([target.distribution.id]),
      );
    },
    onSuccess: async () => {
      setError("");
      setNotice(intl.formatMessage({ id: "posting.markedOne" }));
      await refresh();
    },
    onError: handleError,
  });

  const markAll = useMutation({
    mutationFn: async (remaining: PostingTarget[]) => {
      for (const target of remaining) {
        const draft = drafts[target.distribution.id] ?? {
          caption: target.caption,
          media: mediaAssets(target.media),
        };
        await saveOverrides(target, draft);
      }
      return apiJSON<{ count: number }>(
        `/api/v1/contents/${contentId}/bulk-publish`,
        "POST",
        publishPayload(remaining.map((target) => target.distribution.id)),
      );
    },
    onSuccess: async (data) => {
      setError("");
      setNotice(intl.formatMessage({ id: "posting.markedAll" }, { count: data.count }));
      await refresh();
    },
    onError: handleError,
  });

  const toggleComment = useMutation({
    mutationFn: ({ id, status }: { id: string; status: "pending" | "done" }) =>
      apiJSON(`/api/v1/comments/${id}`, "PATCH", { status }),
    onSuccess: async () => {
      setError("");
      await refresh();
    },
    onError: handleError,
  });

  if (targetIDs.length === 0) {
    return (
      <div className="hb-page">
        <div className="hb-card hb-empty">
          <p>{intl.formatMessage({ id: "posting.noTargets" })}</p>
          {contentId && (
            <Link className="btn btn-secondary" to={`/content/${contentId}`}>
              {intl.formatMessage({ id: "posting.back" })}
            </Link>
          )}
        </div>
      </div>
    );
  }
  if (session.isLoading) {
    return <p>{intl.formatMessage({ id: "common.loading" })}</p>;
  }
  if (session.isError || !session.data) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const data = session.data.session;
  const remaining = data.targets.filter((target) => target.distribution.stage === "cart");
  const busy = saveTarget.isPending || markOne.isPending || markAll.isPending;

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <p className="hb-muted mb-1">{intl.formatMessage({ id: "posting.description" })}</p>
          <strong>{data.content_title}</strong>
        </div>
        <Link className="btn btn-secondary" to={`/content/${data.content_id}`}>
          {intl.formatMessage({ id: "posting.back" })}
        </Link>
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

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "posting.details" })}</h2>
        <div className="hb-form-grid">
          <Form.Group controlId="posting-published-at">
            <Form.Label>{intl.formatMessage({ id: "distribution.publishedAt" })}</Form.Label>
            <Form.Control
              type="datetime-local"
              value={publishedAt}
              onChange={(event) => setPublishedAt(event.target.value)}
            />
          </Form.Group>
          <Form.Group controlId="posting-url">
            <Form.Label>{intl.formatMessage({ id: "distribution.publicationUrl" })}</Form.Label>
            <Form.Control value={url} onChange={(event) => setUrl(event.target.value)} />
          </Form.Group>
        </div>
        <Form.Group className="mt-3" controlId="posting-note">
          <Form.Label>{intl.formatMessage({ id: "distribution.publicationNote" })}</Form.Label>
          <Form.Control
            as="textarea"
            rows={2}
            value={note}
            onChange={(event) => setNote(event.target.value)}
          />
          <Form.Text>{intl.formatMessage({ id: "posting.sharedHelp" })}</Form.Text>
        </Form.Group>
        {remaining.length > 0 && (
          <div className="hb-form-actions">
            <Button
              disabled={busy}
              onClick={() => {
                try {
                  publishPayload(remaining.map((target) => target.distribution.id));
                } catch (err) {
                  handleError(err);
                  return;
                }
                setError("");
                markAll.mutate(remaining);
              }}
            >
              {intl.formatMessage({ id: "posting.markAll" }, { count: remaining.length })}
            </Button>
          </div>
        )}
      </section>

      {data.targets.map((target) => {
        const draft = drafts[target.distribution.id] ?? {
          caption: target.caption,
          media: mediaAssets(target.media),
        };
        const targetID = target.distribution.id;
        const accountName =
          target.distribution.account_handle ||
          target.distribution.account_name ||
          target.distribution.social_account_id.slice(0, 8);
        return (
          <section key={targetID} className="hb-card hb-posting-target">
            <div className="hb-card__title-row">
              <div className="hb-distribution-row__main">
                <Avatar name={accountName} size={38} />
                <div>
                  <strong>{accountName}</strong>
                  <div className="hb-muted hb-distribution-row__platform">
                    {target.distribution.platform} · <code>{target.distribution.public_code}</code>
                  </div>
                </div>
              </div>
              <span
                className={`hb-badge ${
                  target.distribution.stage === "posted" ? "hb-badge--active" : "hb-badge--muted"
                }`}
              >
                {intl.formatMessage({
                  id:
                    target.distribution.stage === "posted"
                      ? "content.stage.posted"
                      : "content.stage.cart",
                })}
              </span>
            </div>

            <div className="hb-card__title-row mt-3">
              <h3>{intl.formatMessage({ id: "posting.caption" })}</h3>
              <CopyButton
                value={draft.caption}
                label={intl.formatMessage({ id: "distribution.copyCaption" })}
              />
            </div>
            <Form.Control
              as="textarea"
              rows={4}
              value={draft.caption}
              aria-label={intl.formatMessage(
                { id: "posting.captionFor" },
                { account: accountName },
              )}
              onChange={(event) =>
                setDrafts((current) => ({
                  ...current,
                  [targetID]: { ...draft, caption: event.target.value },
                }))
              }
            />

            <h3 className="mt-3">{intl.formatMessage({ id: "posting.media" })}</h3>
            <MediaUploader
              value={draft.media}
              onChange={(media) =>
                setDrafts((current) => ({
                  ...current,
                  [targetID]: { ...draft, media },
                }))
              }
            />

            <PostingComments
              comments={target.comments}
              disabled={toggleComment.isPending}
              onToggle={(comment) =>
                toggleComment.mutate({
                  id: comment.id,
                  status: comment.status === "done" ? "pending" : "done",
                })
              }
            />

            {target.distribution.stage === "posted" ? (
              <div className="hb-posting-target__done">
                <span className="hb-badge hb-badge--active">
                  {intl.formatMessage({ id: "posting.posted" })}
                </span>
                {target.publication_record && (
                  <span className="hb-muted">
                    {formatDateTime(target.publication_record.published_at, locale, timeZone)}
                    {target.publication_record.url ? ` · ${target.publication_record.url}` : ""}
                  </span>
                )}
              </div>
            ) : (
              <div className="hb-actions hb-actions--wrap mt-3">
                <Button
                  variant="secondary"
                  disabled={busy || sameDraft(draft, target)}
                  onClick={() => saveTarget.mutate(target)}
                >
                  {intl.formatMessage({ id: "posting.saveChanges" })}
                </Button>
                <Button
                  disabled={busy}
                  onClick={() => {
                    try {
                      publishPayload([targetID]);
                    } catch (err) {
                      handleError(err);
                      return;
                    }
                    setError("");
                    markOne.mutate(target);
                  }}
                >
                  {intl.formatMessage({ id: "posting.markDone" })}
                </Button>
              </div>
            )}
          </section>
        );
      })}
    </div>
  );
}

function PostingComments({
  comments,
  disabled,
  onToggle,
}: {
  comments: Comment[];
  disabled: boolean;
  onToggle: (comment: Comment) => void;
}) {
  const intl = useIntl();
  return (
    <div className="hb-posting-comments">
      <h3>{intl.formatMessage({ id: "posting.comments" })}</h3>
      {comments.length === 0 ? (
        <p className="hb-muted">{intl.formatMessage({ id: "distribution.noComments" })}</p>
      ) : (
        comments.map((comment) => (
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
                <span className="hb-muted">#{comment.position}</span>
              </div>
              <CopyButton
                value={comment.body}
                label={intl.formatMessage({ id: "distribution.copyComment" })}
              />
            </div>
            <p className="hb-pre-line">{comment.body || "—"}</p>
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
              <div className="hb-chip-row">
                {comment.links.map((usage) => (
                  <a
                    key={usage.id}
                    href={usage.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="hb-badge hb-badge--muted"
                  >
                    {usage.name}
                  </a>
                ))}
              </div>
            )}
            <Button
              size="sm"
              variant="secondary"
              disabled={disabled}
              onClick={() => onToggle(comment)}
            >
              {intl.formatMessage({
                id:
                  comment.status === "done" ? "distribution.markPending" : "distribution.markDone",
              })}
            </Button>
          </article>
        ))
      )}
    </div>
  );
}

function sameMedia(assets: MediaAsset[], items: MediaItem[]) {
  if (assets.length !== items.length) return false;
  return assets.every((asset, index) => asset.id === items[index].media.id);
}

function sameDraft(draft: Draft, target: PostingTarget) {
  return draft.caption === target.caption && sameMedia(draft.media, target.media);
}
