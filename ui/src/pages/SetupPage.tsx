import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { FormattedMessage, useIntl } from "react-intl";
import { useNavigate } from "react-router-dom";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { useErrorMessage } from "src/core/i18n";
import { anyCloudSyncPath } from "src/core/paths";

type SetupStatus = {
  configured: boolean;
  data_dir?: string;
  config_dir?: string;
  database_path?: string;
  default_media_root?: string;
  default_credential_key_file?: string;
};

type SetupResult = {
  workspace_id: string;
  admin_id: string;
  username: string;
  media_root: string;
  credential_key: string;
  credential_key_file: string;
};

export function SetupPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const status = useQuery({
    queryKey: ["setup-status"],
    queryFn: () => apiFetch<SetupStatus>("/api/v1/setup/status"),
  });
  const [form, setForm] = useState({
    token: "",
    workspace_name: "",
    username: "",
    password: "",
    confirm_password: "",
    media_root: "",
    credential_key_file: "",
  });
  const [clientError, setClientError] = useState("");
  const [result, setResult] = useState<SetupResult | null>(null);
  const [copied, setCopied] = useState(false);
  const [confirmed, setConfirmed] = useState(false);

  useEffect(() => {
    if (status.data?.configured && !result) navigate("/login", { replace: true });
  }, [navigate, result, status.data]);

  useEffect(() => {
    if (!status.data || status.data.configured) return;
    setForm((current) => ({
      ...current,
      media_root: current.media_root || status.data.default_media_root || "",
      credential_key_file:
        current.credential_key_file || status.data.default_credential_key_file || "",
    }));
  }, [status.data]);

  const mutation = useMutation({
    mutationFn: (payload: Record<string, string>) =>
      apiJSON<SetupResult>("/api/v1/setup", "POST", payload, { skipCsrf: true }),
    onSuccess: (data) => {
      setResult(data);
      queryClient.setQueryData(["setup-status"], { configured: true });
    },
  });

  const update = (key: keyof typeof form, value: string) =>
    setForm((current) => ({ ...current, [key]: value }));

  const submit = (event: FormEvent) => {
    event.preventDefault();
    setClientError("");
    if (form.password.length < 8) {
      setClientError(intl.formatMessage({ id: "setup.error.passwordLength" }));
      return;
    }
    if (form.password !== form.confirm_password) {
      setClientError(intl.formatMessage({ id: "setup.error.passwordMismatch" }));
      return;
    }
    mutation.mutate({
      token: form.token,
      workspace_name: form.workspace_name,
      username: form.username,
      password: form.password,
      media_root: form.media_root,
      credential_key_file: form.credential_key_file,
    });
  };

  const copyKey = async () => {
    if (!result) return;
    await navigator.clipboard.writeText(result.credential_key);
    setCopied(true);
  };

  const downloadKey = () => {
    if (!result) return;
    const blob = new Blob([`${result.credential_key}\n`], { type: "text/plain" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "hanabi-credential.key";
    link.click();
    URL.revokeObjectURL(url);
  };

  if (result) {
    return (
      <main className="hb-auth-page">
        <section className="hb-card hb-auth-card">
          <h1>{intl.formatMessage({ id: "setup.key.title" })}</h1>
          <p>{intl.formatMessage({ id: "setup.key.description" })}</p>
          <pre className="hb-key-box">{result.credential_key}</pre>
          <p className="hb-muted">
            {intl.formatMessage({ id: "setup.key.file" })}:{" "}
            <code>{result.credential_key_file}</code>
          </p>
          <div className="hb-actions">
            <Button variant="secondary" onClick={copyKey} type="button">
              {intl.formatMessage({ id: copied ? "common.copied" : "common.copy" })}
            </Button>
            <Button variant="secondary" onClick={downloadKey} type="button">
              {intl.formatMessage({ id: "common.download" })}
            </Button>
          </div>
          <Form.Check
            className="hb-confirm"
            type="checkbox"
            id="setup-key-saved"
            checked={confirmed}
            onChange={(event) => setConfirmed(event.target.checked)}
            label={intl.formatMessage({ id: "setup.key.saved" })}
          />
          <Button disabled={!confirmed} onClick={() => navigate("/login", { replace: true })}>
            {intl.formatMessage({ id: "setup.key.continue" })}
          </Button>
        </section>
      </main>
    );
  }

  const submitError = mutation.error instanceof ApiError ? mutation.error : null;

  return (
    <main className="hb-auth-page">
      <section className="hb-card hb-auth-card hb-setup-card">
        <h1>{intl.formatMessage({ id: "setup.title" })}</h1>
        <p>{intl.formatMessage({ id: "setup.description" })}</p>
        {status.isLoading && <p>{intl.formatMessage({ id: "common.loading" })}</p>}
        {(clientError || submitError) && (
          <Alert variant="danger">
            {clientError || errorMessage(submitError?.code, submitError?.message)}
          </Alert>
        )}
        <Form onSubmit={submit}>
          <Form.Group className="mb-3" controlId="setup-token">
            <Form.Label>
              {intl.formatMessage({ id: "setup.token" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              value={form.token}
              onChange={(event) => update("token", event.target.value)}
              autoComplete="off"
              required
            />
            <Form.Text>{intl.formatMessage({ id: "setup.tokenHelp" })}</Form.Text>
          </Form.Group>
          <div className="hb-form-grid">
            <Form.Group controlId="setup-workspace">
              <Form.Label>
                {intl.formatMessage({ id: "setup.workspaceName" })}
                <RequiredMark />
              </Form.Label>
              <Form.Control
                value={form.workspace_name}
                onChange={(event) => update("workspace_name", event.target.value)}
                required
              />
            </Form.Group>
            <Form.Group controlId="setup-username">
              <Form.Label>
                {intl.formatMessage({ id: "setup.username" })}
                <RequiredMark />
              </Form.Label>
              <Form.Control
                value={form.username}
                onChange={(event) => update("username", event.target.value)}
                autoComplete="username"
                required
              />
            </Form.Group>
            <Form.Group controlId="setup-password">
              <Form.Label>
                {intl.formatMessage({ id: "setup.password" })}
                <RequiredMark />
              </Form.Label>
              <Form.Control
                type="password"
                value={form.password}
                onChange={(event) => update("password", event.target.value)}
                autoComplete="new-password"
                required
              />
            </Form.Group>
            <Form.Group controlId="setup-password-confirm">
              <Form.Label>
                {intl.formatMessage({ id: "setup.confirmPassword" })}
                <RequiredMark />
              </Form.Label>
              <Form.Control
                type="password"
                value={form.confirm_password}
                onChange={(event) => update("confirm_password", event.target.value)}
                autoComplete="new-password"
                required
              />
            </Form.Group>
          </div>
          <h2 className="hb-subheading">
            {intl.formatMessage({ id: "settings.locations.section" })}
          </h2>
          <p className="hb-muted">{intl.formatMessage({ id: "setup.locationsHelp" })}</p>
          <div className="hb-form-grid">
            <Form.Group controlId="setup-media-root">
              <Form.Label>
                {intl.formatMessage({ id: "setup.mediaRoot" })}
                <RequiredMark />
              </Form.Label>
              <Form.Control
                value={form.media_root}
                onChange={(event) => update("media_root", event.target.value)}
                readOnly
                required
              />
            </Form.Group>
            <Form.Group controlId="setup-key-file">
              <Form.Label>
                {intl.formatMessage({ id: "setup.credentialKeyFile" })}
                <RequiredMark />
              </Form.Label>
              <Form.Control
                value={form.credential_key_file}
                onChange={(event) => update("credential_key_file", event.target.value)}
                readOnly
                required
              />
            </Form.Group>
          </div>
          {status.data && (
            <>
              {anyCloudSyncPath([
                status.data.data_dir ?? "",
                status.data.config_dir ?? "",
                form.media_root,
                form.credential_key_file,
              ]) && (
                <Alert variant="warning">
                  {intl.formatMessage({ id: "settings.locations.cloudWarning" })}
                </Alert>
              )}
              <dl className="hb-location-list">
                <dt>{intl.formatMessage({ id: "setup.dataDir" })}</dt>
                <dd>{status.data.data_dir}</dd>
                <dt>{intl.formatMessage({ id: "setup.configDir" })}</dt>
                <dd>{status.data.config_dir}</dd>
                <dt>{intl.formatMessage({ id: "setup.databasePath" })}</dt>
                <dd>{status.data.database_path}</dd>
              </dl>
            </>
          )}
          <Button type="submit" disabled={mutation.isPending}>
            {intl.formatMessage({ id: mutation.isPending ? "setup.submitting" : "setup.submit" })}
          </Button>
        </Form>
        <p className="hb-muted hb-language-hint">
          <FormattedMessage id="settings.language.help" />
        </p>
      </section>
    </main>
  );
}
