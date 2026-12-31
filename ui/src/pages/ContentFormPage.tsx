import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useNavigate, useParams } from "react-router-dom";
import { MediaUploader } from "src/components/MediaUploader/MediaUploader";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { type ContentItem, type MediaAsset, mediaAssets } from "src/core/content";
import { useErrorMessage } from "src/core/i18n";

export function ContentFormPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { contentId } = useParams();
  const editing = Boolean(contentId);
  const content = useQuery({
    queryKey: ["content", contentId],
    queryFn: () => apiFetch<{ content: ContentItem }>(`/api/v1/contents/${contentId}`),
    enabled: editing,
  });
  const [title, setTitle] = useState("");
  const [caption, setCaption] = useState("");
  const [notes, setNotes] = useState("");
  const [media, setMedia] = useState<MediaAsset[]>([]);

  useEffect(() => {
    if (!content.data) return;
    const item = content.data.content;
    setTitle(item.title);
    setCaption(item.caption);
    setNotes(item.notes);
    setMedia(mediaAssets(item.media));
  }, [content.data]);

  const save = useMutation({
    mutationFn: () => {
      const payload = {
        title,
        caption,
        notes,
        media_ids: media.map((asset) => asset.id),
      };
      return editing
        ? apiJSON<{ content: ContentItem }>(`/api/v1/contents/${contentId}`, "PATCH", payload)
        : apiJSON<{ content: ContentItem }>("/api/v1/contents", "POST", payload);
    },
    onSuccess: async (data) => {
      await queryClient.invalidateQueries({ queryKey: ["contents"] });
      await queryClient.invalidateQueries({ queryKey: ["content", data.content.id] });
      navigate(`/content/${data.content.id}`);
    },
  });

  const submit = (event: FormEvent) => {
    event.preventDefault();
    save.mutate();
  };
  const error = save.error instanceof ApiError ? save.error : null;

  return (
    <div className="hb-page hb-narrow">
      <div className="hb-page__header">
        <h2>
          {intl.formatMessage({
            id: editing ? "content.form.editTitle" : "content.form.createTitle",
          })}
        </h2>
        <Link
          className="hb-back-link"
          to={editing && contentId ? `/content/${contentId}` : "/content"}
          aria-label={intl.formatMessage({ id: "common.cancel" })}
          title={intl.formatMessage({ id: "common.cancel" })}
        >
          ←
        </Link>
      </div>
      <Form className="hb-card" onSubmit={submit}>
        {error && <Alert variant="danger">{errorMessage(error.code, error.message)}</Alert>}
        <Form.Group className="mb-3" controlId="content-title">
          <Form.Label>
            {intl.formatMessage({ id: "content.form.title" })}
            <RequiredMark />
          </Form.Label>
          <Form.Control value={title} onChange={(event) => setTitle(event.target.value)} required />
        </Form.Group>
        <Form.Group className="mb-3" controlId="content-caption">
          <Form.Label>{intl.formatMessage({ id: "content.form.caption" })}</Form.Label>
          <Form.Control
            as="textarea"
            rows={6}
            value={caption}
            onChange={(event) => setCaption(event.target.value)}
          />
        </Form.Group>
        <Form.Group className="mb-3" controlId="content-notes">
          <Form.Label>{intl.formatMessage({ id: "content.form.notes" })}</Form.Label>
          <Form.Control
            as="textarea"
            rows={3}
            value={notes}
            onChange={(event) => setNotes(event.target.value)}
          />
        </Form.Group>
        <Form.Group className="mb-3">
          <Form.Label>{intl.formatMessage({ id: "content.form.media" })}</Form.Label>
          <MediaUploader value={media} onChange={setMedia} />
        </Form.Group>
        <div className="hb-form-actions">
          <Button type="submit" disabled={save.isPending}>
            {intl.formatMessage({
              id: save.isPending ? "content.form.saving" : "content.form.save",
            })}
          </Button>
        </div>
      </Form>
    </div>
  );
}
