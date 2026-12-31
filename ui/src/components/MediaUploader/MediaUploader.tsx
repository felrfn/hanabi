import { useCallback, useEffect, useRef, useState } from "react";
import { Button } from "react-bootstrap";
import { useIntl } from "react-intl";
import { MediaPreview } from "src/components/Shared/MediaPreview";
import { ApiError, apiFetch } from "src/core/api";
import type { MediaAsset } from "src/core/content";
import { useErrorMessage } from "src/core/i18n";

type Pending = {
  id: string;
  file: File;
  preview: string;
  status: "idle" | "uploading" | "error";
  error?: string;
};

export function MediaUploader({
  value,
  onChange,
  kind = "content",
}: {
  value: MediaAsset[];
  onChange: (next: MediaAsset[]) => void;
  kind?: "content" | "comment" | "avatar";
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const inputRef = useRef<HTMLInputElement>(null);
  const valueRef = useRef(value);
  const [pending, setPending] = useState<Pending[]>([]);
  const [dragActive, setDragActive] = useState(false);
  const [dragAssetIndex, setDragAssetIndex] = useState<number | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    valueRef.current = value;
  }, [value]);

  const addFiles = useCallback((files: File[]) => {
    setError("");
    const next = files.map((file) => ({
      id: `${file.name}-${file.size}-${Math.random().toString(36).slice(2)}`,
      file,
      preview: URL.createObjectURL(file),
      status: "idle" as const,
    }));
    setPending((current) => [...current, ...next]);
  }, []);

  useEffect(() => {
    const onPaste = (event: ClipboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (
        target &&
        (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.isContentEditable)
      ) {
        return;
      }
      const files = Array.from(event.clipboardData?.files ?? []).filter(
        (file) => file.type.startsWith("image/") || file.type.startsWith("video/"),
      );
      if (files.length > 0) {
        event.preventDefault();
        addFiles(files);
      }
    };
    window.addEventListener("paste", onPaste);
    return () => window.removeEventListener("paste", onPaste);
  }, [addFiles]);

  const removePending = (id: string) => {
    setPending((current) => {
      const item = current.find((entry) => entry.id === id);
      if (item) URL.revokeObjectURL(item.preview);
      return current.filter((entry) => entry.id !== id);
    });
  };

  const movePending = (index: number, direction: -1 | 1) => {
    const target = index + direction;
    setPending((current) => {
      if (target < 0 || target >= current.length) return current;
      const next = [...current];
      [next[index], next[target]] = [next[target], next[index]];
      return next;
    });
  };

  const uploadOne = async (item: Pending) => {
    setPending((current) =>
      current.map((entry) =>
        entry.id === item.id ? { ...entry, status: "uploading", error: undefined } : entry,
      ),
    );
    try {
      const form = new FormData();
      form.append("kind", kind);
      form.append("file", item.file);
      const response = await apiFetch<{ media: MediaAsset }>("/api/v1/media", {
        method: "POST",
        body: form,
      });
      valueRef.current = [...valueRef.current, response.media];
      onChange(valueRef.current);
      removePending(item.id);
    } catch (err) {
      setPending((current) =>
        current.map((entry) =>
          entry.id === item.id
            ? {
                ...entry,
                status: "error",
                error:
                  err instanceof ApiError
                    ? errorMessage(err.code, err.message)
                    : intl.formatMessage({ id: "error.generic" }),
              }
            : entry,
        ),
      );
    }
  };

  const uploadAll = async () => {
    setError("");
    const queued = pending.filter((item) => item.status === "idle");
    for (const item of queued) {
      await uploadOne(item);
    }
  };

  const moveAsset = (index: number, direction: -1 | 1) => {
    const target = index + direction;
    if (target < 0 || target >= value.length) return;
    const next = [...value];
    [next[index], next[target]] = [next[target], next[index]];
    onChange(next);
  };

  const removeAsset = (index: number) => {
    onChange(value.filter((_, idx) => idx !== index));
  };

  return (
    <div className="hb-uploader">
      <button
        type="button"
        className={`hb-dropzone ${dragActive ? "is-active" : ""}`}
        onClick={() => inputRef.current?.click()}
        onDragOver={(event) => {
          event.preventDefault();
          setDragActive(true);
        }}
        onDragLeave={() => setDragActive(false)}
        onDrop={(event) => {
          event.preventDefault();
          setDragActive(false);
          addFiles(Array.from(event.dataTransfer.files));
        }}
      >
        <span>{intl.formatMessage({ id: "upload.dropHint" })}</span>
        <span className="btn btn-secondary">{intl.formatMessage({ id: "upload.chooseFile" })}</span>
      </button>
      <input
        ref={inputRef}
        type="file"
        multiple
        accept="image/*,video/mp4,video/webm"
        hidden
        onChange={(event) => {
          addFiles(Array.from(event.target.files ?? []));
          event.target.value = "";
        }}
      />

      {value.length > 0 && (
        <ul className="hb-upload-list">
          {value.map((asset, index) => (
            <li
              key={asset.id}
              className="hb-upload-list__row hb-upload-list__row--draggable"
              draggable
              onDragStart={(event) => {
                setDragAssetIndex(index);
                event.dataTransfer.effectAllowed = "move";
              }}
              onDragOver={(event) => event.preventDefault()}
              onDrop={(event) => {
                event.preventDefault();
                if (dragAssetIndex === null || dragAssetIndex === index) return;
                const next = [...value];
                const [moved] = next.splice(dragAssetIndex, 1);
                next.splice(index, 0, moved);
                setDragAssetIndex(null);
                onChange(next);
              }}
              onDragEnd={() => setDragAssetIndex(null)}
            >
              <div className="hb-upload-list__info">
                <MediaPreview
                  src={asset.url}
                  mimeType={asset.mime_type}
                  name={asset.original_name}
                />
                <span>{asset.original_name}</span>
              </div>
              <div className="hb-actions">
                <Button
                  type="button"
                  size="sm"
                  variant="secondary"
                  disabled={index === 0}
                  aria-label="Move up"
                  onClick={() => moveAsset(index, -1)}
                >
                  ↑
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="secondary"
                  disabled={index === value.length - 1}
                  aria-label="Move down"
                  onClick={() => moveAsset(index, 1)}
                >
                  ↓
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="secondary"
                  onClick={() => removeAsset(index)}
                >
                  {intl.formatMessage({ id: "upload.remove" })}
                </Button>
              </div>
            </li>
          ))}
        </ul>
      )}

      {pending.length > 0 && (
        <>
          <h4 className="hb-subheading">{intl.formatMessage({ id: "upload.pending" })}</h4>
          <ul className="hb-upload-list">
            {pending.map((item, index) => (
              <li key={item.id} className="hb-upload-list__row">
                <div className="hb-upload-list__info">
                  <MediaPreview
                    src={item.preview}
                    mimeType={item.file.type}
                    name={item.file.name}
                  />
                  <span>{item.file.name}</span>
                  {item.status === "uploading" && (
                    <span className="hb-muted">
                      {intl.formatMessage({ id: "upload.uploading" })}
                    </span>
                  )}
                  {item.status === "error" && (
                    <>
                      <span className="hb-error-text">
                        {item.error || intl.formatMessage({ id: "upload.failed" })}
                      </span>
                      <Button
                        type="button"
                        size="sm"
                        variant="secondary"
                        onClick={() => void uploadOne(item)}
                      >
                        {intl.formatMessage({ id: "upload.retry" })}
                      </Button>
                    </>
                  )}
                </div>
                <div className="hb-actions">
                  <Button
                    type="button"
                    size="sm"
                    variant="secondary"
                    disabled={index === 0 || item.status === "uploading"}
                    aria-label="Move up"
                    onClick={() => movePending(index, -1)}
                  >
                    ↑
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="secondary"
                    disabled={index === pending.length - 1 || item.status === "uploading"}
                    aria-label="Move down"
                    onClick={() => movePending(index, 1)}
                  >
                    ↓
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="secondary"
                    disabled={item.status === "uploading"}
                    onClick={() => removePending(item.id)}
                  >
                    {intl.formatMessage({ id: "upload.remove" })}
                  </Button>
                </div>
              </li>
            ))}
          </ul>
          {error && <p className="hb-error-text">{error}</p>}
          <Button
            type="button"
            onClick={() => void uploadAll()}
            disabled={pending.some((item) => item.status === "uploading")}
          >
            {intl.formatMessage({ id: "upload.upload" })}
          </Button>
        </>
      )}
    </div>
  );
}
