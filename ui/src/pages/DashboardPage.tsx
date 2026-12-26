import { useIntl } from "react-intl";

export function DashboardPage() {
  const intl = useIntl();
  return (
    <section className="hb-card hb-empty">
      <h2>{intl.formatMessage({ id: "dashboard.welcome" })}</h2>
      <p>{intl.formatMessage({ id: "dashboard.empty" })}</p>
    </section>
  );
}
