import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Alert } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { apiFetch } from "src/core/api";
import { useLocale } from "src/core/i18n";
import type { ActivityLogItem, PublicationHistoryItem } from "src/core/publishing";
import { formatDateTime } from "src/core/time";
import { useTimeZone } from "src/core/timezone";

export function HistoryPage() {
  const intl = useIntl();
  const { locale } = useLocale();
  const { timeZone } = useTimeZone();
  const [tab, setTab] = useState<"publications" | "activity">("publications");
  const publications = useQuery({
    queryKey: ["history", "publications"],
    queryFn: () => apiFetch<{ items: PublicationHistoryItem[] }>("/api/v1/history/publications"),
  });
  const activity = useQuery({
    queryKey: ["history", "activity"],
    queryFn: () => apiFetch<{ items: ActivityLogItem[] }>("/api/v1/history/activity"),
  });

  return (
    <div className="hb-page">
      <div className="hb-tabs" role="tablist">
        <button
          type="button"
          role="tab"
          aria-selected={tab === "publications"}
          className={tab === "publications" ? "is-active" : ""}
          onClick={() => setTab("publications")}
        >
          {intl.formatMessage({ id: "history.tabs.publications" })}
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "activity"}
          className={tab === "activity" ? "is-active" : ""}
          onClick={() => setTab("activity")}
        >
          {intl.formatMessage({ id: "history.tabs.activity" })}
        </button>
      </div>

      {tab === "publications" && (
        <section className="hb-card">
          {publications.isError && (
            <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
          )}
          {publications.data?.items.length === 0 ? (
            <p className="hb-muted">{intl.formatMessage({ id: "history.publicationsEmpty" })}</p>
          ) : (
            <div className="hb-list">
              {publications.data?.items.map((item) => (
                <div key={item.id} className="hb-list__row">
                  <div>
                    <Link to={`/distributions/${item.distribution_id}`}>
                      <strong>{item.content_title}</strong>
                    </Link>
                    <div className="hb-muted">
                      {item.platform} · {item.account_handle}
                    </div>
                    {item.url && (
                      <a href={item.url} target="_blank" rel="noopener noreferrer">
                        {item.url}
                      </a>
                    )}
                  </div>
                  <span className="hb-muted">
                    {formatDateTime(item.published_at, locale, timeZone)}
                  </span>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

      {tab === "activity" && (
        <section className="hb-card">
          {activity.isError && (
            <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
          )}
          {activity.data?.items.length === 0 ? (
            <p className="hb-muted">{intl.formatMessage({ id: "history.activityEmpty" })}</p>
          ) : (
            <div className="hb-list">
              {activity.data?.items.map((item) => (
                <div key={item.id} className="hb-list__row">
                  <div>
                    <strong>{item.action}</strong>
                    <div className="hb-muted">
                      {item.actor} · {item.entity_type}
                    </div>
                  </div>
                  <span className="hb-muted">
                    {formatDateTime(item.created_at, locale, timeZone)}
                  </span>
                </div>
              ))}
            </div>
          )}
        </section>
      )}
    </div>
  );
}
