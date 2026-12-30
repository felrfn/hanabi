import { useState } from "react";
import { useIntl } from "react-intl";

export function ClickableCode({ value }: { value: string }) {
  const intl = useIntl();
  const [copied, setCopied] = useState(false);
  return (
    <button
      type="button"
      className="hb-code-copy"
      title={intl.formatMessage({ id: "content.copyCode" })}
      onClick={async () => {
        await navigator.clipboard.writeText(value);
        setCopied(true);
        window.setTimeout(() => setCopied(false), 1500);
      }}
    >
      {copied ? intl.formatMessage({ id: "common.copied" }) : value}
    </button>
  );
}
