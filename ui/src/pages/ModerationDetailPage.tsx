import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useParams } from "react-router-dom";
import { CommentReplacementModal } from "src/components/Moderation/CommentReplacementModal";
import { MediaPreview } from "src/components/Shared/MediaPreview";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import type { ContentItem, MediaItem } from "src/core/content";
import { useErrorMessage, useLocale } from "src/core/i18n";
import type { ModerationCase, ModerationTarget } from "src/core/moderation";
import { formatDateTime } from "src/core/time";
import { useTimeZone } from "src/core/timezone";

type TargetSnapshot = {
  distribution_id?: string;
  text?: string;
  media_item?: MediaItem;
  comment?: {
    body?: string;
    media?: MediaItem[];
    links?: Array<{ name?: string; url?: string }>;
  };
  link_usage?: { name?: string; url?: string; status?: string };
  platform?: string;
  handle?: string;
  display_name?: string;
  platform_status?: string;
  profile_name?: string;
  value?: string;
};

export function ModerationDetailPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const { locale } = useLocale();
  const { timeZone } = useTimeZone();
  const queryClient = useQueryClient();
  const { caseId } = useParams();
  const [commentModal, setCommentModal] = useState(false);
  const [linkDistributionID, setLinkDistributionID] = useState("");
  const [error, setError] = useState("");
  const item = useQuery({
    queryKey: ["moderation-case", caseId],
    queryFn: () => apiFetch<{ case: ModerationCase }>(`/api/v1/moderation/cases/${caseId}`),
  });
  const contents = useQuery({
    queryKey: ["contents"],
    queryFn: () => apiFetch<{ contents: ContentItem[] }>("/api/v1/contents"),
    enabled: item.data?.case.case_type === "account_restricted" && item.data.case.status === "open",
  });
  const linkDistribution = useMutation({
    mutationFn: () =>
      apiJSON<{ case: ModerationCase }>(
        `/api/v1/moderation/cases/${caseId}/distributions`,
        "POST",
        {
          distribution_id: linkDistributionID,
        },
      ),
    onSuccess: async () => {
      setLinkDistributionID("");
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["moderation-case", caseId] });
      await queryClient.invalidateQueries({ queryKey: ["moderation-cases"] });
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      await queryClient.invalidateQueries({ queryKey: ["distribution"] });
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const updateStatus = useMutation({
    mutationFn: (status: "open" | "resolved" | "dismissed") =>
      apiJSON<{ case: ModerationCase }>(`/api/v1/moderation/cases/${caseId}`, "PATCH", { status }),
    onSuccess: async () => {
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["moderation-case", caseId] });
      await queryClient.invalidateQueries({ queryKey: ["moderation-cases"] });
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      await queryClient.invalidateQueries({ queryKey: ["distribution"] });
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });

  if (item.isLoading) {
    return <p>{intl.formatMessage({ id: "common.loading" })}</p>;
  }
  if (item.isError || !item.data) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const moderationCase = item.data.case;
  const targetLabel = (target: ModerationTarget) =>
    intl.formatMessage({ id: `moderation.target.${target.target_type}` });
  const caseTypeLabel = (value: string) =>
    intl.formatMessage({ id: `moderation.caseType.${value}` });
  const statusLabel = (value: string) => intl.formatMessage({ id: `moderation.status.${value}` });
  const sourceReplacementPath = `/moderation/cases/${moderationCase.id}/replacement`;
  const hasCommentTargets = moderationCase.targets.some(
    (target) => target.target_type === "comment" || target.target_type === "link_usage",
  );
  const alreadyAffected = new Set(
    (moderationCase.affected_distributions ?? []).map((distribution) => distribution.id),
  );
  const eligibleDistributions = (contents.data?.contents ?? []).flatMap((content) =>
    content.distributions
      .filter(
        (distribution) =>
          distribution.status === "published" &&
          distribution.social_account_id === moderationCase.social_account_id &&
          !alreadyAffected.has(distribution.id),
      )
      .map((distribution) => ({ ...distribution, contentTitle: content.title })),
  );

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <h2>{intl.formatMessage({ id: "moderation.detail.title" })}</h2>
          <p className="hb-muted">
            {caseTypeLabel(moderationCase.case_type)} · {moderationCase.reason_name}
          </p>
        </div>
        <div className="hb-actions">
          <Link className="btn btn-secondary" to="/moderation">
            {intl.formatMessage({ id: "moderation.detail.back" })}
          </Link>
          {moderationCase.distribution_id && (
            <Link
              className="btn btn-secondary"
              to={`/distributions/${moderationCase.distribution_id}`}
            >
              {intl.formatMessage({ id: "moderation.detail.openSource" })}
            </Link>
          )}
        </div>
      </div>

      {error && <Alert variant="danger">{error}</Alert>}

      <section className="hb-card">
        <div className="hb-chip-row">
          <span className={`hb-badge hb-badge--moderation-${moderationCase.status}`}>
            {statusLabel(moderationCase.status)}
          </span>
          <span className="hb-badge hb-badge--muted">
            {caseTypeLabel(moderationCase.case_type)}
          </span>
          <span className="hb-badge hb-badge--muted">{moderationCase.reason_name}</span>
        </div>
        <dl className="hb-location-list">
          <dt>{intl.formatMessage({ id: "moderation.detail.detectedAt" })}</dt>
          <dd>{formatDateTime(moderationCase.detected_at, locale, timeZone)}</dd>
          {moderationCase.content_title && (
            <>
              <dt>{intl.formatMessage({ id: "content.form.title" })}</dt>
              <dd>{moderationCase.content_title}</dd>
            </>
          )}
          {(moderationCase.platform || moderationCase.account_handle) && (
            <>
              <dt>{intl.formatMessage({ id: "moderation.column.subject" })}</dt>
              <dd>
                {moderationCase.platform} ·{" "}
                {moderationCase.account_handle || moderationCase.account_name || "—"}
              </dd>
            </>
          )}
          <dt>{intl.formatMessage({ id: "moderation.detail.reason" })}</dt>
          <dd>{moderationCase.reason_name}</dd>
          <dt>{intl.formatMessage({ id: "moderation.detail.notes" })}</dt>
          <dd className="hb-pre-line">{moderationCase.notes || "—"}</dd>
          {moderationCase.evidence_url && (
            <>
              <dt>{intl.formatMessage({ id: "moderation.form.evidenceUrl" })}</dt>
              <dd>
                <a href={moderationCase.evidence_url} target="_blank" rel="noopener noreferrer">
                  {moderationCase.evidence_url}
                </a>
              </dd>
            </>
          )}
          {moderationCase.evidence_note && (
            <>
              <dt>{intl.formatMessage({ id: "moderation.form.evidenceNote" })}</dt>
              <dd className="hb-pre-line">{moderationCase.evidence_note}</dd>
            </>
          )}
        </dl>
        <div className="hb-actions hb-actions--wrap">
          {moderationCase.status === "open" && (
            <>
              <Button
                size="sm"
                variant="secondary"
                disabled={updateStatus.isPending}
                onClick={() => updateStatus.mutate("resolved")}
              >
                {intl.formatMessage({ id: "moderation.detail.markResolved" })}
              </Button>
              <Button
                size="sm"
                variant="secondary"
                disabled={updateStatus.isPending}
                onClick={() => updateStatus.mutate("dismissed")}
              >
                {intl.formatMessage({ id: "moderation.detail.dismiss" })}
              </Button>
              {moderationCase.distribution_id ? (
                <Link
                  className="btn btn-sm btn-primary"
                  to={`${sourceReplacementPath}?distribution=${moderationCase.distribution_id}`}
                >
                  {intl.formatMessage({ id: "moderation.detail.createReplacement" })}
                </Link>
              ) : (moderationCase.affected_distributions?.length ?? 0) > 0 ? (
                <a className="btn btn-sm btn-primary" href="#affected-distributions">
                  {intl.formatMessage({ id: "moderation.detail.createReplacement" })}
                </a>
              ) : null}
              {hasCommentTargets && (
                <Button size="sm" variant="secondary" onClick={() => setCommentModal(true)}>
                  {intl.formatMessage({ id: "moderation.detail.addReplacementComment" })}
                </Button>
              )}
            </>
          )}
          {moderationCase.status !== "open" && (
            <Button
              size="sm"
              variant="secondary"
              disabled={updateStatus.isPending}
              onClick={() => updateStatus.mutate("open")}
            >
              {intl.formatMessage({ id: "moderation.detail.reopen" })}
            </Button>
          )}
        </div>
      </section>

      <section className="hb-card">
        <h3 className="hb-subheading">{intl.formatMessage({ id: "moderation.detail.targets" })}</h3>
        {moderationCase.targets.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "moderation.detail.noTargets" })}</p>
        ) : (
          <div className="hb-moderation-targets">
            {moderationCase.targets.map((target) => (
              <article key={target.id} className="hb-moderation-target">
                <div className="hb-chip-row">
                  <span className="hb-badge hb-badge--warning">{targetLabel(target)}</span>
                  <code>{target.entity_id}</code>
                </div>
                <TargetSnapshot target={target} />
              </article>
            ))}
          </div>
        )}
      </section>

      {moderationCase.affected_distributions &&
        moderationCase.affected_distributions.length > 0 && (
          <section className="hb-card" id="affected-distributions">
            <h3 className="hb-subheading">
              {intl.formatMessage({ id: "moderation.detail.affectedDistributions" })}
            </h3>
            <div className="hb-list">
              {moderationCase.affected_distributions.map((distribution) => (
                <div key={distribution.id} className="hb-list__row">
                  <div>
                    <Link to={`/distributions/${distribution.id}`}>
                      <strong>{distribution.content_title || distribution.id}</strong>
                    </Link>
                    <div className="hb-muted">
                      {distribution.platform} ·{" "}
                      {distribution.account_handle || distribution.account_name} ·{" "}
                      {distribution.status}
                    </div>
                  </div>
                  {moderationCase.status === "open" && (
                    <Link
                      className="btn btn-sm btn-secondary"
                      to={`${sourceReplacementPath}?distribution=${distribution.id}`}
                    >
                      {intl.formatMessage({ id: "moderation.detail.createReplacement" })}
                    </Link>
                  )}
                </div>
              ))}
            </div>
          </section>
        )}

      {moderationCase.case_type === "account_restricted" && moderationCase.status === "open" && (
        <section className="hb-card">
          <h3 className="hb-subheading">
            {intl.formatMessage({ id: "moderation.detail.affectedDistributions" })}
          </h3>
          {eligibleDistributions.length > 0 ? (
            <div className="hb-toolbar">
              <Form.Select
                value={linkDistributionID}
                onChange={(event) => setLinkDistributionID(event.target.value)}
                aria-label={intl.formatMessage({ id: "moderation.form.selectDistribution" })}
              >
                <option value="">
                  {intl.formatMessage({ id: "moderation.form.selectDistribution" })}
                </option>
                {eligibleDistributions.map((distribution) => (
                  <option key={distribution.id} value={distribution.id}>
                    {distribution.content_title || distribution.contentTitle} ·{" "}
                    {distribution.platform} ·{" "}
                    {distribution.account_handle || distribution.account_name}
                  </option>
                ))}
              </Form.Select>
              <Button
                disabled={!linkDistributionID || linkDistribution.isPending}
                onClick={() => linkDistribution.mutate()}
              >
                {intl.formatMessage({ id: "moderation.detail.linkDistribution" })}
              </Button>
            </div>
          ) : (
            <p className="hb-muted">
              {intl.formatMessage({ id: "moderation.detail.noEligibleDistributions" })}
            </p>
          )}
        </section>
      )}

      {moderationCase.replacements.length > 0 && (
        <section className="hb-card">
          <h3 className="hb-subheading">
            {intl.formatMessage({ id: "moderation.detail.replacements" })}
          </h3>
          <div className="hb-list">
            {moderationCase.replacements.map((replacement) => (
              <Link
                key={replacement.id}
                to={`/distributions/${replacement.id}`}
                className="hb-list__row hb-list__link"
              >
                <div>
                  <strong>
                    {replacement.platform} ·{" "}
                    {replacement.account_handle || replacement.account_name || replacement.id}
                  </strong>
                  <div className="hb-muted">
                    {replacement.planned_date || intl.formatMessage({ id: "content.noDate" })}
                  </div>
                </div>
                <span className="hb-badge hb-badge--muted">{replacement.status}</span>
              </Link>
            ))}
          </div>
        </section>
      )}

      {moderationCase.comment_replacements.length > 0 && (
        <section className="hb-card">
          <h3 className="hb-subheading">
            {intl.formatMessage({ id: "moderation.detail.commentReplacements" })}
          </h3>
          <div className="hb-list">
            {moderationCase.comment_replacements.map((comment) => (
              <Link
                key={comment.id}
                to={`/distributions/${comment.distribution_id}`}
                className="hb-list__row hb-list__link"
              >
                <div>
                  <strong className="hb-pre-line">{comment.body || "—"}</strong>
                  <div className="hb-muted">
                    {intl.formatMessage({ id: "moderation.target.comment" })} · #{comment.position}
                  </div>
                </div>
                <span className="hb-badge hb-badge--muted">
                  {comment.status === "done"
                    ? intl.formatMessage({ id: "distribution.status.done" })
                    : intl.formatMessage({ id: "distribution.status.pending" })}
                </span>
              </Link>
            ))}
          </div>
        </section>
      )}

      {commentModal && (
        <CommentReplacementModal
          caseID={moderationCase.id}
          onClose={() => setCommentModal(false)}
        />
      )}
    </div>
  );
}

