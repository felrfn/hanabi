import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useNavigate, useParams } from "react-router-dom";
import { AvatarInput } from "src/components/Shared/Avatar/AvatarInput";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import type { AccountCategory, AccountProfile, Platform, ProfilePayload } from "src/core/accounts";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { useErrorMessage } from "src/core/i18n";

export function AccountFormPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { profileId } = useParams();
  const editing = Boolean(profileId);
  const platforms = useQuery({
    queryKey: ["platforms"],
    queryFn: () => apiFetch<{ platforms: Platform[] }>("/api/v1/platforms"),
  });
  const categories = useQuery({
    queryKey: ["categories"],
    queryFn: () => apiFetch<{ categories: AccountCategory[] }>("/api/v1/categories"),
  });
  const profile = useQuery({
    queryKey: ["profile", profileId],
    queryFn: () => apiFetch<{ profile: AccountProfile }>(`/api/v1/accounts/${profileId}`),
    enabled: editing,
  });

  const [form, setForm] = useState({
    name: "",
    login_identifier: "",
    login_method: "password" as "password" | "google_sso",
    password: "",
    credential_notes: "",
    account_notes: "",
    platforms: [] as string[],
    category_ids: [] as string[],
    default_upload_interval_unit: "" as "" | "days" | "months",
    default_upload_interval_value: 1,
    archived: false,
  });
  const [avatarURL, setAvatarURL] = useState("");
  const [avatarMediaID, setAvatarMediaID] = useState("");
  const [avatarChanged, setAvatarChanged] = useState(false);

  useEffect(() => {
    if (!profile.data) return;
    const p = profile.data.profile;
    setForm((current) => ({
      ...current,
      name: p.name,
      login_identifier: p.login_identifier,
      login_method: p.login_method,
      account_notes: p.account_notes,
      category_ids: p.categories.map((category) => category.id),
      default_upload_interval_unit: p.default_upload_interval_unit,
      default_upload_interval_value: p.default_upload_interval_value || 1,
      archived: p.archived,
    }));
    setAvatarURL(p.avatar_url ?? "");
  }, [profile.data]);

  const toggle = (key: "platforms" | "category_ids", id: string) =>
    setForm((current) => ({
      ...current,
      [key]: current[key].includes(id)
        ? current[key].filter((item) => item !== id)
        : [...current[key], id],
    }));

  const save = useMutation({
    mutationFn: (payload: ProfilePayload) =>
      editing
        ? apiJSON<{ profile: AccountProfile }>(`/api/v1/accounts/${profileId}`, "PATCH", payload)
        : apiJSON<{ profile: AccountProfile }>("/api/v1/accounts", "POST", payload),
    onSuccess: async (data) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["profiles"] }),
        queryClient.invalidateQueries({ queryKey: ["profile", data.profile.id] }),
        queryClient.invalidateQueries({ queryKey: ["archive"] }),
      ]);
      navigate(`/accounts/${data.profile.id}`);
    },
  });

  const submit = (event: FormEvent) => {
    event.preventDefault();
    const payload: ProfilePayload = {
      name: form.name,
      login_identifier: form.login_identifier,
      login_method: form.login_method,
      account_notes: form.account_notes,
      platforms: editing ? [] : form.platforms,
      category_ids: form.category_ids,
      default_upload_interval_unit: form.default_upload_interval_unit,
      default_upload_interval_value:
        form.default_upload_interval_unit === "" ? 0 : form.default_upload_interval_value,
      archived: form.archived,
    };
    if (form.password) payload.password = form.password;
    if (form.credential_notes) payload.credential_notes = form.credential_notes;
    if (avatarChanged) payload.avatar_media_id = avatarMediaID;
    save.mutate(payload);
  };

  const error = save.error instanceof ApiError ? save.error : null;
  const categoryList = (categories.data?.categories ?? []).filter((c) => !c.archived);

  return (
    <div className="hb-page hb-narrow">
      <div className="hb-page__header">
        <h2>
          {intl.formatMessage({
            id: editing ? "accounts.form.editTitle" : "accounts.form.createTitle",
          })}
        </h2>
        <Link
          className="hb-back-link"
          to={editing && profileId ? `/accounts/${profileId}` : "/accounts"}
          aria-label={intl.formatMessage({ id: "common.cancel" })}
          title={intl.formatMessage({ id: "common.cancel" })}
        >
          ←
        </Link>
      </div>
      <Form className="hb-card" onSubmit={submit}>
        {error && <Alert variant="danger">{errorMessage(error.code, error.message)}</Alert>}
        <AvatarInput
          name={form.name}
          valueUrl={avatarURL}
          onChange={(mediaID) => {
            setAvatarMediaID(mediaID);
            setAvatarURL(mediaID ? `/api/v1/media/${mediaID}` : "");
            setAvatarChanged(true);
          }}
        />
        <div className="hb-form-grid">
          <Form.Group controlId="account-name">
            <Form.Label>
              {intl.formatMessage({ id: "accounts.form.name" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              value={form.name}
              onChange={(event) => setForm({ ...form, name: event.target.value })}
              required
            />
          </Form.Group>
          <Form.Group controlId="account-login-identifier">
            <Form.Label>
              {intl.formatMessage({ id: "accounts.form.loginIdentifier" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              value={form.login_identifier}
              onChange={(event) => setForm({ ...form, login_identifier: event.target.value })}
              required
            />
          </Form.Group>
          <Form.Group controlId="account-login-method">
            <Form.Label>
              {intl.formatMessage({ id: "accounts.form.loginMethod" })}
              <RequiredMark />
            </Form.Label>
            <Form.Select
              value={form.login_method}
              onChange={(event) =>
                setForm({
                  ...form,
                  login_method: event.target.value as "password" | "google_sso",
                })
              }
            >
              <option value="password">
                {intl.formatMessage({ id: "accounts.method.password" })}
              </option>
              <option value="google_sso">
                {intl.formatMessage({ id: "accounts.method.googleSso" })}
              </option>
            </Form.Select>
          </Form.Group>
          {form.login_method === "password" && (
            <Form.Group controlId="account-password">
              <Form.Label>
                {intl.formatMessage({ id: "accounts.form.password" })}
                {!editing && <RequiredMark />}
              </Form.Label>
              <Form.Control
                type="password"
                value={form.password}
                onChange={(event) => setForm({ ...form, password: event.target.value })}
                autoComplete="new-password"
                required={!editing}
              />
              {editing && (
                <Form.Text>
                  {intl.formatMessage({ id: "accounts.form.passwordEditHelp" })}
                </Form.Text>
              )}
            </Form.Group>
          )}
          <Form.Group controlId="account-credential-notes">
            <Form.Label>{intl.formatMessage({ id: "accounts.form.credentialNotes" })}</Form.Label>
            <Form.Control
              value={form.credential_notes}
              onChange={(event) => setForm({ ...form, credential_notes: event.target.value })}
            />
            <Form.Text>{intl.formatMessage({ id: "accounts.form.credentialNotesHelp" })}</Form.Text>
          </Form.Group>
          <Form.Group controlId="account-notes">
            <Form.Label>{intl.formatMessage({ id: "accounts.form.accountNotes" })}</Form.Label>
            <Form.Control
              value={form.account_notes}
              onChange={(event) => setForm({ ...form, account_notes: event.target.value })}
            />
          </Form.Group>
        </div>

        {!editing && (
          <>
            <h3 className="hb-subheading">
              {intl.formatMessage({ id: "accounts.form.platforms" })}
              <RequiredMark />
            </h3>
            <div className="hb-checkbox-grid">
              {platforms.data?.platforms.map((platform) => (
                <Form.Check
                  key={platform.id}
                  type="checkbox"
                  id={`account-platform-${platform.id}`}
                  checked={form.platforms.includes(platform.id)}
                  onChange={() => toggle("platforms", platform.id)}
                  label={platform.name}
                />
              ))}
            </div>
          </>
        )}
        {editing && (
          <p className="hb-muted">
            {intl.formatMessage({ id: "accounts.form.platformsEditHelp" })}
          </p>
        )}

        <h3 className="hb-subheading">
          {intl.formatMessage({ id: "accounts.form.defaultInterval" })}
        </h3>
        <div className="hb-form-grid">
          <Form.Group controlId="account-default-interval-unit">
            <Form.Label>{intl.formatMessage({ id: "accounts.detail.interval" })}</Form.Label>
            <Form.Select
              value={form.default_upload_interval_unit}
              onChange={(event) =>
                setForm({
                  ...form,
                  default_upload_interval_unit: event.target.value as "" | "days" | "months",
                })
              }
            >
              <option value="">{intl.formatMessage({ id: "settings.queue.inherit" })}</option>
              <option value="days">{intl.formatMessage({ id: "settings.queue.days" })}</option>
              <option value="months">{intl.formatMessage({ id: "settings.queue.months" })}</option>
            </Form.Select>
          </Form.Group>
          {form.default_upload_interval_unit && (
            <Form.Group controlId="account-default-interval-value">
              <Form.Label>{intl.formatMessage({ id: "settings.queue.value" })}</Form.Label>
              <Form.Control
                type="number"
                min={1}
                max={365}
                value={form.default_upload_interval_value}
                onChange={(event) =>
                  setForm({
                    ...form,
                    default_upload_interval_value: Number(event.target.value),
                  })
                }
              />
            </Form.Group>
          )}
        </div>

        <h3 className="hb-subheading">{intl.formatMessage({ id: "accounts.form.categories" })}</h3>
        <div className="hb-checkbox-grid">
          {categoryList.map((category) => (
            <Form.Check
              key={category.id}
              type="checkbox"
              id={`account-category-${category.id}`}
              checked={form.category_ids.includes(category.id)}
              onChange={() => toggle("category_ids", category.id)}
              label={category.name}
            />
          ))}
        </div>

        {editing && (
          <Form.Check
            className="mt-3"
            type="checkbox"
            id="account-archived"
            checked={form.archived}
            onChange={(event) => setForm({ ...form, archived: event.target.checked })}
            label={intl.formatMessage({ id: "accounts.form.archived" })}
          />
        )}

        <div className="hb-form-actions">
          <Button type="submit" disabled={save.isPending}>
            {intl.formatMessage({
              id: save.isPending ? "accounts.form.saving" : "accounts.form.save",
            })}
          </Button>
        </div>
      </Form>
    </div>
  );
}
