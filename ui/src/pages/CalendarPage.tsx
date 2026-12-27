import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { Alert, Button } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { apiFetch } from "src/core/api";
import type { Distribution } from "src/core/content";
import { useLocale } from "src/core/i18n";

function monthInJakarta(): string {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: "Asia/Jakarta",
    year: "numeric",
    month: "2-digit",
  }).formatToParts(new Date());
  const year = parts.find((part) => part.type === "year")?.value ?? "2026";
  const month = parts.find((part) => part.type === "month")?.value ?? "01";
  return `${year}-${month}`;
}

function shiftMonth(month: string, delta: number): string {
  const [year, m] = month.split("-").map(Number);
  const date = new Date(Date.UTC(year, m - 1 + delta, 1));
  return `${date.getUTCFullYear()}-${String(date.getUTCMonth() + 1).padStart(2, "0")}`;
}

export function CalendarPage() {
  const intl = useIntl();
  const { locale } = useLocale();
  const current = monthInJakarta();
  const [month, setMonth] = useState(current);
  const [selectedDay, setSelectedDay] = useState(`${current}-01`);
  const calendar = useQuery({
    queryKey: ["calendar", month],
    queryFn: () =>
      apiFetch<{ month: string; items: Distribution[] }>(`/api/v1/calendar?month=${month}`),
  });
  const items = calendar.data?.items ?? [];
  const byDay = useMemo(() => {
    const map = new Map<string, Distribution[]>();
    for (const item of items) {
      const list = map.get(item.planned_date) ?? [];
      list.push(item);
      map.set(item.planned_date, list);
    }
    return map;
  }, [items]);

  const [year, monthNumber] = month.split("-").map(Number);
  const firstWeekday = new Date(Date.UTC(year, monthNumber - 1, 1)).getUTCDay();
  const daysInMonth = new Date(Date.UTC(year, monthNumber, 0)).getUTCDate();
  const cells = useMemo(() => {
    const result: Array<{ key: string; day: string | null }> = [];
    for (let index = 0; index < firstWeekday; index += 1) {
      result.push({ key: `empty-start-${month}-${index}`, day: null });
    }
    for (let day = 1; day <= daysInMonth; day += 1) {
      const value = `${month}-${String(day).padStart(2, "0")}`;
      result.push({ key: value, day: value });
    }
    return result;
  }, [daysInMonth, firstWeekday, month]);
  const weekdayNames = Array.from({ length: 7 }, (_, index) =>
    new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "Asia/Jakarta" }).format(
      new Date(Date.UTC(2026, 0, 4 + index)),
    ),
  );
  const dayItems = byDay.get(selectedDay) ?? [];

  const changeMonth = (next: string) => {
    setMonth(next);
    const nextItems = next === month ? items : [];
    const firstDated = nextItems.find((item) => item.planned_date.startsWith(next));
    setSelectedDay(firstDated?.planned_date ?? `${next}-01`);
  };

  return (
    <div className="hb-page">
      <div className="hb-toolbar hb-calendar-toolbar">
        <Button variant="secondary" size="sm" onClick={() => changeMonth(shiftMonth(month, -1))}>
          ←
        </Button>
        <strong>
          {new Intl.DateTimeFormat(locale, {
            month: "long",
            year: "numeric",
            timeZone: "Asia/Jakarta",
          }).format(new Date(Date.UTC(year, monthNumber - 1, 1)))}
        </strong>
        <Button variant="secondary" size="sm" onClick={() => changeMonth(shiftMonth(month, 1))}>
          →
        </Button>
        <Button variant="secondary" size="sm" onClick={() => changeMonth(current)}>
          {intl.formatMessage({ id: "calendar.today" })}
        </Button>
      </div>
      {calendar.isError && (
        <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
      )}
      <div className="hb-calendar-layout">
        <div className="hb-card hb-calendar-grid">
          {weekdayNames.map((name) => (
            <div key={name} className="hb-calendar-weekday">
              {name}
            </div>
          ))}
          {cells.map((cell) => {
            const day = cell.day;
            if (!day)
              return <div key={cell.key} className="hb-calendar-cell hb-calendar-cell--empty" />;
            const count = byDay.get(day)?.length ?? 0;
            const dayNumber = Number(day.slice(-2));
            return (
              <button
                key={cell.key}
                type="button"
                className={`hb-calendar-cell ${selectedDay === day ? "is-selected" : ""} ${count > 0 ? "has-items" : ""}`}
                onClick={() => setSelectedDay(day)}
              >
                <span>{dayNumber}</span>
                {count > 0 && <span className="hb-calendar-count">{count}</span>}
              </button>
            );
          })}
        </div>
        <aside className="hb-card hb-calendar-agenda">
          <h2>{selectedDay || intl.formatMessage({ id: "calendar.selectDay" })}</h2>
          {dayItems.length === 0 ? (
            <p className="hb-muted">{intl.formatMessage({ id: "calendar.emptyDay" })}</p>
          ) : (
            dayItems.map((item) => (
              <Link key={item.id} to={`/content/${item.content_id}`} className="hb-agenda-item">
                <strong>
                  {item.content_title || intl.formatMessage({ id: "content.untitled" })}
                </strong>
                <span className="hb-muted">
                  {item.platform} · {item.account_handle || item.account_name}
                </span>
                <span className="hb-badge hb-badge--muted">{item.status}</span>
              </Link>
            ))
          )}
        </aside>
      </div>
    </div>
  );
}
