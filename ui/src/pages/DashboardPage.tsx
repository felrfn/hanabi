import { useQuery } from "@tanstack/react-query";
import { Alert } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { apiFetch } from "src/core/api";
import type { DashboardData, Distribution } from "src/core/content";

export function DashboardPage() {
  const intl = useIntl();
  const dashboard = useQuery({
    queryKey: ["dashboard"],
    queryFn: () => apiFetch<DashboardData>("/api/v1/dashboard"),
  });
  if (dashboard.isError) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const ready = dashboard.data?.ready ?? [];
  const scheduled = dashboard.data?.scheduled ?? [];
  return (
    <div className="hb-page">
      <Section
        title={intl.formatMessage({ id: "dashboard.ready" })}
        empty={intl.formatMessage({ id: "dashboard.readyEmpty" })}
        items={ready}
      />
      <Section
        title={intl.formatMessage({ id: "dashboard.scheduled" })}
        empty={intl.formatMessage({ id: "dashboard.scheduledEmpty" })}
        items={scheduled}
      />
    </div>
  );
}

function Section({ title, empty, items }: { title: string; empty: string; items: Distribution[] }) {
  const intl = useIntl();
  return (
    <section className="hb-card">
      <h2>{title}</h2>
      {items.length === 0 ? (
        <p className="hb-muted">{empty}</p>
      ) : (
        <div className="hb-list">
          {items.map((item) => (
            <Link
              key={item.id}
              to={`/content/${item.content_id}`}
              className="hb-list__row hb-list__link"
            >
              <div>
                <strong>
                  {item.content_title || intl.formatMessage({ id: "content.untitled" })}
                </strong>
                <div className="hb-muted">
                  {item.platform} ·{" "}
                  {item.account_handle || item.account_name || item.social_account_id.slice(0, 8)}
                </div>
              </div>
              <div className="hb-chip-row">
                <span className="hb-badge hb-badge--muted">
                  {item.planned_date || intl.formatMessage({ id: "content.noDate" })}
                </span>
                <span className="hb-badge hb-badge--muted">#{item.queue_position}</span>
              </div>
            </Link>
          ))}
        </div>
      )}
    </section>
  );
}
