import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { Pagination } from "src/components/Shared/Pagination/Pagination";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import type { ContentItem, MediaAsset } from "src/core/content";
import { useErrorMessage } from "src/core/i18n";
import type { PaginationInfo } from "src/core/pagination";

const PAGE_SIZE = 24;
type ContentTab = "plan" | "cart" | "posted";

export function ContentListPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [tab, setTab] = useState<ContentTab>("plan");
  const [selected, setSelected] = useState<string[]>([]);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const contents = useQuery({
    queryKey: ["contents", tab, page],
    queryFn: () =>
      apiFetch<{ contents: ContentItem[]; pagination: PaginationInfo }>(
        `/api/v1/contents?stage=${tab}&page=${page}&page_size=${PAGE_SIZE}`,
      ),
  });
  const moveToCart = useMutation({
    mutationFn: () =>
      apiJSON<{ moved: number }>("/api/v1/contents/move-to-cart", "POST", {
        content_ids: selected,
      }),
    onSuccess: async (data) => {
      setSelected([]);
      setError("");
      setNotice(intl.formatMessage({ id: "content.movedToCart" }, { count: data.moved }));
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["contents"] }),
        queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
      ]);
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const items = contents.data?.contents ?? [];
  const pagination = contents.data?.pagination;
  const toggleSelected = (id: string) =>
    setSelected((current) =>
      current.includes(id) ? current.filter((item) => item !== id) : [...current, id],
    );

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <p className="hb-muted">{intl.formatMessage({ id: "content.description" })}</p>
        </div>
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
              setSelected([]);
              setNotice("");
            }}
          >
            {intl.formatMessage({ id: label })}
          </button>
        ))}
      </div>
      {notice && (
        <Alert variant="success" dismissible onClose={() => setNotice("")}>
          {notice}
        </Alert>
      )}
      {error && (
        <Alert variant="danger" dismissible onClose={() => setError("")}>
          {error}
        </Alert>
      )}
      {contents.isError && (
        <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
      )}
      {tab === "plan" && selected.length > 0 && (
        <div className="hb-bulk-bar">
          <span>
            {intl.formatMessage({ id: "content.selectedCount" }, { count: selected.length })}
          </span>
          <Button size="sm" disabled={moveToCart.isPending} onClick={() => moveToCart.mutate()}>
            {intl.formatMessage({ id: "content.moveSelectedToCart" })}
          </Button>
          <Button size="sm" variant="secondary" onClick={() => setSelected([])}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
        </div>
      )}
      {items.length === 0 && tab === "posted" ? (
        <div className="hb-card hb-empty">
          <p>{intl.formatMessage({ id: "content.postedEmpty" })}</p>
        </div>
      ) : (
        <div className="hb-content-grid">
          {tab === "plan" && (
            <Link to="/content/new" className="hb-card hb-content-card hb-create-card">
              <span className="hb-create-card__plus" aria-hidden="true">
                +
              </span>
              <span>{intl.formatMessage({ id: "content.create" })}</span>
            </Link>
          )}
          {tab === "cart" && (
            <button
              type="button"
              className="hb-card hb-content-card hb-create-card"
              onClick={() => {
                setTab("plan");
                setPage(1);
              }}
            >
              <span className="hb-create-card__plus" aria-hidden="true">
                +
              </span>
              <span>{intl.formatMessage({ id: "content.addFromPlan" })}</span>
            </button>
          )}
          {items.map((item) => (
            <article key={item.id} className="hb-card hb-content-card">
              {tab === "plan" && (
                <input
                  type="checkbox"
                  className="hb-content-card__select"
                  aria-label={intl.formatMessage(
                    { id: "content.selectContent" },
                    { title: item.title },
                  )}
                  checked={selected.includes(item.id)}
                  onChange={() => toggleSelected(item.id)}
                />
              )}
              <Link to={`/content/${item.id}`} className="hb-content-card__link">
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
                  </div>
                </div>
              </Link>
            </article>
          ))}
        </div>
      )}
      {items.length === 0 && tab === "cart" && (
        <p className="hb-muted">{intl.formatMessage({ id: "content.cartEmpty" })}</p>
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
