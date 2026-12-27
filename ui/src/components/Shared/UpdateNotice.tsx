import { faBell } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Button, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import ReactMarkdown, { type Components } from "react-markdown";
import { apiFetch, apiJSON } from "src/core/api";
import type { UpdateStatus } from "src/core/update";

const markdownComponents: Components = {
  a: ({ href, children }) => {
    if (!href || !/^https?:\/\//i.test(href)) return <span>{children}</span>;
    return (
      <a href={href} target="_blank" rel="noopener noreferrer">
        {children}
      </a>
    );
  },
};

export function UpdateNotice() {
  const intl = useIntl();
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const update = useQuery({
    queryKey: ["update"],
    queryFn: () => apiFetch<{ update: UpdateStatus }>("/api/v1/update"),
    staleTime: 5 * 60 * 1000,
  });
  const dismiss = useMutation({
    mutationFn: (version: string) =>
      apiJSON<{ update: UpdateStatus }>("/api/v1/update/dismiss", "POST", { version }),
    onSuccess: async () => {
      setOpen(false);
      await queryClient.invalidateQueries({ queryKey: ["update"] });
    },
  });
  const status = update.data?.update;
  if (!status?.update_available) return null;
  const version = status.latest_version || status.latest_tag;
  return (
    <>
      <button
        type="button"
        className="hb-icon-button hb-update-indicator"
        aria-label={intl.formatMessage({ id: "update.indicator" })}
        title={intl.formatMessage({ id: "update.indicator" })}
        onClick={() => setOpen(true)}
      >
        <FontAwesomeIcon icon={faBell} aria-hidden="true" />
        <span className="hb-update-dot" aria-hidden="true" />
      </button>
      <Modal show={open} onHide={() => setOpen(false)} centered scrollable>
        <Modal.Header closeButton>
          <Modal.Title>{intl.formatMessage({ id: "update.indicator" })}</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          <p className="hb-muted">
            {intl.formatMessage({ id: "update.currentVersion" })}: {status.current_version} ·{" "}
            {intl.formatMessage({ id: "update.latestVersion" })}: {version}
          </p>
          <h3 className="hb-subheading">{intl.formatMessage({ id: "update.releaseNotes" })}</h3>
          <div className="hb-markdown">
            <ReactMarkdown components={markdownComponents}>{status.changelog}</ReactMarkdown>
          </div>
        </Modal.Body>
        <Modal.Footer>
          <Button
            variant="secondary"
            onClick={() => dismiss.mutate(version)}
            disabled={dismiss.isPending}
          >
            {intl.formatMessage({ id: "update.ignoreVersion" })}
          </Button>
          {status.release_url && (
            <a
              className="btn btn-primary"
              href={status.release_url}
              target="_blank"
              rel="noopener noreferrer"
            >
              {intl.formatMessage({ id: "update.openRelease" })}
            </a>
          )}
        </Modal.Footer>
      </Modal>
    </>
  );
}
