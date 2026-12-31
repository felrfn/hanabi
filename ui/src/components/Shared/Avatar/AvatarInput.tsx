import { useState } from "react";
import { Button } from "react-bootstrap";
import { useIntl } from "react-intl";
import { ApiError, apiFetch } from "src/core/api";
import type { MediaAsset } from "src/core/content";
import { useErrorMessage } from "src/core/i18n";
import { Avatar } from "./Avatar";

export function AvatarInput({
  name,
  valueUrl,
  onChange,
}: {
  name: string;
  valueUrl?: string;
  onChange: (mediaID: string) => void;
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState("");
  return (
    <div className="hb-avatar-input">
      <Avatar src={valueUrl} name={name || "?"} size={56} />
      <div className="hb-avatar-input__actions">
        <label className="btn btn-sm btn-secondary mb-0">
          {intl.formatMessage({ id: "accounts.avatar.upload" })}
          <input
            type="file"
            accept="image/*"
            hidden
            onChange={async (event) => {
              const file = event.target.files?.[0];
              event.target.value = "";
              if (!file) return;
              setError("");
              setUploading(true);
              try {
                const form = new FormData();
                form.append("kind", "avatar");
                form.append("file", file);
                const result = await apiFetch<{ media: MediaAsset }>("/api/v1/media", {
                  method: "POST",
                  body: form,
                });
                onChange(result.media.id);
              } catch (err) {
                setError(
                  err instanceof ApiError
                    ? errorMessage(err.code, err.message)
                    : intl.formatMessage({ id: "error.generic" }),
                );
              } finally {
                setUploading(false);
              }
            }}
          />
        </label>
        {valueUrl && (
          <Button
            type="button"
            size="sm"
            variant="secondary"
            disabled={uploading}
            onClick={() => onChange("")}
          >
            {intl.formatMessage({ id: "accounts.avatar.remove" })}
          </Button>
        )}
      </div>
      {uploading && (
        <span className="hb-muted">{intl.formatMessage({ id: "upload.uploading" })}</span>
      )}
      {error && <span className="hb-error-text">{error}</span>}
    </div>
  );
}
