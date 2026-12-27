import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { useErrorMessage, useLocale } from "src/core/i18n";
import { anyCloudSyncPath } from "src/core/paths";
import { type ThemePreference, useTheme } from "src/core/theme";
import type { UpdateStatus } from "src/core/update";

type SettingsResponse = {
  workspace: { name: string };
  admin: { username: string };
  locations: {
    data_dir: string;
    config_dir: string;
    database_path: string;
    media_root: string;
    credential_key_file: string;
  };
  credential_key: { available: boolean; path: string };
  settings: {
    media_root: string;
    max_upload_bytes: number;
    allowed_mime_types: string;
    upload_interval_unit: string;
    upload_interval_value: number;
    update_check_enabled: boolean;
  };
  version: string;
};

export function SettingsPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const { locale, setLocale, locales } = useLocale();
  const { preference, setPreference } = useTheme();
  const settings = useQuery({
    queryKey: ["settings"],
    queryFn: () => apiFetch<SettingsResponse>("/api/v1/settings"),
  });
  const updateStatus = useQuery({
    queryKey: ["update"],
    queryFn: () => apiFetch<{ update: UpdateStatus }>("/api/v1/update"),
    enabled: settings.isSuccess,
  });
  const [workspaceName, setWorkspaceName] = useState("");
  const [username, setUsername] = useState("");
  const [passwordForm, setPasswordForm] = useState({ current: "", next: "" });
  const [workspaceSaved, setWorkspaceSaved] = useState(false);
  const [passwordSaved, setPasswordSaved] = useState(false);
  const [intervalUnit, setIntervalUnit] = useState<"" | "days" | "months">("");
  const [intervalValue, setIntervalValue] = useState(1);
  const [queueSaved, setQueueSaved] = useState(false);
  const [autoCheck, setAutoCheck] = useState(true);
  const [updateError, setUpdateError] = useState("");

  useEffect(() => {
    if (!settings.data) return;
    setWorkspaceName(settings.data.workspace.name);
    setUsername(settings.data.admin.username);
    setIntervalUnit((settings.data.settings.upload_interval_unit as "" | "days" | "months") || "");
    setIntervalValue(settings.data.settings.upload_interval_value || 1);
    setAutoCheck(settings.data.settings.update_check_enabled);
  }, [settings.data]);

  const saveSettings = useMutation({
    mutationFn: () =>
      apiJSON<{ saved: boolean }>("/api/v1/settings", "PATCH", {
        workspace_name: workspaceName,
        username,
      }),
    onSuccess: async () => {
      setWorkspaceSaved(true);
      await queryClient.invalidateQueries({ queryKey: ["settings"] });
      await queryClient.invalidateQueries({ queryKey: ["session"] });
    },
  });

  const saveQueue = useMutation({
    mutationFn: () =>
      apiJSON<{ saved: boolean }>("/api/v1/settings", "PATCH", {
        upload_interval_unit: intervalUnit,
        upload_interval_value: intervalValue,
      }),
    onSuccess: async () => {
      setQueueSaved(true);
      await queryClient.invalidateQueries({ queryKey: ["settings"] });
    },
  });

  const saveAutoCheck = useMutation({
    mutationFn: (enabled: boolean) =>
      apiJSON<{ saved: boolean }>("/api/v1/settings", "PATCH", {
        update_check_enabled: enabled,
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["settings"] });
      await queryClient.invalidateQueries({ queryKey: ["update"] });
    },
  });
  const checkUpdate = useMutation({
    mutationFn: () => apiJSON<{ update: UpdateStatus }>("/api/v1/update/check", "POST", {}),
    onSuccess: (data) => queryClient.setQueryData(["update"], data),
    onError: (err) =>
      setUpdateError(err instanceof ApiError ? errorMessage(err.code, err.message) : "error"),
  });

  const changePassword = useMutation({
    mutationFn: () =>
      apiJSON<{ saved: boolean }>("/api/v1/settings/password", "POST", {
        current_password: passwordForm.current,
        new_password: passwordForm.next,
      }),
    onSuccess: () => {
      setPasswordSaved(true);
      setPasswordForm({ current: "", next: "" });
    },
  });

  const submitSettings = (event: FormEvent) => {
    event.preventDefault();
    setWorkspaceSaved(false);
    saveSettings.mutate();
  };

  const submitPassword = (event: FormEvent) => {
    event.preventDefault();
    setPasswordSaved(false);
    changePassword.mutate();
  };

  const settingsError = saveSettings.error instanceof ApiError ? saveSettings.error : null;
  const passwordError = changePassword.error instanceof ApiError ? changePassword.error : null;
  const queueError = saveQueue.error instanceof ApiError ? saveQueue.error : null;

  if (settings.isLoading) {
    return <p>{intl.formatMessage({ id: "common.loading" })}</p>;
  }
  if (settings.isError || !settings.data) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const data = settings.data;

  return (
    <div className="hb-settings-grid">
      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.workspace.section" })}</h2>
        {workspaceSaved && (
          <Alert variant="success">{intl.formatMessage({ id: "common.saved" })}</Alert>
        )}
        {settingsError && (
          <Alert variant="danger">{errorMessage(settingsError.code, settingsError.message)}</Alert>
        )}
        <Form onSubmit={submitSettings}>
          <Form.Group className="mb-3" controlId="settings-workspace-name">
            <Form.Label>
              {intl.formatMessage({ id: "settings.workspace.name" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              value={workspaceName}
              onChange={(event) => setWorkspaceName(event.target.value)}
              required
            />
          </Form.Group>
          <Form.Group className="mb-3" controlId="settings-username">
            <Form.Label>
              {intl.formatMessage({ id: "settings.admin.username" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              autoComplete="username"
              required
            />
          </Form.Group>
          <Button type="submit" disabled={saveSettings.isPending}>
            {intl.formatMessage({ id: saveSettings.isPending ? "common.saving" : "common.save" })}
          </Button>
        </Form>
      </section>

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.admin.changePassword" })}</h2>
        {passwordSaved && (
          <Alert variant="success">
            {intl.formatMessage({ id: "settings.admin.passwordUpdated" })}
          </Alert>
        )}
        {passwordError && (
          <Alert variant="danger">{errorMessage(passwordError.code, passwordError.message)}</Alert>
        )}
        <Form onSubmit={submitPassword}>
          <Form.Group className="mb-3" controlId="settings-current-password">
            <Form.Label>
              {intl.formatMessage({ id: "settings.admin.currentPassword" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              type="password"
              value={passwordForm.current}
              onChange={(event) =>
                setPasswordForm({ ...passwordForm, current: event.target.value })
              }
              autoComplete="current-password"
              required
            />
          </Form.Group>
          <Form.Group className="mb-3" controlId="settings-new-password">
            <Form.Label>
              {intl.formatMessage({ id: "settings.admin.newPassword" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              type="password"
              value={passwordForm.next}
              onChange={(event) => setPasswordForm({ ...passwordForm, next: event.target.value })}
              autoComplete="new-password"
              required
            />
          </Form.Group>
          <Button type="submit" disabled={changePassword.isPending}>
            {intl.formatMessage({ id: "settings.admin.updatePassword" })}
          </Button>
        </Form>
      </section>

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.locations.section" })}</h2>
        <p className="hb-muted">{intl.formatMessage({ id: "settings.locations.help" })}</p>
        {anyCloudSyncPath([
          data.locations.data_dir,
          data.locations.config_dir,
          data.locations.database_path,
          data.locations.media_root,
          data.locations.credential_key_file,
        ]) && (
          <Alert variant="warning">
            {intl.formatMessage({ id: "settings.locations.cloudWarning" })}
          </Alert>
        )}
        <dl className="hb-location-list">
          <dt>{intl.formatMessage({ id: "settings.locations.database" })}</dt>
          <dd>{data.locations.database_path}</dd>
          <dt>{intl.formatMessage({ id: "settings.locations.media" })}</dt>
          <dd>{data.locations.media_root}</dd>
          <dt>{intl.formatMessage({ id: "settings.locations.config" })}</dt>
          <dd>{data.locations.config_dir}</dd>
          <dt>{intl.formatMessage({ id: "settings.locations.credentialKey" })}</dt>
          <dd>{data.locations.credential_key_file}</dd>
        </dl>
      </section>

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.credentials.section" })}</h2>
        <p>
          {intl.formatMessage({
            id: data.credential_key.available
              ? "settings.credentials.available"
              : "settings.credentials.unavailable",
          })}
        </p>
      </section>

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.data.section" })}</h2>
        <p>{intl.formatMessage({ id: "settings.data.backupHelp" })}</p>
        <Button as="a" href="/api/v1/database/backup" variant="secondary">
          {intl.formatMessage({ id: "settings.data.downloadBackup" })}
        </Button>
      </section>

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.queue.section" })}</h2>
        {queueSaved && (
          <Alert variant="success">{intl.formatMessage({ id: "common.saved" })}</Alert>
        )}
        {queueError && (
          <Alert variant="danger">{errorMessage(queueError.code, queueError.message)}</Alert>
        )}
        <Form
          onSubmit={(event) => {
            event.preventDefault();
            setQueueSaved(false);
            saveQueue.mutate();
          }}
        >
          <Form.Group className="mb-3" controlId="settings-queue-interval">
            <Form.Label>{intl.formatMessage({ id: "settings.queue.interval" })}</Form.Label>
            <Form.Select
              value={intervalUnit}
              onChange={(event) => setIntervalUnit(event.target.value as "" | "days" | "months")}
            >
              <option value="">{intl.formatMessage({ id: "settings.queue.inherit" })}</option>
              <option value="days">{intl.formatMessage({ id: "settings.queue.days" })}</option>
              <option value="months">{intl.formatMessage({ id: "settings.queue.months" })}</option>
            </Form.Select>
            <Form.Text>{intl.formatMessage({ id: "settings.queue.help" })}</Form.Text>
          </Form.Group>
          {intervalUnit && (
            <Form.Group className="mb-3" controlId="settings-queue-interval-value">
              <Form.Label>{intl.formatMessage({ id: "settings.queue.value" })}</Form.Label>
              <Form.Control
                type="number"
                min={1}
                max={365}
                value={intervalValue}
                onChange={(event) => setIntervalValue(Number(event.target.value))}
              />
            </Form.Group>
          )}
          <Button type="submit" disabled={saveQueue.isPending}>
            {intl.formatMessage({ id: "common.save" })}
          </Button>
        </Form>
      </section>

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.updates.section" })}</h2>
        {updateError && <Alert variant="danger">{updateError}</Alert>}
        {updateStatus.data?.update && (
          <>
            <dl className="hb-location-list">
              <dt>{intl.formatMessage({ id: "update.currentVersion" })}</dt>
              <dd>{updateStatus.data.update.current_version}</dd>
              <dt>{intl.formatMessage({ id: "update.latestVersion" })}</dt>
              <dd>
                {updateStatus.data.update.latest_version ||
                  updateStatus.data.update.latest_tag ||
                  "—"}
              </dd>
              <dt>{intl.formatMessage({ id: "update.lastChecked" })}</dt>
              <dd>
                {updateStatus.data.update.last_checked_at ||
                  intl.formatMessage({ id: "update.never" })}
              </dd>
            </dl>
            <p>
              {intl.formatMessage({
                id: updateStatus.data.update.update_available
                  ? "update.available"
                  : "update.upToDate",
              })}
            </p>
            {updateStatus.data.update.last_error && (
              <Alert variant="warning">{updateStatus.data.update.last_error}</Alert>
            )}
          </>
        )}
        <Form.Check
          className="mb-3"
          type="switch"
          id="settings-update-auto"
          checked={autoCheck}
          onChange={(event) => {
            setAutoCheck(event.target.checked);
            saveAutoCheck.mutate(event.target.checked);
          }}
          label={intl.formatMessage({ id: "update.autoCheck" })}
        />
        <p className="hb-muted">{intl.formatMessage({ id: "update.autoCheckHelp" })}</p>
        <Button
          variant="secondary"
          onClick={() => {
            setUpdateError("");
            checkUpdate.mutate();
          }}
          disabled={checkUpdate.isPending}
        >
          {intl.formatMessage({
            id: checkUpdate.isPending ? "update.checking" : "update.checkNow",
          })}
        </Button>
      </section>

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.language.section" })}</h2>
        <Form.Group controlId="settings-language">
          <Form.Label>{intl.formatMessage({ id: "settings.language.label" })}</Form.Label>
          <Form.Select value={locale} onChange={(event) => setLocale(event.target.value)}>
            {locales.map((item) => (
              <option key={item.locale} value={item.locale}>
                {item.name}
              </option>
            ))}
          </Form.Select>
          <Form.Text>{intl.formatMessage({ id: "settings.language.help" })}</Form.Text>
        </Form.Group>
      </section>

      <section className="hb-card">
        <h2>{intl.formatMessage({ id: "settings.appearance.section" })}</h2>
        <Form.Group controlId="settings-theme">
          <Form.Label>{intl.formatMessage({ id: "settings.appearance.label" })}</Form.Label>
          <Form.Select
            value={preference}
            onChange={(event) => setPreference(event.target.value as ThemePreference)}
          >
            <option value="system">{intl.formatMessage({ id: "theme.system" })}</option>
            <option value="light">{intl.formatMessage({ id: "theme.light" })}</option>
            <option value="dark">{intl.formatMessage({ id: "theme.dark" })}</option>
          </Form.Select>
          <Form.Text>{intl.formatMessage({ id: "settings.appearance.help" })}</Form.Text>
        </Form.Group>
        <p className="hb-version">{data.version}</p>
      </section>
      <p className="hb-muted hb-span-all">{intl.formatMessage({ id: "settings.description" })}</p>
    </div>
  );
}
