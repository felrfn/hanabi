import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import type { ContentItem, Distribution } from "src/core/content";
import { useErrorMessage } from "src/core/i18n";
import type {
  ModerationCase,
  ModerationReasonCategory,
  ModerationTargetType,
} from "src/core/moderation";
import type { DistributionDetail } from "src/core/publishing";
import { localDateTimeToUtc } from "src/core/time";
import { useTimeZone } from "src/core/timezone";

type TargetOption = {
  key: string;
  targetType: ModerationTargetType;
  entityID: string;
  label: string;
};

export function ReportIssueModal({
  distributionId,
  onClose,
  onCreated,
}: {
  distributionId?: string;
  onClose: () => void;
  onCreated?: (item: ModerationCase) => void;
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const { timeZone } = useTimeZone();
  const [selectedDistributionID, setSelectedDistributionID] = useState(distributionId ?? "");
  const [caseType, setCaseType] = useState<"post_takedown" | "comment_deleted">("post_takedown");
  const [reasonCategoryID, setReasonCategoryID] = useState("");
  const [notes, setNotes] = useState("");
  const [detectedAt, setDetectedAt] = useState("");
  const [evidenceURL, setEvidenceURL] = useState("");
  const [evidenceNote, setEvidenceNote] = useState("");
  const [selectedTargets, setSelectedTargets] = useState<string[]>([]);
  const [error, setError] = useState("");

  const contents = useQuery({
    queryKey: ["contents"],
    queryFn: () => apiFetch<{ contents: ContentItem[] }>("/api/v1/contents"),
    enabled: !distributionId,
  });
  const categories = useQuery({
    queryKey: ["moderation-categories"],
    queryFn: () =>
      apiFetch<{ categories: ModerationReasonCategory[] }>("/api/v1/moderation/categories"),
  });
  const detail = useQuery({
    queryKey: ["distribution", selectedDistributionID],
    queryFn: () => apiFetch<DistributionDetail>(`/api/v1/distributions/${selectedDistributionID}`),
    enabled: Boolean(selectedDistributionID),
  });

  const publishedDistributions = (contents.data?.contents ?? []).flatMap((content) =>
    content.distributions
      .filter((distribution) => distribution.status === "published")
      .map((distribution) => ({
        ...distribution,
        contentTitle: content.title,
      })),
  );
  const selectedDetail = detail.data;
  const dist = selectedDetail?.distribution;
  const snapshotMedia = selectedDetail?.publication_record?.snapshot_media ?? [];
  const targetOptions: TargetOption[] = [];
  if (dist) {
    if (caseType === "post_takedown") {
      targetOptions.push({
        key: `caption:${dist.id}`,
        targetType: "caption",
        entityID: dist.id,
        label: intl.formatMessage({ id: "moderation.target.caption" }),
      });
      for (const item of snapshotMedia) {
        targetOptions.push({
          key: `media:${item.id}`,
          targetType: "media",
          entityID: item.id,
          label: `${intl.formatMessage({ id: "moderation.target.media" })}: ${item.media.original_name}`,
        });
      }
    }
    for (const comment of selectedDetail?.comments ?? []) {
      targetOptions.push({
        key: `comment:${comment.id}`,
        targetType: "comment",
        entityID: comment.id,
        label: `${intl.formatMessage({ id: "moderation.target.comment" })} #${comment.position}: ${comment.body || "—"}`,
      });
      for (const usage of comment.links) {
        targetOptions.push({
          key: `link_usage:${usage.id}`,
          targetType: "link_usage",
          entityID: usage.id,
          label: `${intl.formatMessage({ id: "moderation.target.link_usage" })}: ${usage.name}`,
        });
      }
    }
  }
  const activeCategories = (categories.data?.categories ?? []).filter((item) => !item.archived);

  const create = useMutation({
    mutationFn: () => {
      if (!selectedDistributionID) throw new Error("missing distribution");
      let detectedUTC = "";
      if (detectedAt) {
        detectedUTC = localDateTimeToUtc(detectedAt, timeZone);
      }
      const targets = selectedTargets
        .filter((key) => targetOptions.some((option) => option.key === key))
        .map((key) => {
          const option = targetOptions.find((item) => item.key === key);
          return {
            target_type: option?.targetType ?? "unknown",
            entity_id: option?.entityID ?? "",
          };
        });
      return apiJSON<{ case: ModerationCase }>("/api/v1/moderation/cases", "POST", {
        case_type: caseType,
        distribution_id: selectedDistributionID,
        reason_category_id: reasonCategoryID,
        notes,
        detected_at: detectedUTC,
        evidence_url: evidenceURL,
        evidence_note: evidenceNote,
        targets,
      });
    },
    onSuccess: async (data) => {
      await queryClient.invalidateQueries({ queryKey: ["moderation-cases"] });
      await queryClient.invalidateQueries({ queryKey: ["moderation-case"] });
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      await queryClient.invalidateQueries({ queryKey: ["distribution"] });
      onCreated?.(data.case);
      onClose();
    },
    onError: (err) => {
      if (err instanceof RangeError) {
        setError(intl.formatMessage({ id: "error.invalid_detected_at" }));
      } else if (err instanceof ApiError) {
        setError(errorMessage(err.code, err.message));
      } else if (err instanceof Error && err.message === "missing distribution") {
        setError(intl.formatMessage({ id: "moderation.form.selectDistribution" }));
      } else {
        setError(intl.formatMessage({ id: "error.generic" }));
      }
    },
  });

  const toggleTarget = (key: string) => {
    setSelectedTargets((current) =>
      current.includes(key) ? current.filter((item) => item !== key) : [...current, key],
    );
  };

  return (
    <Modal show onHide={onClose} centered size="lg" scrollable>
      <Form
        onSubmit={(event) => {
          event.preventDefault();
          setError("");
          create.mutate();
        }}
      >
        <Modal.Header closeButton>
          <Modal.Title>{intl.formatMessage({ id: "moderation.reportTitle" })}</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {error && <Alert variant="danger">{error}</Alert>}
          {!distributionId && (
            <Form.Group className="mb-3" controlId="report-distribution">
              <Form.Label>
                {intl.formatMessage({ id: "moderation.form.source" })}
                <RequiredMark />
              </Form.Label>
              <Form.Select
                value={selectedDistributionID}
                onChange={(event) => {
                  setSelectedDistributionID(event.target.value);
                  setSelectedTargets([]);
                }}
                required
              >
                <option value="">
                  {intl.formatMessage({ id: "moderation.form.selectDistribution" })}
                </option>
                {publishedDistributions.map((distribution) => (
                  <option key={distribution.id} value={distribution.id}>
                    {contentTitle(distribution)} · {distribution.platform} ·{" "}
                    {distribution.account_handle || distribution.account_name}
                  </option>
                ))}
              </Form.Select>
              {!contents.isLoading && publishedDistributions.length === 0 && (
                <Form.Text>{intl.formatMessage({ id: "moderation.form.noPublished" })}</Form.Text>
              )}
            </Form.Group>
          )}
          {distributionId && dist && (
            <p className="hb-muted">
              {dist.content_title || intl.formatMessage({ id: "content.untitled" })} ·{" "}
              {dist.platform} · {dist.account_handle || dist.account_name}
            </p>
          )}
          <Form.Group className="mb-3" controlId="report-case-type">
            <Form.Label>
              {intl.formatMessage({ id: "moderation.column.type" })}
              <RequiredMark />
            </Form.Label>
            <Form.Select
              value={caseType}
              onChange={(event) => {
                setCaseType(event.target.value as "post_takedown" | "comment_deleted");
                setSelectedTargets([]);
              }}
            >
              <option value="post_takedown">
                {intl.formatMessage({ id: "moderation.caseType.post_takedown" })}
              </option>
              <option value="comment_deleted">
                {intl.formatMessage({ id: "moderation.caseType.comment_deleted" })}
              </option>
            </Form.Select>
          </Form.Group>
          <Form.Group className="mb-3" controlId="report-reason">
            <Form.Label>
              {intl.formatMessage({ id: "moderation.form.reason" })}
              <RequiredMark />
            </Form.Label>
            <Form.Select
              value={reasonCategoryID}
              onChange={(event) => setReasonCategoryID(event.target.value)}
              required
            >
              <option value="">—</option>
              {activeCategories.map((category) => (
                <option key={category.id} value={category.id}>
                  {category.name}
                </option>
              ))}
            </Form.Select>
          </Form.Group>
          <Form.Group className="mb-3" controlId="report-targets">
            <Form.Label>
              {intl.formatMessage({ id: "moderation.form.targets" })}
              <RequiredMark />
            </Form.Label>
            <div className="hb-checkbox-list">
              {targetOptions.map((option) => (
                <Form.Check
                  key={option.key}
                  type="checkbox"
                  id={`report-target-${option.key}`}
                  checked={selectedTargets.includes(option.key)}
                  onChange={() => toggleTarget(option.key)}
                  label={option.label}
                />
              ))}
            </div>
            {!selectedDistributionID && (
              <Form.Text>
                {intl.formatMessage({ id: "moderation.form.selectDistribution" })}
              </Form.Text>
            )}
          </Form.Group>
          <Form.Group className="mb-3" controlId="report-notes">
            <Form.Label>{intl.formatMessage({ id: "moderation.form.notes" })}</Form.Label>
            <Form.Control
              as="textarea"
              rows={3}
              value={notes}
              onChange={(event) => setNotes(event.target.value)}
            />
          </Form.Group>
          <Form.Group className="mb-3" controlId="report-detected-at">
            <Form.Label>{intl.formatMessage({ id: "moderation.form.detectedAt" })}</Form.Label>
            <Form.Control
              type="datetime-local"
              value={detectedAt}
              onChange={(event) => setDetectedAt(event.target.value)}
            />
          </Form.Group>
          <Form.Group className="mb-3" controlId="report-evidence-url">
            <Form.Label>{intl.formatMessage({ id: "moderation.form.evidenceUrl" })}</Form.Label>
            <Form.Control
              value={evidenceURL}
              onChange={(event) => setEvidenceURL(event.target.value)}
            />
          </Form.Group>
          <Form.Group className="mb-3" controlId="report-evidence-note">
            <Form.Label>{intl.formatMessage({ id: "moderation.form.evidenceNote" })}</Form.Label>
            <Form.Control
              as="textarea"
              rows={2}
              value={evidenceNote}
              onChange={(event) => setEvidenceNote(event.target.value)}
            />
          </Form.Group>
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" type="button" onClick={onClose}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
          <Button
            type="submit"
            disabled={create.isPending || !selectedDistributionID || selectedTargets.length === 0}
          >
            {intl.formatMessage({ id: "moderation.form.create" })}
          </Button>
        </Modal.Footer>
      </Form>
    </Modal>
  );
}

function contentTitle(distribution: Distribution & { contentTitle: string }): string {
  return distribution.content_title || distribution.contentTitle;
}
