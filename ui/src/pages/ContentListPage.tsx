import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Alert } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { Pagination } from "src/components/Shared/Pagination/Pagination";
import { apiFetch } from "src/core/api";
import type { ContentItem, MediaAsset } from "src/core/content";
import type { PaginationInfo } from "src/core/pagination";

const PAGE_SIZE = 24;
type ContentTab = "plan" | "cart" | "posted";

export function ContentListPage() {
  const intl = useIntl();
  const [page, setPage] = useState(1);
  const [tab, setTab] = useState<ContentTab>("plan");
  const contents = useQuery({
    queryKey: ["contents", tab, page],
    queryFn: () =>
      apiFetch<{ contents: ContentItem[]; pagination: PaginationInfo }>(
        `/api/v1/contents?stage=${tab}&page=${page}&page_size=${PAGE_SIZE}`,
      ),
  });
  const items = contents.data?.contents ?? [];
  const pagination = contents.data?.pagination;

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <p className="hb-muted">{intl.formatMessage({ id: "content.description" })}</p>
        </div>
        <Link className="btn btn-primary" to="/content/new">
          {intl.formatMessage({ id: "content.create" })}
        </Link>
      </div>
      <div className="hb-tabs" role="tablist">
        {(
          [
            ["plan", "content.tabs.plan"],
            ["cart", "content.tabs.cart"],
            ["posted", "content.tabs.posted"],
          ] as [ContentTab, string][]
        ).map(([key, label]) => (
          <button
            key={key}
            type="button"
            role="tab"
            aria-selected={tab === key}
            className={tab === key ? "is-active" : ""}
            onClick={() => {
              setTab(key);
              setPage(1);
            }}
          >
            {intl.formatMessage({ id: label })}
          </button>
        ))}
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
            <Link key={item.id} to={`/content/${item.id}`} className="hb-card hb-content-card">
              <ContentThumbnail media={item.media[0]?.media} />
              <div className="hb-content-card__body">
                <div className="hb-card__title-row">
                  <h3>{item.title}</h3>
                  <code className="hb-content-card__code">{item.public_code}</code>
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
                  {item.distributions.some((d) => d.stage === "cart") && (
                    <span className="hb-badge hb-badge--active">
                      {intl.formatMessage({ id: "content.tabs.cart" })}
                    </span>
                  )}
                </div>
              </div>
            </Link>
          ))}
        </div>
      )}
      {pagination && (
        <Pagination page={pagination.page} totalPages={pagination.total_pages} onChange={setPage} />
      )}
    </div>
  );
}

function ContentThumbnail({ media }: { media?: MediaAsset }) {
  if (!media) {
    return <div className="hb-content-card__media hb-content-card__media--empty" />;
  }
  if (media.mime_type.startsWith("video/")) {
    if (media.thumbnail_url) {
      return (
        <div className="hb-content-card__media">
          <img src={media.thumbnail_url} alt={media.original_name} />
          <span className="hb-content-card__play" aria-hidden="true">
            ▶
          </span>
        </div>
      );
    }
    return (
      <div className="hb-content-card__media">
        <video src={media.url} muted preload="metadata" aria-label={media.original_name} />
        <span className="hb-content-card__play" aria-hidden="true">
          ▶
        </span>
      </div>
    );
  }
  return (
    <div className="hb-content-card__media">
      <img src={media.url} alt={media.original_name} />
    </div>
  );
}
