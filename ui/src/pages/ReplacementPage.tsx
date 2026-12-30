import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { MediaUploader } from "src/components/MediaUploader/MediaUploader";
import { MediaPreview } from "src/components/Shared/MediaPreview";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import type { AccountProfile } from "src/core/accounts";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import type { Distribution } from "src/core/content";
import { type ContentItem, type MediaAsset, mediaAssets } from "src/core/content";
import { useErrorMessage } from "src/core/i18n";
import type { ModerationCase, ModerationTarget, ReplacementPreview } from "src/core/moderation";

export function ReplacementPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { caseId } = useParams();
  const [searchParams] = useSearchParams();
  const sourceDistributionID = searchParams.get("distribution") ?? "";
  const [accountID, setAccountID] = useState("");
  const [variantChoice, setVariantChoice] = useState("new");
  const [caption, setCaption] = useState("");
  const [media, setMedia] = useState<MediaAsset[]>([]);
  const [plannedDate, setPlannedDate] = useState("");
  const [error, setError] = useState("");
  const [initialized, setInitialized] = useState(false);

  const preview = useQuery({
    queryKey: ["replacement-preview", caseId, sourceDistributionID],
    queryFn: () => {
      const params = new URLSearchParams({ case_id: caseId ?? "" });
      if (sourceDistributionID) params.set("distribution_id", sourceDistributionID);
      return apiFetch<{ preview: ReplacementPreview }>(
        `/api/v1/moderation/replacements/preview?${params.toString()}`,
      );
    },
  });
  const moderationCase = useQuery({
    queryKey: ["moderation-case", caseId],
    queryFn: () => apiFetch<{ case: ModerationCase }>(`/api/v1/moderation/cases/${caseId}`),
  });
  const profiles = useQuery({
    queryKey: ["profiles"],
    queryFn: () => apiFetch<{ profiles: AccountProfile[] }>("/api/v1/accounts"),
  });
  const contentID = preview.data?.preview.content_id;
  const content = useQuery({
    queryKey: ["content", contentID],
    queryFn: () => apiFetch<{ content: ContentItem }>(`/api/v1/contents/${contentID}`),
    enabled: Boolean(contentID),
  });
  const activeAccounts = (profiles.data?.profiles ?? []).flatMap((profile) =>
    profile.social_accounts
      .filter((account) => !account.archived && account.platform_status === "active")
      .map((account) => ({ ...account, profileName: profile.name })),
  );
  const selectedAccount = activeAccounts.find((account) => account.id === accountID);
  const selectedAccountID = selectedAccount?.id;
  const platformVariants = useMemo(
    () =>
      (content.data?.content.variants ?? []).filter(
        (variant) => variant.platform === selectedAccount?.platform,
      ),
    [content.data, selectedAccount?.platform],
  );

  useEffect(() => {
    if (!preview.data || initialized) return;
    const value = preview.data.preview;
    setCaption(value.clean_caption);
    setMedia(mediaAssets(value.clean_media));
    setInitialized(true);
  }, [initialized, preview.data]);

  useEffect(() => {
    if (!selectedAccountID) return;
    if (platformVariants.length > 0) {
      setVariantChoice(platformVariants[0].id);
    } else {
      setVariantChoice("new");
    }
  }, [platformVariants, selectedAccountID]);

  const save = useMutation({
    mutationFn: (queue: boolean) =>
      apiJSON<{ distribution: Distribution }>(
        `/api/v1/moderation/cases/${caseId}/replacements`,
        "POST",
        {
          source_distribution_id:
            sourceDistributionID || preview.data?.preview.source_distribution_id,
          social_account_id: accountID,
          variant_id: variantChoice === "new" ? "" : variantChoice,
          create_variant: variantChoice === "new",
          caption,
          media_ids: media.map((asset) => asset.id),
          planned_date: plannedDate,
          queue,
        },
      ),
    onSuccess: async (data) => {
      await queryClient.invalidateQueries({ queryKey: ["moderation-case", caseId] });
      await queryClient.invalidateQueries({ queryKey: ["moderation-cases"] });
      await queryClient.invalidateQueries({ queryKey: ["content"] });
      await queryClient.invalidateQueries({ queryKey: ["contents"] });
      await queryClient.invalidateQueries({ queryKey: ["distribution"] });
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      navigate(`/distributions/${data.distribution.id}`);
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });

  if (preview.isLoading || moderationCase.isLoading) {
    return <p>{intl.formatMessage({ id: "common.loading" })}</p>;
  }
  if (preview.isError || !preview.data || moderationCase.isError || !moderationCase.data) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const value = preview.data.preview;
  const item = moderationCase.data.case;
  const targetLabel = (target: ModerationTarget) =>
    intl.formatMessage({ id: `moderation.target.${target.target_type}` });

  const submit = (queue: boolean) => {
    setError("");
    if (!accountID) {
      setError(intl.formatMessage({ id: "moderation.replacement.accountRequired" }));
      return;
    }
    save.mutate(queue);
  };

  return (
    <div className="hb-page hb-narrow">
      <div className="hb-page__header">
        <div>
          <h2>{intl.formatMessage({ id: "moderation.replacement.title" })}</h2>
          <p className="hb-muted">
            {value.content_title} · {item.reason_name}
          </p>
        </div>
        <Link className="btn btn-secondary" to={`/moderation/${item.id}`}>
          {intl.formatMessage({ id: "common.cancel" })}
        </Link>
      </div>

      {error && <Alert variant="danger">{error}</Alert>}

      <section className="hb-card">
        <h3 className="hb-subheading">
          {intl.formatMessage({ id: "moderation.replacement.needsReplacement" })}
        </h3>
        <div className="hb-moderation-targets">
          {item.targets.map((target) => (
            <article key={target.id} className="hb-moderation-target">
              <span className="hb-badge hb-badge--warning">{targetLabel(target)}</span>
              <TargetBrief target={target} />
            </article>
          ))}
        </div>
      </section>

      <section className="hb-card">
        <h3 className="hb-subheading">
          {intl.formatMessage({ id: "moderation.replacement.copied" })}
        </h3>
        <Form.Group className="mb-3" controlId="replacement-account">
          <Form.Label>
            {intl.formatMessage({ id: "moderation.replacement.account" })}
            <RequiredMark />
          </Form.Label>
          <Form.Select
            value={accountID}
            onChange={(event) => setAccountID(event.target.value)}
            required
          >
            <option value="">—</option>
            {activeAccounts.map((account) => (
              <option key={account.id} value={account.id}>
                {account.profileName} · {account.platform} ·{" "}
                {account.handle || account.display_name || account.id.slice(0, 8)}
              </option>
            ))}
          </Form.Select>
          {!profiles.isLoading && activeAccounts.length === 0 && (
            <Form.Text>{intl.formatMessage({ id: "moderation.replacement.noAccount" })}</Form.Text>
          )}
        </Form.Group>
        {selectedAccount && (
          <Form.Group className="mb-3" controlId="replacement-variant">
            <Form.Label>{intl.formatMessage({ id: "moderation.replacement.variant" })}</Form.Label>
            <Form.Select
              value={variantChoice}
              onChange={(event) => setVariantChoice(event.target.value)}
            >
              {platformVariants.map((variant) => (
                <option key={variant.id} value={variant.id}>
                  {variant.platform} ·{" "}
                  {variant.caption.slice(0, 60) || intl.formatMessage({ id: "content.untitled" })}
                </option>
              ))}
              <option value="new">
                {intl.formatMessage({ id: "moderation.replacement.newVariant" })}
              </option>
            </Form.Select>
          </Form.Group>
        )}
        <Form.Group className="mb-3" controlId="replacement-caption">
          <Form.Label>{intl.formatMessage({ id: "moderation.replacement.caption" })}</Form.Label>
          <Form.Control
            as="textarea"
            rows={6}
            value={caption}
            onChange={(event) => setCaption(event.target.value)}
          />
        </Form.Group>
        <Form.Group className="mb-3">
          <Form.Label>{intl.formatMessage({ id: "moderation.replacement.media" })}</Form.Label>
          <MediaUploader value={media} onChange={setMedia} />
        </Form.Group>
        <Form.Group className="mb-3" controlId="replacement-planned-date">
          <Form.Label>
            {intl.formatMessage({ id: "moderation.replacement.plannedDate" })}
          </Form.Label>
          <Form.Control
            type="date"
            value={plannedDate}
            onChange={(event) => setPlannedDate(event.target.value)}
          />
        </Form.Group>
        {value.comments.length > 0 && (
          <div className="mb-3">
            <p className="hb-muted">
              {intl.formatMessage(
                { id: "moderation.replacement.commentsCopied" },
                { count: value.comments.length },
              )}
            </p>
            <div className="hb-list">
              {value.comments.map((comment) => (
                <div key={comment.source_comment_id} className="hb-list__row">
                  <span className="hb-pre-line">{comment.body || "—"}</span>
                  {comment.media.length > 0 && (
                    <div className="hb-media-gallery">
                      {comment.media.map((mediaItem) => (
                        <MediaPreview
                          key={mediaItem.id}
                          src={mediaItem.media.url}
                          mimeType={mediaItem.media.mime_type}
                          name={mediaItem.media.original_name}
                        />
                      ))}
                    </div>
                  )}
                </div>
              ))}
            </div>
          </div>
        )}
        <div className="hb-form-actions hb-actions">
          <Button
            variant="secondary"
            disabled={save.isPending || !accountID}
            onClick={() => submit(false)}
          >
            {intl.formatMessage({ id: "moderation.replacement.saveDraft" })}
          </Button>
          <Button disabled={save.isPending || !accountID} onClick={() => submit(true)}>
            {intl.formatMessage({ id: "moderation.replacement.addToQueue" })}
          </Button>
        </div>
      </section>
    </div>
  );
}

function TargetBrief({ target }: { target: ModerationTarget }) {
  const snapshot = target.snapshot as {
    text?: string;
    media_item?: { media?: { mime_type?: string; original_name?: string } };
    comment?: { body?: string };
    link_usage?: { name?: string; url?: string };
    platform?: string;
    handle?: string;
    display_name?: string;
  };
  if (target.target_type === "caption") {
    return <p className="hb-pre-line">{snapshot.text || "—"}</p>;
  }
  if (target.target_type === "media") {
    return <p>{snapshot.media_item?.media?.original_name || target.entity_id}</p>;
  }
  if (target.target_type === "comment") {
    return <p className="hb-pre-line">{snapshot.comment?.body || "—"}</p>;
  }
  if (target.target_type === "link_usage") {
    return (
      <p>
        {snapshot.link_usage?.name || "—"} · {snapshot.link_usage?.url || "—"}
      </p>
    );
  }
  if (target.target_type === "account") {
    return (
      <p>
        {snapshot.platform || "—"} · {snapshot.handle || snapshot.display_name || "—"}
      </p>
    );
  }
  return <p className="hb-muted">{target.entity_id}</p>;
}
