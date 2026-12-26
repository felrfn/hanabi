import { useIntl } from "react-intl";

export function PlaceholderPage() {
  const intl = useIntl();
  return (
    <section className="hb-card hb-empty">
      <h2>{intl.formatMessage({ id: "page.placeholder.title" })}</h2>
      <p>{intl.formatMessage({ id: "page.placeholder.description" })}</p>
    </section>
  );
}
