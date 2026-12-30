import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { ReportIssueModal } from "src/components/Moderation/ReportIssueModal";
import type { AccountProfile, Platform } from "src/core/accounts";
import { ApiError, apiFetch } from "src/core/api";
import { useErrorMessage, useLocale } from "src/core/i18n";
import type {
  ModerationCase,
  ModerationCaseStatus,
  ModerationCaseType,
  ModerationReasonCategory,
  ModerationTargetType,
} from "src/core/moderation";
import { formatDateTime, localDateTimeToUtc } from "src/core/time";
import { useTimeZone } from "src/core/timezone";

export function ModerationPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const { locale } = useLocale();
  const { timeZone } = useTimeZone();
  const [showReport, setShowReport] = useState(false);
  const [status, setStatus] = useState("");
  const [caseType, setCaseType] = useState("");
  const [targetType, setTargetType] = useState("");
  const [reasonCategoryID, setReasonCategoryID] = useState("");
  const [platform, setPlatform] = useState("");
  const [accountID, setAccountID] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [query, setQuery] = useState("");

  const params = new URLSearchParams();
  if (status) params.set("status", status);
  if (caseType) params.set("case_type", caseType);
  if (targetType) params.set("target_type", targetType);
  if (reasonCategoryID) params.set("reason_category_id", reasonCategoryID);
  if (platform) params.set("platform", platform);
  if (accountID) params.set("account_id", accountID);
  if (from) params.set("from", localDateTimeToUtc(`${from}T00:00`, timeZone));
  if (to) params.set("to", localDateTimeToUtc(`${to}T23:59:59`, timeZone));
  if (query.trim()) params.set("q", query.trim());
  const queryString = params.toString();

  const cases = useQuery({
    queryKey: ["moderation-cases", queryString],
    queryFn: () => apiFetch<{ cases: ModerationCase[] }>(`/api/v1/moderation/cases?${queryString}`),
  });
  const categories = useQuery({
    queryKey: ["moderation-categories"],
    queryFn: () =>
      apiFetch<{ categories: ModerationReasonCategory[] }>("/api/v1/moderation/categories"),
  });
  const profiles = useQuery({
    queryKey: ["profiles"],
    queryFn: () => apiFetch<{ profiles: AccountProfile[] }>("/api/v1/accounts"),
  });
  const platforms = useQuery({
    queryKey: ["platforms"],
    queryFn: () => apiFetch<{ platforms: Platform[] }>("/api/v1/platforms"),
  });
  const accounts = (profiles.data?.profiles ?? []).flatMap((profile) =>
    profile.social_accounts.map((account) => ({ ...account, profileName: profile.name })),
  );

  const targetLabel = (type: ModerationTargetType) =>
    intl.formatMessage({ id: `moderation.target.${type}` });
  const caseTypeLabel = (type: ModerationCaseType) =>
    intl.formatMessage({ id: `moderation.caseType.${type}` });
  const statusLabel = (value: ModerationCaseStatus) =>
    intl.formatMessage({ id: `moderation.status.${value}` });

  const clearFilters = () => {
    setStatus("");
    setCaseType("");
    setTargetType("");
    setReasonCategoryID("");
    setPlatform("");
    setAccountID("");
    setFrom("");
    setTo("");
    setQuery("");
  };
  const hasFilters = Boolean(
    status ||
      caseType ||
      targetType ||
      reasonCategoryID ||
      platform ||
      accountID ||
      from ||
      to ||
      query,
  );

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <h2>{intl.formatMessage({ id: "nav.moderation" })}</h2>
          <p className="hb-muted">{intl.formatMessage({ id: "moderation.description" })}</p>
        </div>
        <Button onClick={() => setShowReport(true)}>
          {intl.formatMessage({ id: "moderation.reportIssue" })}
        </Button>
      </div>

      <section className="hb-card">
        <div className="hb-filter-grid">
          <Form.Group controlId="moderation-filter-status">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.status" })}</Form.Label>
            <Form.Select value={status} onChange={(event) => setStatus(event.target.value)}>
              <option value="">{intl.formatMessage({ id: "moderation.filters.all" })}</option>
              <option value="open">{statusLabel("open")}</option>
              <option value="resolved">{statusLabel("resolved")}</option>
              <option value="dismissed">{statusLabel("dismissed")}</option>
            </Form.Select>
          </Form.Group>
          <Form.Group controlId="moderation-filter-type">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.caseType" })}</Form.Label>
            <Form.Select value={caseType} onChange={(event) => setCaseType(event.target.value)}>
              <option value="">{intl.formatMessage({ id: "moderation.filters.all" })}</option>
              <option value="post_takedown">{caseTypeLabel("post_takedown")}</option>
              <option value="account_banned">{caseTypeLabel("account_banned")}</option>
              <option value="account_restricted">{caseTypeLabel("account_restricted")}</option>
              <option value="comment_deleted">{caseTypeLabel("comment_deleted")}</option>
            </Form.Select>
          </Form.Group>
          <Form.Group controlId="moderation-filter-target">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.targetType" })}</Form.Label>
            <Form.Select value={targetType} onChange={(event) => setTargetType(event.target.value)}>
              <option value="">{intl.formatMessage({ id: "moderation.filters.all" })}</option>
              {(["caption", "media", "comment", "link_usage", "account", "unknown"] as const).map(
                (value) => (
                  <option key={value} value={value}>
                    {targetLabel(value)}
                  </option>
                ),
              )}
            </Form.Select>
          </Form.Group>
          <Form.Group controlId="moderation-filter-reason">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.reason" })}</Form.Label>
            <Form.Select
              value={reasonCategoryID}
              onChange={(event) => setReasonCategoryID(event.target.value)}
            >
              <option value="">{intl.formatMessage({ id: "moderation.filters.all" })}</option>
              {(categories.data?.categories ?? []).map((category) => (
                <option key={category.id} value={category.id}>
                  {category.name}
                </option>
              ))}
            </Form.Select>
          </Form.Group>
          <Form.Group controlId="moderation-filter-platform">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.platform" })}</Form.Label>
            <Form.Select value={platform} onChange={(event) => setPlatform(event.target.value)}>
              <option value="">{intl.formatMessage({ id: "moderation.filters.all" })}</option>
              {(platforms.data?.platforms ?? []).map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </Form.Select>
          </Form.Group>
          <Form.Group controlId="moderation-filter-account">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.account" })}</Form.Label>
            <Form.Select value={accountID} onChange={(event) => setAccountID(event.target.value)}>
              <option value="">{intl.formatMessage({ id: "moderation.filters.all" })}</option>
              {accounts.map((account) => (
                <option key={account.id} value={account.id}>
                  {account.profileName} · {account.platform} ·{" "}
                  {account.handle || account.display_name || account.id.slice(0, 8)}
                </option>
              ))}
            </Form.Select>
          </Form.Group>
          <Form.Group controlId="moderation-filter-from">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.from" })}</Form.Label>
            <Form.Control
              type="date"
              value={from}
              onChange={(event) => setFrom(event.target.value)}
            />
          </Form.Group>
          <Form.Group controlId="moderation-filter-to">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.to" })}</Form.Label>
            <Form.Control type="date" value={to} onChange={(event) => setTo(event.target.value)} />
          </Form.Group>
          <Form.Group controlId="moderation-filter-query" className="hb-filter-grid__wide">
            <Form.Label>{intl.formatMessage({ id: "moderation.filters.search" })}</Form.Label>
            <Form.Control
              value={query}
              placeholder={intl.formatMessage({ id: "moderation.filters.searchPlaceholder" })}
              onChange={(event) => setQuery(event.target.value)}
            />
          </Form.Group>
          {hasFilters && (
            <div className="hb-filter-grid__action">
              <Button variant="secondary" onClick={clearFilters}>
                {intl.formatMessage({ id: "moderation.filters.clear" })}
              </Button>
            </div>
          )}
        </div>
      </section>

      {cases.isError && (
        <Alert variant="danger">
          {cases.error instanceof ApiError
            ? errorMessage(cases.error.code, cases.error.message)
            : intl.formatMessage({ id: "error.generic" })}
        </Alert>
      )}
      {cases.data?.cases.length === 0 ? (
        <div className="hb-card hb-empty">
          <p>{intl.formatMessage({ id: "moderation.empty" })}</p>
        </div>
      ) : (
        <section className="hb-card">
          <div className="hb-list">
            {(cases.data?.cases ?? []).map((item) => (
              <Link
                key={item.id}
                to={`/moderation/${item.id}`}
                className="hb-list__row hb-list__link hb-moderation-row"
              >
                <div>
                  <strong>
                    {item.content_title ||
                      item.account_handle ||
                      item.account_name ||
                      intl.formatMessage({ id: "moderation.target.account" })}
                  </strong>
                  <div className="hb-muted">
                    {caseTypeLabel(item.case_type)} · {item.reason_name}
                    {item.platform ? ` · ${item.platform}` : ""}
                    {item.account_handle && item.content_title ? ` · ${item.account_handle}` : ""}
                  </div>
                  <div className="hb-muted">
                    {Array.from(
                      new Set(item.targets.map((target) => targetLabel(target.target_type))),
                    ).join(", ")}
                  </div>
                </div>
                <div className="hb-moderation-row__meta">
                  <span className={`hb-badge hb-badge--moderation-${item.status}`}>
                    {statusLabel(item.status)}
                  </span>
                  {item.has_replacement && (
                    <span className="hb-badge hb-badge--active">
                      {intl.formatMessage({ id: "moderation.replacementReady" })}
                    </span>
                  )}
                  <span className="hb-muted">
                    {formatDateTime(item.detected_at, locale, timeZone, {
                      dateStyle: "medium",
                      timeStyle: "short",
                    })}
                  </span>
                </div>
              </Link>
            ))}
          </div>
        </section>
      )}

      {showReport && <ReportIssueModal onClose={() => setShowReport(false)} />}
    </div>
  );
}
