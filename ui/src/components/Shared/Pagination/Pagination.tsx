import { Button } from "react-bootstrap";
import { useIntl } from "react-intl";

export function Pagination({
  page,
  totalPages,
  onChange,
}: {
  page: number;
  totalPages: number;
  onChange: (page: number) => void;
}) {
  const intl = useIntl();
  if (totalPages <= 1) return null;
  return (
    <nav className="hb-pagination" aria-label={intl.formatMessage({ id: "pagination.label" })}>
      <Button size="sm" variant="secondary" disabled={page <= 1} onClick={() => onChange(page - 1)}>
        {intl.formatMessage({ id: "pagination.previous" })}
      </Button>
      <span className="hb-muted">
        {intl.formatMessage({ id: "pagination.pageInfo" }, { page, totalPages })}
      </span>
      <Button
        size="sm"
        variant="secondary"
        disabled={page >= totalPages}
        onClick={() => onChange(page + 1)}
      >
        {intl.formatMessage({ id: "pagination.next" })}
      </Button>
    </nav>
  );
}
