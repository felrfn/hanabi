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
      <Button
        size="sm"
        variant="secondary"
        disabled={page <= 1}
        aria-label={intl.formatMessage({ id: "pagination.previous" })}
        title={intl.formatMessage({ id: "pagination.previous" })}
        onClick={() => onChange(page - 1)}
      >
        {"<"}
      </Button>
      <span className="hb-muted">
        {intl.formatMessage({ id: "pagination.pageInfo" }, { page, totalPages })}
      </span>
      <Button
        size="sm"
        variant="secondary"
        disabled={page >= totalPages}
        aria-label={intl.formatMessage({ id: "pagination.next" })}
        title={intl.formatMessage({ id: "pagination.next" })}
        onClick={() => onChange(page + 1)}
      >
        {">"}
      </Button>
    </nav>
  );
}
