import { useState } from "react";
import { Button } from "react-bootstrap";
import { useIntl } from "react-intl";

export function CopyButton({ value, label }: { value: string; label?: string }) {
  const intl = useIntl();
  const [copied, setCopied] = useState(false);
  return (
    <Button
      type="button"
      size="sm"
      variant="secondary"
      onClick={async () => {
        await navigator.clipboard.writeText(value);
        setCopied(true);
        window.setTimeout(() => setCopied(false), 1500);
      }}
    >
      {copied
        ? intl.formatMessage({ id: "common.copied" })
        : (label ?? intl.formatMessage({ id: "common.copy" }))}
    </Button>
  );
}
