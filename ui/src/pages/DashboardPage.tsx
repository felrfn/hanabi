import { useQuery } from "@tanstack/react-query";
import { Alert } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { apiFetch } from "src/core/api";
import type { DashboardData, Distribution } from "src/core/content";
import { useTimeZone } from "src/core/timezone";

export function DashboardPage() {
  const intl = useIntl();
  const { timeZone } = useTimeZone();
  const dashboard = useQuery({
    queryKey: ["dashboard", timeZone],
    queryFn: () =>
      apiFetch<DashboardData>(`/api/v1/dashboard?timezone=${encodeURIComponent(timeZone)}`),
  });
  if (dashboard.isError) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const ready = dashboard.data?.ready ?? [];
  const scheduled = dashboard.data?.scheduled ?? [];
  const pendingComments = dashboard.data?.pending_comments ?? [];
  const linksToCheck = dashboard.data?.links_to_check ?? [];
  const openModeration = dashboard.data?.open_moderation ?? [];
  const tasks = dashboard.data?.tasks ?? [];
  return (
    <div className="hb-page">
      <section className="hb-card">
        <div className="hb-card__title-row">
          <h2>{intl.formatMessage({ id: "dashboard.tasks.title" })}</h2>
          <Link to="/tasks">{intl.formatMessage({ id: "dashboard.tasks.viewAll" })}</Link>
        </div>
        {tasks.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "dashboard.tasks.empty" })}</p>
        ) : (
          <div className="hb-list hb-dashboard-list">
            {tasks.map((task) => (
              <Link
                key={task.id}
                to={
                  task.distribution_id
                    ? `/distributions/${task.distribution_id}`
                    : task.content_id
                      ? `/content/${task.content_id}`
                      : "/tasks"
                }
                className="hb-list__row hb-list__link"
              >
                <div>
                  <strong>
                    {task.content_title ||
                      task.title ||
                      intl.formatMessage({ id: "content.untitled" })}
                  </strong>
                  <div className="hb-muted">
                    {[task.platform, task.account_handle || task.account_name, task.comment_body]
                      .filter(Boolean)
                      .join(" · ")}
                  </div>
                </div>
                <span className={`hb-badge hb-task-type hb-task-type--${task.type}`}>
                  {intl.formatMessage({ id: `tasks.type.${task.type}` })}
                </span>
              </Link>
            ))}
          </div>
        )}
      </section>
      {openModeration.length > 0 && (
        <section className="hb-card">
          <h2>{intl.formatMessage({ id: "moderation.dashboard.section" })}</h2>
          <div className="hb-list hb-dashboard-list">
            {openModeration.map((item) => (
              <Link
                key={item.id}
                to={`/moderation/${item.id}`}
                className="hb-list__row hb-list__link"
              >
                <div>
                  <strong>
                    {intl.formatMessage({ id: `moderation.caseType.${item.case_type}` })}
                  </strong>
                  <div className="hb-muted">
                    {item.reason_name}
                    {item.content_title ? ` · ${item.content_title}` : ""}
                    {item.account_handle ? ` · ${item.account_handle}` : ""}
                  </div>
                </div>
                <span className="hb-badge hb-badge--moderation-open">
                  {intl.formatMessage({ id: "moderation.status.open" })}
                </span>
              </Link>
            ))}
          </div>
        </section>
      )}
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
      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "dashboard.pendingComments" })}</h2>
        {pendingComments.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "dashboard.pendingCommentsEmpty" })}</p>
        ) : (
          <div className="hb-list hb-dashboard-list">
            {pendingComments.map((comment) => (
              <Link
                key={comment.id}
                to={`/distributions/${comment.distribution_id}`}
                className="hb-list__row hb-list__link"
              >
                <div>
                  <strong>{comment.content_title}</strong>
                  <div className="hb-muted">{comment.body || "—"}</div>
                </div>
                <span className="hb-badge hb-badge--muted">
                  {comment.platform} · {comment.account_handle}
                </span>
              </Link>
            ))}
          </div>
        )}
      </section>
      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "dashboard.linksToCheck" })}</h2>
        {linksToCheck.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "dashboard.linksToCheckEmpty" })}</p>
        ) : (
          <div className="hb-list hb-dashboard-list">
            {linksToCheck.map((usage) => (
              <Link
                key={usage.id}
                to={`/distributions/${usage.distribution_id}`}
                className="hb-list__row hb-list__link"
              >
                <div>
                  <strong>{usage.name}</strong>
                  <div className="hb-muted">{usage.url}</div>
                </div>
                <span className="hb-badge hb-badge--muted">{usage.status}</span>
              </Link>
            ))}
          </div>
        )}
      </section>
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
        <div className="hb-list hb-dashboard-list">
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
