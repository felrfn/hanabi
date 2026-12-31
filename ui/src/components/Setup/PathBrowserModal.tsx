import { useQuery } from "@tanstack/react-query";
import { type FormEvent, useEffect, useState } from "react";
import { Alert, Button, Form, ListGroup, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { ApiError, apiFetch } from "src/core/api";
import { useErrorMessage } from "src/core/i18n";
import { joinServerPath } from "src/core/paths";

type BrowseDirectory = {
  name: string;
  path: string;
  symlink: boolean;
};

type BrowseResponse = {
  path: string;
  parent: string;
  directories: BrowseDirectory[];
};

type PathBrowserModalProps = {
  mode: "directory" | "file";
  title: string;
  initialPath: string;
  initialFilename?: string;
  onSelect: (path: string) => void;
  onHide: () => void;
  browseEndpoint?: string;
};

export function PathBrowserModal({
  mode,
  title,
  initialPath,
  initialFilename,
  onSelect,
  onHide,
  browseEndpoint = "/api/v1/setup/browse",
}: PathBrowserModalProps) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const [requestedPath, setRequestedPath] = useState(initialPath);
  const [pathInput, setPathInput] = useState(initialPath);
  const [filename, setFilename] = useState(initialFilename ?? "credential.key");
  const [inputError, setInputError] = useState("");
  const [filenameError, setFilenameError] = useState("");

  const browse = useQuery({
    queryKey: ["path-browse", browseEndpoint, requestedPath],
    queryFn: () =>
      apiFetch<BrowseResponse>(`${browseEndpoint}?path=${encodeURIComponent(requestedPath)}`),
    retry: false,
  });

  const currentPath = browse.data?.path;
  useEffect(() => {
    if (currentPath) setPathInput(currentPath);
  }, [currentPath]);

  const navigate = (nextPath: string) => {
    const trimmed = nextPath.trim();
    if (!trimmed) {
      setInputError(intl.formatMessage({ id: "setup.browser.pathRequired" }));
      return;
    }
    setInputError("");
    if (trimmed === requestedPath) {
      void browse.refetch();
      return;
    }
    setPathInput(trimmed);
    setRequestedPath(trimmed);
  };

  const submitPath = (event: FormEvent) => {
    event.preventDefault();
    navigate(pathInput);
  };

  const selectFile = () => {
    if (!browse.data) return;
    const name = filename.trim();
    if (!name || name === "." || name === ".." || name.includes("/") || name.includes("\\")) {
      setFilenameError(intl.formatMessage({ id: "setup.browser.invalidFilename" }));
      return;
    }
    setFilenameError("");
    onSelect(joinServerPath(browse.data.path, name));
  };

  const queryError =
    browse.error instanceof ApiError
      ? errorMessage(browse.error.code, browse.error.message)
      : browse.error
        ? intl.formatMessage({ id: "error.generic" })
        : "";
  const error = inputError || queryError;

  return (
    <Modal show onHide={onHide} centered size="lg" backdrop="static" enforceFocus>
      <Modal.Header closeButton>
        <Modal.Title as="h2">{title}</Modal.Title>
      </Modal.Header>
      <Modal.Body>
        <p className="hb-muted">{intl.formatMessage({ id: "setup.browser.note" })}</p>
        <Form onSubmit={submitPath}>
          <Form.Group controlId="setup-browser-path">
            <Form.Label>{intl.formatMessage({ id: "setup.browser.pathLabel" })}</Form.Label>
            <div className="hb-path-input">
              <Form.Control
                value={pathInput}
                onChange={(event) => setPathInput(event.target.value)}
                autoComplete="off"
              />
              <Button type="submit" variant="secondary">
                {intl.formatMessage({ id: "setup.browser.go" })}
              </Button>
            </div>
          </Form.Group>
        </Form>
        <div className="hb-toolbar hb-browser-shortcuts">
          <Button type="button" variant="outline-secondary" size="sm" onClick={() => navigate("~")}>
            {intl.formatMessage({ id: "setup.browser.home" })}
          </Button>
          <Button type="button" variant="outline-secondary" size="sm" onClick={() => navigate("/")}>
            {intl.formatMessage({ id: "setup.browser.root" })}
          </Button>
          {browse.data?.parent && (
            <Button
              type="button"
              variant="outline-secondary"
              size="sm"
              onClick={() => navigate(browse.data?.parent ?? "")}
            >
              {intl.formatMessage({ id: "setup.browser.parent" })}
            </Button>
          )}
        </div>
        {error && <Alert variant="danger">{error}</Alert>}
        {browse.isLoading && <p>{intl.formatMessage({ id: "common.loading" })}</p>}
        {browse.data && (
          <ListGroup className="hb-browser-list">
            {browse.data.directories.length === 0 ? (
              <ListGroup.Item>{intl.formatMessage({ id: "setup.browser.empty" })}</ListGroup.Item>
            ) : (
              browse.data.directories.map((directory) => (
                <ListGroup.Item
                  action
                  as="button"
                  type="button"
                  key={directory.path}
                  onClick={() => navigate(directory.path)}
                >
                  {directory.name}
                  {directory.symlink
                    ? ` (${intl.formatMessage({ id: "setup.browser.symlink" })})`
                    : ""}
                </ListGroup.Item>
              ))
            )}
          </ListGroup>
        )}
        {mode === "file" && (
          <Form.Group className="mt-3" controlId="setup-browser-filename">
            <Form.Label>{intl.formatMessage({ id: "setup.browser.filename" })}</Form.Label>
            <Form.Control
              value={filename}
              onChange={(event) => setFilename(event.target.value)}
              autoComplete="off"
            />
            {filenameError && <Form.Text className="text-danger">{filenameError}</Form.Text>}
          </Form.Group>
        )}
      </Modal.Body>
      <Modal.Footer>
        <Button type="button" variant="secondary" onClick={onHide}>
          {intl.formatMessage({ id: "common.cancel" })}
        </Button>
        {mode === "directory" ? (
          <Button
            type="button"
            disabled={!browse.data || browse.isFetching}
            onClick={() => {
              if (browse.data) onSelect(browse.data.path);
            }}
          >
            {intl.formatMessage({ id: "setup.browser.useFolder" })}
          </Button>
        ) : (
          <Button type="button" disabled={!browse.data || browse.isFetching} onClick={selectFile}>
            {intl.formatMessage({ id: "setup.browser.useFile" })}
          </Button>
        )}
      </Modal.Footer>
    </Modal>
  );
}