function TargetSnapshot({ target }: { target: ModerationTarget }) {
  const snapshot = target.snapshot as TargetSnapshot;
  if (target.target_type === "caption") {
    return <p className="hb-pre-line">{snapshot.text || "—"}</p>;
  }
  if (target.target_type === "media" && snapshot.media_item) {
    return (
      <div className="hb-media-gallery">
        <MediaPreview
          src={snapshot.media_item.media.url}
          mimeType={snapshot.media_item.media.mime_type}
          name={snapshot.media_item.media.original_name}
        />
      </div>
    );
  }
  if (target.target_type === "comment" && snapshot.comment) {
    return (
      <div>
        <p className="hb-pre-line">{snapshot.comment.body || "—"}</p>
        {snapshot.comment.media && snapshot.comment.media.length > 0 && (
          <div className="hb-media-gallery">
            {snapshot.comment.media.map((item) => (
              <MediaPreview
                key={item.id}
                src={item.media.url}
                mimeType={item.media.mime_type}
                name={item.media.original_name}
              />
            ))}
          </div>
        )}
        {snapshot.comment.links && snapshot.comment.links.length > 0 && (
          <div className="hb-muted">
            {snapshot.comment.links.map((link) => link.name || link.url).join(", ")}
          </div>
        )}
      </div>
    );
  }
  if (target.target_type === "link_usage" && snapshot.link_usage) {
    return (
      <p>
        {snapshot.link_usage.name || "—"} · {snapshot.link_usage.url || "—"} ·{" "}
        {snapshot.link_usage.status || "—"}
      </p>
    );
  }
  if (target.target_type === "account") {
    return (
      <p>
        {snapshot.platform || "—"} · {snapshot.handle || snapshot.display_name || "—"} ·{" "}
        {snapshot.platform_status || "—"}
        {snapshot.profile_name ? ` · ${snapshot.profile_name}` : ""}
      </p>
    );
  }
  return <p className="hb-muted">{snapshot.value || JSON.stringify(snapshot)}</p>;
}
