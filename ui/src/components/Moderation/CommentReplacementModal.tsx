import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { MediaUploader } from "src/components/MediaUploader/MediaUploader";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { type MediaAsset, mediaAssets } from "src/core/content";
import { useErrorMessage } from "src/core/i18n";
import type { CommentReplacementPreview } from "src/core/moderation";
import type { Link as LinkModel } from "src/core/publishing";

export function CommentReplacementModal({
  caseID,
  commentID,
  onClose,
  onSaved,
}: {
  caseID: string;
  commentID?: string;
  onClose: () => void;
  onSaved?: () => void;
}) {
  const intl = useIntl();
  const queryClient = useQueryClient();
  const preview = useQuery({
    queryKey: ["comment-replacement-preview", caseID, commentID],
    queryFn: () => {
      const params = new URLSearchParams();
      if (commentID) params.set("comment_id", commentID);
      const suffix = params.toString() ? `?${params.toString()}` : "";
      return apiFetch<{ preview: CommentReplacementPreview }>(
        `/api/v1/moderation/cases/${caseID}/comment-replacement-preview${suffix}`,
      );
    },
  });
  if (preview.isLoading) {
    return (
      <Modal show onHide={onClose} centered>
        <Modal.Body>{intl.formatMessage({ id: "common.loading" })}</Modal.Body>
      </Modal>
    );
  }
  if (preview.isError || !preview.data) {
    return (
      <Modal show onHide={onClose} centered>
        <Modal.Body>
          <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
          <Button variant="secondary" onClick={onClose}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
        </Modal.Body>
      </Modal>
    );
  }
  return (
    <CommentReplacementForm
      preview={preview.data.preview}
      onClose={onClose}
      onSaved={async () => {
        await queryClient.invalidateQueries({ queryKey: ["distribution"] });
        await queryClient.invalidateQueries({ queryKey: ["moderation-case"] });
        await queryClient.invalidateQueries({ queryKey: ["moderation-cases"] });
        await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
        onSaved?.();
        onClose();
      }}
    />
  );
}

function CommentReplacementForm({
  preview,
  onClose,
  onSaved,
}: {
  preview: CommentReplacementPreview;
  onClose: () => void;
  onSaved: () => Promise<void>;
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const [body, setBody] = useState(preview.body);
  const [media, setMedia] = useState<MediaAsset[]>(mediaAssets(preview.media));
  const [linkIDs, setLinkIDs] = useState<string[]>(preview.link_ids);
  const [error, setError] = useState("");
  const links = useQuery({
    queryKey: ["links"],
    queryFn: () => apiFetch<{ links: LinkModel[] }>("/api/v1/links"),
  });
  useEffect(() => {
    setBody(preview.body);
    setMedia(mediaAssets(preview.media));
    setLinkIDs(preview.link_ids);
  }, [preview]);
  const save = useMutation({
    mutationFn: () =>
      apiJSON(`/api/v1/distributions/${preview.distribution_id}/comments`, "POST", {
        body,
        media_ids: media.map((asset) => asset.id),
        link_ids: linkIDs,
        replaces_comment_id: preview.source_comment_id,
      }),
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
            {intl.formatMessage({ id: "moderation.commentReplacement.title" })}
          </Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {preview.targeted && (
            <Alert variant="warning">
              {intl.formatMessage({ id: "moderation.commentReplacement.targeted" })}
            </Alert>
          )}
          {error && <Alert variant="danger">{error}</Alert>}
          <Form.Group className="mb-3" controlId="replacement-comment-body">
            <Form.Label>
              {intl.formatMessage({ id: "distribution.commentBody" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              as="textarea"
              rows={4}
              value={body}
              onChange={(event) => setBody(event.target.value)}
              required={media.length === 0}
            />
          </Form.Group>
          <Form.Group className="mb-3">
            <Form.Label>{intl.formatMessage({ id: "distribution.commentMedia" })}</Form.Label>
            <MediaUploader kind="comment" value={media} onChange={setMedia} />
          </Form.Group>
          <Form.Group className="mb-3">
            <Form.Label>{intl.formatMessage({ id: "distribution.commentLinks" })}</Form.Label>
            <div className="hb-checkbox-list">
              {(links.data?.links ?? [])
                .filter((link) => !link.archived || linkIDs.includes(link.id))
                .map((link) => (
                  <Form.Check
                    key={link.id}
                    type="checkbox"
                    id={`replacement-comment-link-${link.id}`}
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
            {intl.formatMessage({ id: "moderation.commentReplacement.save" })}
          </Button>
        </Modal.Footer>
      </Form>
    </Modal>
  );
}
