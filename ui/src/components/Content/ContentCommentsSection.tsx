import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { MediaUploader } from "src/components/MediaUploader/MediaUploader";
import { MediaPreview } from "src/components/Shared/MediaPreview";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import {
  type ContentComment,
  type ContentItem,
  type MediaAsset,
  mediaAssets,
} from "src/core/content";
import { useErrorMessage } from "src/core/i18n";
import type { Link } from "src/core/publishing";

export function ContentCommentsSection({
  content,
  onChanged,
}: {
  content: ContentItem;
  onChanged: () => Promise<void>;
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState<ContentComment | null | undefined>(undefined);
  const [error, setError] = useState("");
  const links = useQuery({
    queryKey: ["links"],
    queryFn: () => apiFetch<{ links: Link[] }>("/api/v1/links"),
  });
  const remove = useMutation({
    mutationFn: (commentID: string) =>
      apiJSON(`/api/v1/contents/${content.id}/comments/${commentID}`, "DELETE", undefined),
    onSuccess: async () => {
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["links"] });
      await onChanged();
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });

  return (
    <section className="hb-card hb-post-editor">
      <div className="hb-card__title-row">
        <div>
          <h3>{intl.formatMessage({ id: "content.comments.title" })}</h3>
          <p className="hb-muted mb-0">{intl.formatMessage({ id: "content.comments.help" })}</p>
        </div>
      </div>
      {error && <Alert variant="danger">{error}</Alert>}
      {content.comments.length === 0 ? (
        <p className="hb-muted">{intl.formatMessage({ id: "content.comments.empty" })}</p>
      ) : (
        content.comments.map((comment) => (
          <article key={comment.id} className="hb-comment-card">
            <div className="hb-card__title-row">
              <span className="hb-muted">#{comment.position}</span>
              <div className="hb-actions">
                <Button size="sm" variant="secondary" onClick={() => setEditing(comment)}>
                  {intl.formatMessage({ id: "common.edit" })}
                </Button>
                <Button
                  size="sm"
                  variant="danger"
                  disabled={remove.isPending}
                  onClick={() => remove.mutate(comment.id)}
                >
                  {intl.formatMessage({ id: "common.delete" })}
                </Button>
              </div>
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
                {comment.links.map((link) => (
                  <a
                    key={link.link_id}
                    className="hb-badge hb-badge--muted"
                    href={link.url}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    {link.name}
                  </a>
                ))}
              </div>
            )}
          </article>
        ))
      )}
      <button type="button" className="hb-add-comment-box" onClick={() => setEditing(null)}>
        <span className="hb-create-card__plus" aria-hidden="true">
          +
        </span>
        <span>{intl.formatMessage({ id: "content.comments.addBox" })}</span>
      </button>
      {editing !== undefined && (
        <CommentModal
          contentID={content.id}
          comment={editing}
          links={links.data?.links ?? []}
          onClose={() => setEditing(undefined)}
          onSaved={async () => {
            setEditing(undefined);
            await onChanged();
          }}
        />
      )}
    </section>
  );
}

function CommentModal({
  contentID,
  comment,
  links,
  onClose,
  onSaved,
}: {
  contentID: string;
  comment: ContentComment | null;
  links: Link[];
  onClose: () => void;
  onSaved: () => Promise<void>;
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const [body, setBody] = useState(comment?.body ?? "");
  const [media, setMedia] = useState<MediaAsset[]>(comment ? mediaAssets(comment.media) : []);
  const [linkIDs, setLinkIDs] = useState<string[]>(
    comment?.links.map((link) => link.link_id) ?? [],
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
        ? apiJSON(`/api/v1/contents/${contentID}/comments/${comment.id}`, "PATCH", payload)
        : apiJSON(`/api/v1/contents/${contentID}/comments`, "POST", payload);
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
              id: comment ? "content.comments.edit" : "content.comments.add",
            })}
          </Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {error && <Alert variant="danger">{error}</Alert>}
          <Form.Group className="mb-3" controlId="content-comment-body">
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
                .filter((link) => !link.archived || linkIDs.includes(link.id))
                .map((link) => (
                  <Form.Check
                    key={link.id}
                    type="checkbox"
                    id={`content-comment-link-${link.id}`}
                    checked={linkIDs.includes(link.id)}
                    onChange={() => toggleLink(link.id)}
                    label={`${link.name} - ${link.url}`}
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
            {intl.formatMessage({ id: "common.save" })}
          </Button>
        </Modal.Footer>
      </Form>
    </Modal>
  );
}
