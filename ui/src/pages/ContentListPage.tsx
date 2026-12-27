import { useQuery } from "@tanstack/react-query";
import { Alert } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { apiFetch } from "src/core/api";
import type { ContentItem } from "src/core/content";

export function ContentListPage() {
  const intl = useIntl();
  const contents = useQuery({
    queryKey: ["contents"],
    queryFn: () => apiFetch<{ contents: ContentItem[] }>("/api/v1/contents"),
  });
  const items = contents.data?.contents ?? [];

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <h2>{intl.formatMessage({ id: "nav.content" })}</h2>
          <p className="hb-muted">{intl.formatMessage({ id: "content.description" })}</p>
        </div>
        <Link className="btn btn-primary" to="/content/new">
          {intl.formatMessage({ id: "content.create" })}
        </Link>
      </div>
      {contents.isError && (
        <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
      )}
      {items.length === 0 && !contents.isLoading ? (
        <div className="hb-card hb-empty">
          <p>{intl.formatMessage({ id: "content.empty" })}</p>
          <Link className="btn btn-primary" to="/content/new">
            {intl.formatMessage({ id: "content.create" })}
          </Link>
        </div>
      ) : (
        <div className="hb-account-grid">
          {items.map((item) => (
            <article key={item.id} className="hb-card">
              <div className="hb-card__title-row">
                <h3>
                  <Link to={`/content/${item.id}`}>{item.title}</Link>
                </h3>
                <span className="hb-badge hb-badge--muted">{item.public_code}</span>
              </div>
              <p className="hb-muted hb-caption-preview">{item.caption || "—"}</p>
              <div className="hb-chip-row">
                {item.variants.map((variant) => (
                  <span className="hb-badge hb-badge--muted" key={variant.id}>
                    {variant.platform}
                  </span>
                ))}
                <span className="hb-badge hb-badge--muted">
                  {intl.formatMessage(
                    { id: "content.targetCount" },
                    { count: item.distributions.length },
                  )}
                </span>
              </div>
              <div className="hb-card__footer">
                <Link to={`/content/${item.id}`}>{intl.formatMessage({ id: "common.view" })}</Link>
              </div>
            </article>
          ))}
        </div>
      )}
    </div>
  );
}
