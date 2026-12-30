import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useParams } from "react-router-dom";
import { Avatar } from "src/components/Shared/Avatar/Avatar";
import { AvatarInput } from "src/components/Shared/Avatar/AvatarInput";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import type {
  AccountCategory,
  AccountProfile,
  CredentialStatus,
  OverridePayload,
  Platform,
  RevealResult,
  SocialAccount,
  SocialAccountPayload,
} from "src/core/accounts";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import type { Distribution } from "src/core/content";
import { type DeleteResult, deletionOutcomeMessage } from "src/core/deletion";
import { useErrorMessage } from "src/core/i18n";
import type { ModerationCase, ModerationReasonCategory } from "src/core/moderation";

type RevealedCredential = {
  login_identifier: string;
  password: string;
  credential_notes: string;
};

export function AccountDetailPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const { profileId } = useParams();
  const [revealedProfile, setRevealedProfile] = useState<RevealedCredential | null>(null);
  const [revealedAccounts, setRevealedAccounts] = useState<Record<string, RevealedCredential>>({});
  const [notice, setNotice] = useState("");
  const [pageError, setPageError] = useState("");
  const [unlockState, setUnlockState] = useState<{
    password: string;
    error: string;
  } | null>(null);
  const [pendingUnlock, setPendingUnlock] = useState<{ run: () => void } | null>(null);
  const [editAccount, setEditAccount] = useState<SocialAccount | null>(null);
  const [overrideAccount, setOverrideAccount] = useState<SocialAccount | null>(null);
  const [queueAccount, setQueueAccount] = useState<SocialAccount | null>(null);

  const profile = useQuery({
    queryKey: ["profile", profileId],
    queryFn: () => apiFetch<{ profile: AccountProfile }>(`/api/v1/accounts/${profileId}`),
  });
  const platforms = useQuery({
    queryKey: ["platforms"],
    queryFn: () => apiFetch<{ platforms: Platform[] }>("/api/v1/platforms"),
  });
  const categories = useQuery({
    queryKey: ["categories"],
    queryFn: () => apiFetch<{ categories: AccountCategory[] }>("/api/v1/categories"),
  });
  const moderationCategories = useQuery({
    queryKey: ["moderation-categories"],
    queryFn: () =>
      apiFetch<{ categories: ModerationReasonCategory[] }>("/api/v1/moderation/categories"),
  });
  const moderationCases = useQuery({
    queryKey: ["moderation-cases"],
    queryFn: () => apiFetch<{ cases: ModerationCase[] }>("/api/v1/moderation/cases"),
  });
  const credentialStatus = useQuery({
    queryKey: ["credential-status"],
    queryFn: () => apiFetch<CredentialStatus>("/api/v1/credentials/status"),
  });

  const platformName = (id: string) =>
    platforms.data?.platforms.find((platform) => platform.id === id)?.name ?? id;

  const handleCredentialError = (err: unknown, retry: () => void) => {
    if (err instanceof ApiError && err.code === "credential_locked") {
      setPendingUnlock({ run: retry });
      setUnlockState({ password: "", error: "" });
      return;
    }
    setPageError(
      err instanceof ApiError
        ? errorMessage(err.code, err.message)
        : intl.formatMessage({ id: "error.generic" }),
    );
  };

  const applyReveal = async (
    result: RevealResult,
    action: "view" | "copy",
    show: (value: RevealedCredential) => void,
  ) => {
    if (action === "copy") {
      await navigator.clipboard.writeText(result.password || result.login_identifier);
      setNotice(intl.formatMessage({ id: "common.copied" }));
      return;
    }
    show({
      login_identifier: result.login_identifier,
      password: result.password ?? "",
      credential_notes: result.credential_notes ?? "",
    });
  };

  const revealText = (value: RevealedCredential) => {
    const lines = [
      `${intl.formatMessage({ id: "accounts.form.loginIdentifier" })}: ${value.login_identifier}`,
    ];
    if (value.password) {
      lines.push(`${intl.formatMessage({ id: "accounts.form.password" })}: ${value.password}`);
    }
    if (value.credential_notes) {
      lines.push(
        `${intl.formatMessage({ id: "credentials.overrideNotes" })}: ${value.credential_notes}`,
      );
    }
    return lines.join("\n");
  };

  const revealProfile = async (action: "view" | "copy") => {
    setPageError("");
    try {
      const result = await apiJSON<RevealResult>(
        `/api/v1/accounts/${profileId}/credentials/reveal`,
        "POST",
        { action },
      );
      await queryClient.invalidateQueries({ queryKey: ["credential-status"] });
      await applyReveal(result, action, setRevealedProfile);
    } catch (err) {
      handleCredentialError(err, () => void revealProfile(action));
    }
  };

  const revealSocial = async (accountID: string, action: "view" | "copy") => {
    setPageError("");
    try {
      const result = await apiJSON<RevealResult>(
        `/api/v1/social-accounts/${accountID}/credentials/reveal`,
        "POST",
        { action },
      );
      await queryClient.invalidateQueries({ queryKey: ["credential-status"] });
      await applyReveal(result, action, (value) =>
        setRevealedAccounts((current) => ({ ...current, [accountID]: value })),
      );
    } catch (err) {
      handleCredentialError(err, () => void revealSocial(accountID, action));
    }
  };

  const unlock = useMutation({
    mutationFn: () =>
      apiJSON<{ unlocked: boolean }>("/api/v1/credentials/unlock", "POST", {
        password: unlockState?.password ?? "",
      }),
    onSuccess: async () => {
      setUnlockState(null);
      const pending = pendingUnlock;
      setPendingUnlock(null);
      await queryClient.invalidateQueries({ queryKey: ["credential-status"] });
      pending?.run();
    },
    onError: (err) => {
      setUnlockState((current) => ({
        password: current?.password ?? "",
        error: err instanceof ApiError ? errorMessage(err.code, err.message) : "error",
      }));
    },
  });

  const lock = useMutation({
    mutationFn: () => apiJSON("/api/v1/credentials/lock", "POST", {}),
    onSuccess: async () => {
      setRevealedProfile(null);
      setRevealedAccounts({});
      await queryClient.invalidateQueries({ queryKey: ["credential-status"] });
    },
  });

  const refreshAccounts = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["profile", profileId] }),
      queryClient.invalidateQueries({ queryKey: ["profiles"] }),
      queryClient.invalidateQueries({ queryKey: ["archive"] }),
      queryClient.invalidateQueries({ queryKey: ["moderation-cases"] }),
      queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
    ]);
  };
  const handleActionError = (err: unknown) => {
    setPageError(
      err instanceof ApiError
        ? errorMessage(err.code, err.message)
        : intl.formatMessage({ id: "error.generic" }),
    );
  };
  const archiveAccount = useMutation({
    mutationFn: (accountID: string) =>
      apiJSON(`/api/v1/social-accounts/${accountID}`, "PATCH", { archived: true }),
    onSuccess: async () => {
      setPageError("");
      setNotice(intl.formatMessage({ id: "common.archived" }));
      await refreshAccounts();
    },
    onError: handleActionError,
  });
  const deleteAccount = useMutation({
    mutationFn: (accountID: string) =>
      apiFetch<DeleteResult>(`/api/v1/social-accounts/${accountID}`, { method: "DELETE" }),
    onSuccess: async (result) => {
      setPageError("");
      setNotice(deletionOutcomeMessage(intl, result.outcome));
      await refreshAccounts();
    },
    onError: handleActionError,
  });

  if (profile.isLoading) {
    return <p>{intl.formatMessage({ id: "common.loading" })}</p>;
  }
  if (profile.isError || !profile.data) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const data = profile.data.profile;
  const unlocked = credentialStatus.data?.unlocked ?? false;
  const vaultAvailable = credentialStatus.data?.vault_available ?? true;
  const activeSocialAccounts = data.social_accounts.filter((account) => !account.archived);
  const accountIDs = new Set(data.social_accounts.map((account) => account.id));
  const profileModerationCases = (moderationCases.data?.cases ?? []).filter(
    (item) => item.social_account_id && accountIDs.has(item.social_account_id),
  );
  const formatInterval = (unit: string, value: number) =>
    unit
      ? `${value} ${intl.formatMessage({
          id: unit === "months" ? "accounts.detail.intervalMonths" : "accounts.detail.intervalDays",
        })}`
      : intl.formatMessage({ id: "accounts.detail.intervalInherit" });
  const profileDefaultInterval = formatInterval(
    data.default_upload_interval_unit,
    data.default_upload_interval_value,
  );
  const effectiveAccountInterval = (account: SocialAccount) =>
    formatInterval(
      account.upload_interval_unit || data.default_upload_interval_unit,
      account.upload_interval_unit
        ? account.upload_interval_value
        : data.default_upload_interval_value,
    );

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div className="hb-account-card__identity">
          <Avatar src={data.avatar_url} name={data.name} size={56} />
          <div>
            <h2>{data.name}</h2>
            <p className="hb-muted mb-0">
              {data.login_identifier} ·{" "}
              {intl.formatMessage({
                id:
                  data.login_method === "google_sso"
                    ? "accounts.method.googleSso"
                    : "accounts.method.password",
              })}
            </p>
          </div>
        </div>
        <div className="hb-actions">
          <Link className="btn btn-secondary" to={`/accounts/${data.id}/edit`}>
            {intl.formatMessage({ id: "accounts.detail.editProfile" })}
          </Link>
          <Link to="/accounts">{intl.formatMessage({ id: "common.cancel" })}</Link>
        </div>
      </div>

      {notice && (
        <Alert variant="success" onClose={() => setNotice("")} dismissible>
          {notice}
        </Alert>
      )}
      {pageError && (
        <Alert variant="danger" onClose={() => setPageError("")} dismissible>
          {pageError}
        </Alert>
      )}
      {!vaultAvailable && (
        <Alert variant="warning">{intl.formatMessage({ id: "credentials.unavailable" })}</Alert>
      )}

      <section className="hb-card mb-3">
        <div className="hb-card__title-row">
          <h3>{intl.formatMessage({ id: "accounts.detail.credentials" })}</h3>
          <Button size="sm" variant="secondary" onClick={() => lock.mutate()} disabled={!unlocked}>
            {intl.formatMessage({ id: "accounts.detail.lockNow" })}
          </Button>
        </div>
        <div className="hb-actions">
          <Button
            size="sm"
            variant="secondary"
            disabled={!vaultAvailable}
            onClick={() => void revealProfile("view")}
          >
            {intl.formatMessage({ id: "accounts.detail.view" })}
          </Button>
          <Button
            size="sm"
            variant="secondary"
            disabled={
              !vaultAvailable || (data.login_method === "google_sso" && !data.login_identifier)
            }
            onClick={() => void revealProfile("copy")}
          >
            {intl.formatMessage({ id: "accounts.detail.copy" })}
          </Button>
          {revealedProfile !== null && (
            <Button size="sm" variant="ghost" onClick={() => setRevealedProfile(null)}>
              {intl.formatMessage({ id: "accounts.detail.hide" })}
            </Button>
          )}
        </div>
        {revealedProfile !== null && (
          <pre className="hb-key-box">{revealText(revealedProfile)}</pre>
        )}
      </section>

      <section>
        <div className="hb-section-header">
          <h3>{intl.formatMessage({ id: "accounts.detail.socialAccounts" })}</h3>
        </div>
        <div className="hb-account-grid">
          {activeSocialAccounts.map((account) => (
            <article key={account.id} className="hb-card">
              <div className="hb-account-card__identity">
                <Avatar
                  src={account.avatar_url}
                  name={account.handle || account.display_name || account.platform}
                  size={44}
                />
                <div className="hb-card__title-row flex-grow-1 mb-0">
                  <h4>
                    {platformName(account.platform)} ·{" "}
                    {account.handle || account.display_name || account.id.slice(0, 8)}
                  </h4>
                  <span className={`hb-badge hb-badge--${account.platform_status}`}>
                    {intl.formatMessage({
                      id: `accounts.detail.status.${account.platform_status}`,
                    })}
                  </span>
                </div>
              </div>
              {account.has_override && (
                <span className="hb-badge hb-badge--warning">
                  {intl.formatMessage({ id: "accounts.detail.customCredentials" })}
                </span>
              )}
              <p className="hb-muted">
                {intl.formatMessage({ id: "accounts.detail.interval" })}:{" "}
                {effectiveAccountInterval(account)}
              </p>
              <div className="hb-chip-row">
                {account.categories.map((category) => (
                  <span className="hb-badge hb-badge--muted" key={category.id}>
                    {category.name}
                  </span>
                ))}
              </div>
              <div className="hb-actions hb-actions--wrap">
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={!vaultAvailable}
                  onClick={() => void revealSocial(account.id, "view")}
                >
                  {intl.formatMessage({ id: "accounts.detail.view" })}
                </Button>
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={!vaultAvailable}
                  onClick={() => void revealSocial(account.id, "copy")}
                >
                  {intl.formatMessage({ id: "accounts.detail.copy" })}
                </Button>
                <Button size="sm" variant="secondary" onClick={() => setEditAccount(account)}>
                  {intl.formatMessage({ id: "accounts.detail.editAccount" })}
                </Button>
                <Button size="sm" variant="secondary" onClick={() => setOverrideAccount(account)}>
                  {intl.formatMessage({ id: "accounts.detail.override" })}
                </Button>
                <Button size="sm" variant="secondary" onClick={() => setQueueAccount(account)}>
                  {intl.formatMessage({ id: "accounts.detail.queue" })}
                </Button>
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={archiveAccount.isPending}
                  onClick={() => archiveAccount.mutate(account.id)}
                >
                  {intl.formatMessage({ id: "common.archive" })}
                </Button>
                <Button
                  size="sm"
                  variant="danger"
                  disabled={deleteAccount.isPending}
                  onClick={() => deleteAccount.mutate(account.id)}
                >
                  {intl.formatMessage({ id: "common.delete" })}
                </Button>
              </div>
              {revealedAccounts[account.id] !== undefined && (
                <pre className="hb-key-box">{revealText(revealedAccounts[account.id])}</pre>
              )}
            </article>
          ))}
        </div>
      </section>

      {profileModerationCases.length > 0 && (
        <section className="hb-card">
          <h3>{intl.formatMessage({ id: "nav.moderation" })}</h3>
          <div className="hb-list">
            {profileModerationCases.map((item) => (
              <Link
                key={item.id}
                to={`/moderation/${item.id}`}
                className="hb-list__row hb-list__link"
              >
                <span>
                  {intl.formatMessage({ id: `moderation.caseType.${item.case_type}` })} ·{" "}
                  {item.reason_name}
                </span>
                <span className={`hb-badge hb-badge--moderation-${item.status}`}>
                  {intl.formatMessage({ id: `moderation.status.${item.status}` })}
                </span>
              </Link>
            ))}
          </div>
        </section>
      )}

      {unlockState && (
        <Modal show onHide={() => setUnlockState(null)} centered>
          <Form
            onSubmit={(event) => {
              event.preventDefault();
              unlock.mutate();
            }}
          >
            <Modal.Header closeButton>
              <Modal.Title>{intl.formatMessage({ id: "credentials.unlockTitle" })}</Modal.Title>
            </Modal.Header>
            <Modal.Body>
              <p>{intl.formatMessage({ id: "credentials.unlockHelp" })}</p>
              {unlockState.error && <Alert variant="danger">{unlockState.error}</Alert>}
              <Form.Group controlId="credential-unlock-password">
                <Form.Label>{intl.formatMessage({ id: "credentials.adminPassword" })}</Form.Label>
                <Form.Control
                  type="password"
                  value={unlockState.password}
                  onChange={(event) =>
                    setUnlockState({ ...unlockState, password: event.target.value })
                  }
                  autoFocus
                  required
                />
              </Form.Group>
            </Modal.Body>
            <Modal.Footer>
              <Button variant="secondary" onClick={() => setUnlockState(null)}>
                {intl.formatMessage({ id: "common.cancel" })}
              </Button>
              <Button type="submit" disabled={unlock.isPending}>
                {intl.formatMessage({
                  id: unlock.isPending ? "credentials.unlocking" : "credentials.unlock",
                })}
              </Button>
            </Modal.Footer>
          </Form>
        </Modal>
      )}

      {editAccount && (
        <EditSocialAccountModal
          account={editAccount}
          profileDefaultInterval={profileDefaultInterval}
          categories={(categories.data?.categories ?? []).filter((category) => !category.archived)}
          moderationCategories={(moderationCategories.data?.categories ?? []).filter(
            (category) => !category.archived,
          )}
          onClose={() => setEditAccount(null)}
          onSaved={async () => {
            setEditAccount(null);
            await queryClient.invalidateQueries({ queryKey: ["profile", profileId] });
            await queryClient.invalidateQueries({ queryKey: ["profiles"] });
            await queryClient.invalidateQueries({ queryKey: ["moderation-cases"] });
            await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
            await queryClient.invalidateQueries({ queryKey: ["archive"] });
          }}
        />
      )}

      {overrideAccount && (
        <OverrideCredentialsModal
          account={overrideAccount}
          onClose={() => setOverrideAccount(null)}
          onSaved={async () => {
            setOverrideAccount(null);
            await queryClient.invalidateQueries({ queryKey: ["profile", profileId] });
            await queryClient.invalidateQueries({ queryKey: ["profiles"] });
          }}
        />
      )}

      {queueAccount && <QueueModal account={queueAccount} onClose={() => setQueueAccount(null)} />}
    </div>
  );
}

function QueueModal({ account, onClose }: { account: SocialAccount; onClose: () => void }) {
  const intl = useIntl();
  const queryClient = useQueryClient();
  const [error, setError] = useState("");
  const queue = useQuery({
    queryKey: ["queue", account.id],
    queryFn: () =>
      apiFetch<{ queue: Distribution[] }>(`/api/v1/social-accounts/${account.id}/queue`),
  });
  const reorder = useMutation({
    mutationFn: (ids: string[]) =>
      apiJSON(`/api/v1/social-accounts/${account.id}/queue`, "PUT", {
        distribution_ids: ids,
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["queue", account.id] });
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    },
    onError: (err) => setError(err instanceof ApiError ? err.message : "error"),
  });
  const move = (index: number, direction: -1 | 1) => {
    const items = queue.data?.queue ?? [];
    const target = index + direction;
    if (target < 0 || target >= items.length) return;
    const ids = items.map((item) => item.id);
    [ids[index], ids[target]] = [ids[target], ids[index]];
    reorder.mutate(ids);
  };
  return (
    <Modal show onHide={onClose} centered size="lg">
      <Modal.Header closeButton>
        <Modal.Title>{intl.formatMessage({ id: "queue.title" })}</Modal.Title>
      </Modal.Header>
      <Modal.Body>
        {error && <Alert variant="danger">{error}</Alert>}
        {queue.data?.queue.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "queue.empty" })}</p>
        ) : (
          <div className="hb-list">
            {queue.data?.queue.map((item, index) => (
              <div key={item.id} className="hb-list__row">
                <div>
                  <strong>{item.content_title}</strong>
                  <div className="hb-muted">
                    #{item.queue_position} ·{" "}
                    {item.planned_date || intl.formatMessage({ id: "content.noDate" })}
                  </div>
                </div>
                <div className="hb-actions">
                  <Link
                    className="btn btn-sm btn-secondary"
                    to={`/distributions/${item.id}`}
                    onClick={onClose}
                  >
                    {intl.formatMessage({ id: "queue.open" })}
                  </Link>
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={index === 0 || reorder.isPending}
                    aria-label={intl.formatMessage({ id: "queue.moveUp" })}
                    onClick={() => move(index, -1)}
                  >
                    ↑
                  </Button>
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={index === (queue.data?.queue.length ?? 0) - 1 || reorder.isPending}
                    aria-label={intl.formatMessage({ id: "queue.moveDown" })}
                    onClick={() => move(index, 1)}
                  >
                    ↓
                  </Button>
                </div>
              </div>
            ))}
          </div>
        )}
      </Modal.Body>
    </Modal>
  );
}

function EditSocialAccountModal({
  account,
  profileDefaultInterval,
  categories,
  moderationCategories,
  onClose,
  onSaved,
}: {
  account: SocialAccount;
  profileDefaultInterval: string;
  categories: AccountCategory[];
  moderationCategories: ModerationReasonCategory[];
  onClose: () => void;
  onSaved: () => Promise<void>;
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const [handle, setHandle] = useState(account.handle);
  const [displayName, setDisplayName] = useState(account.display_name);
  const [status, setStatus] = useState(account.platform_status);
  const [archived, setArchived] = useState(account.archived);
  const [unit, setUnit] = useState(account.upload_interval_unit);
  const [value, setValue] = useState(account.upload_interval_value || 1);
  const [categoryIDs, setCategoryIDs] = useState(account.categories.map((c) => c.id));
  const [overrideCategories, setOverrideCategories] = useState(account.categories_overridden);
  const [avatarURL, setAvatarURL] = useState(account.avatar_url ?? "");
  const [avatarMediaID, setAvatarMediaID] = useState("");
  const [avatarChanged, setAvatarChanged] = useState(false);
  const [reasonCategoryID, setReasonCategoryID] = useState("");
  const [moderationNotes, setModerationNotes] = useState("");
  const [error, setError] = useState("");
  const needsModeration =
    status !== account.platform_status && (status === "banned" || status === "restricted");
  const save = useMutation({
    mutationFn: () => {
      const payload: SocialAccountPayload = {
        handle,
        display_name: displayName,
        platform_status: status,
        archived,
        upload_interval_unit: unit,
        upload_interval_value: unit === "" ? 0 : value,
        category_ids: overrideCategories ? categoryIDs : [],
        categories_overridden: overrideCategories,
      };
      if (avatarChanged) payload.avatar_media_id = avatarMediaID;
      if (needsModeration) {
        payload.moderation_reason_category_id = reasonCategoryID;
        payload.moderation_notes = moderationNotes;
      }
      return apiJSON(`/api/v1/social-accounts/${account.id}`, "PATCH", payload);
    },
    onSuccess: onSaved,
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  return (
    <Modal show onHide={onClose} centered>
      <Modal.Header closeButton>
        <Modal.Title>{intl.formatMessage({ id: "accounts.detail.editAccount" })}</Modal.Title>
      </Modal.Header>
      <Modal.Body>
        {error && <Alert variant="danger">{error}</Alert>}
        <AvatarInput
          name={handle || displayName || account.platform}
          valueUrl={avatarURL}
          onChange={(mediaID) => {
            setAvatarMediaID(mediaID);
            setAvatarURL(mediaID ? `/api/v1/media/${mediaID}` : "");
            setAvatarChanged(true);
          }}
        />
        <Form.Group className="mb-3" controlId="social-handle">
          <Form.Label>{intl.formatMessage({ id: "accounts.detail.handle" })}</Form.Label>
          <Form.Control value={handle} onChange={(event) => setHandle(event.target.value)} />
        </Form.Group>
        <Form.Group className="mb-3" controlId="social-display-name">
          <Form.Label>{intl.formatMessage({ id: "accounts.detail.displayName" })}</Form.Label>
          <Form.Control
            value={displayName}
            onChange={(event) => setDisplayName(event.target.value)}
          />
        </Form.Group>
        <Form.Group className="mb-3" controlId="social-status">
          <Form.Label>{intl.formatMessage({ id: "accounts.detail.status" })}</Form.Label>
          <Form.Select value={status} onChange={(event) => setStatus(event.target.value as never)}>
            <option value="active">
              {intl.formatMessage({ id: "accounts.detail.status.active" })}
            </option>
            <option value="restricted">
              {intl.formatMessage({ id: "accounts.detail.status.restricted" })}
            </option>
            <option value="banned">
              {intl.formatMessage({ id: "accounts.detail.status.banned" })}
            </option>
          </Form.Select>
        </Form.Group>
        {needsModeration && (
          <>
            <Form.Group className="mb-3" controlId="social-moderation-reason">
              <Form.Label>
                {intl.formatMessage({ id: "moderation.form.reason" })}
                <RequiredMark />
              </Form.Label>
              <Form.Select
                value={reasonCategoryID}
                onChange={(event) => setReasonCategoryID(event.target.value)}
                required
              >
                <option value="">—</option>
                {moderationCategories.map((category) => (
                  <option key={category.id} value={category.id}>
                    {category.name}
                  </option>
                ))}
              </Form.Select>
            </Form.Group>
            <Form.Group className="mb-3" controlId="social-moderation-notes">
              <Form.Label>
                {intl.formatMessage({ id: "moderation.form.notes" })}
                <RequiredMark />
              </Form.Label>
              <Form.Control
                as="textarea"
                rows={3}
                value={moderationNotes}
                onChange={(event) => setModerationNotes(event.target.value)}
                required
              />
            </Form.Group>
          </>
        )}
        <Form.Group className="mb-3" controlId="social-interval-unit">
          <Form.Label>{intl.formatMessage({ id: "accounts.detail.interval" })}</Form.Label>
          <Form.Select
            value={unit}
            onChange={(event) => setUnit(event.target.value as "" | "days" | "months")}
          >
            <option value="">
              {intl.formatMessage(
                { id: "accounts.detail.intervalProfileDefault" },
                {
                  value: profileDefaultInterval,
                },
              )}
            </option>
            <option value="days">
              {intl.formatMessage({ id: "accounts.detail.intervalDays" })}
            </option>
            <option value="months">
              {intl.formatMessage({ id: "accounts.detail.intervalMonths" })}
            </option>
          </Form.Select>
        </Form.Group>
        {unit && (
          <Form.Group className="mb-3" controlId="social-interval-value">
            <Form.Label>{intl.formatMessage({ id: "accounts.detail.intervalValue" })}</Form.Label>
            <Form.Control
              type="number"
              min={1}
              max={365}
              value={value}
              onChange={(event) => setValue(Number(event.target.value))}
            />
          </Form.Group>
        )}
        <Form.Group className="mb-3">
          <Form.Label>{intl.formatMessage({ id: "accounts.detail.categories" })}</Form.Label>
          <Form.Check
            className="mb-2"
            type="checkbox"
            id="social-categories-override"
            checked={overrideCategories}
            onChange={(event) => setOverrideCategories(event.target.checked)}
            label={intl.formatMessage({ id: "accounts.detail.overrideCategories" })}
          />
          <div className="hb-checkbox-list">
            {categories.map((category) => (
              <Form.Check
                key={category.id}
                type="checkbox"
                id={`social-category-${category.id}`}
                checked={categoryIDs.includes(category.id)}
                disabled={!overrideCategories}
                onChange={() =>
                  setCategoryIDs((current) =>
                    current.includes(category.id)
                      ? current.filter((id) => id !== category.id)
                      : [...current, category.id],
                  )
                }
                label={category.name}
              />
            ))}
          </div>
        </Form.Group>
        <Form.Check
          type="checkbox"
          id="social-archived"
          checked={archived}
          onChange={(event) => setArchived(event.target.checked)}
          label={intl.formatMessage({ id: "accounts.detail.archived" })}
        />
      </Modal.Body>
      <Modal.Footer>
        <Button variant="secondary" onClick={onClose}>
          {intl.formatMessage({ id: "common.cancel" })}
        </Button>
        <Button
          onClick={() => save.mutate()}
          disabled={
            save.isPending ||
            (needsModeration && (!reasonCategoryID.trim() || !moderationNotes.trim()))
          }
        >
          {intl.formatMessage({ id: "common.save" })}
        </Button>
      </Modal.Footer>
    </Modal>
  );
}

function OverrideCredentialsModal({
  account,
  onClose,
  onSaved,
}: {
  account: SocialAccount;
  onClose: () => void;
  onSaved: () => Promise<void>;
}) {
  const intl = useIntl();
  const [method, setMethod] = useState<"" | "password" | "google_sso">(
    account.override_login_method === "google_sso"
      ? "google_sso"
      : account.override_login_method === "password"
        ? "password"
        : "",
  );
  const [loginIdentifier, setLoginIdentifier] = useState(account.override_login_identifier ?? "");
  const [password, setPassword] = useState("");
  const [notes, setNotes] = useState("");
  const [error, setError] = useState("");
  const save = useMutation({
    mutationFn: () => {
      const payload: OverridePayload = {
        login_method: method,
        login_identifier: loginIdentifier,
      };
      if (password) payload.password = password;
      payload.credential_notes = notes;
      return apiJSON(`/api/v1/social-accounts/${account.id}/credentials`, "PUT", payload);
    },
    onSuccess: onSaved,
    onError: (err) => setError(err instanceof ApiError ? err.message : "error"),
  });
  const remove = useMutation({
    mutationFn: () =>
      apiJSON(`/api/v1/social-accounts/${account.id}/credentials`, "DELETE", undefined),
    onSuccess: onSaved,
    onError: (err) => setError(err instanceof ApiError ? err.message : "error"),
  });
  const submit = (event: FormEvent) => {
    event.preventDefault();
    setError("");
    save.mutate();
  };
  return (
    <Modal show onHide={onClose} centered>
      <Form onSubmit={submit}>
        <Modal.Header closeButton>
          <Modal.Title>{intl.formatMessage({ id: "credentials.overrideTitle" })}</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          <p className="hb-muted">{intl.formatMessage({ id: "credentials.overrideHelp" })}</p>
          <p className="hb-muted">
            {intl.formatMessage({ id: "credentials.overrideInheritHelp" })}
          </p>
          {account.has_override && (
            <Alert variant="info">{intl.formatMessage({ id: "credentials.overrideActive" })}</Alert>
          )}
          {error && <Alert variant="danger">{error}</Alert>}
          <Form.Group className="mb-3" controlId="override-method">
            <Form.Label>{intl.formatMessage({ id: "credentials.overrideMethod" })}</Form.Label>
            <Form.Select
              value={method}
              onChange={(event) => setMethod(event.target.value as "" | "password" | "google_sso")}
            >
              <option value="">
                {intl.formatMessage({ id: "credentials.inheritProfileDefault" })}
              </option>
              <option value="password">
                {intl.formatMessage({ id: "accounts.method.password" })}
              </option>
              <option value="google_sso">
                {intl.formatMessage({ id: "accounts.method.googleSso" })}
              </option>
            </Form.Select>
          </Form.Group>
          <Form.Group className="mb-3" controlId="override-identifier">
            <Form.Label>
              {intl.formatMessage({ id: "credentials.overrideLoginIdentifier" })}
            </Form.Label>
            <Form.Control
              value={loginIdentifier}
              placeholder={intl.formatMessage({ id: "credentials.inheritProfileDefault" })}
              onChange={(event) => setLoginIdentifier(event.target.value)}
            />
          </Form.Group>
          {method !== "google_sso" && (
            <Form.Group className="mb-3" controlId="override-password">
              <Form.Label>{intl.formatMessage({ id: "credentials.overridePassword" })}</Form.Label>
              <Form.Control
                type="password"
                value={password}
                placeholder={intl.formatMessage({ id: "credentials.inheritProfileDefault" })}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="new-password"
              />
            </Form.Group>
          )}
          <Form.Group className="mb-3" controlId="override-notes">
            <Form.Label>{intl.formatMessage({ id: "credentials.overrideNotes" })}</Form.Label>
            <Form.Control
              value={notes}
              placeholder={intl.formatMessage({ id: "credentials.inheritProfileDefault" })}
              onChange={(event) => setNotes(event.target.value)}
            />
          </Form.Group>
        </Modal.Body>
        <Modal.Footer>
          {account.has_override && (
            <Button variant="danger" onClick={() => remove.mutate()} disabled={remove.isPending}>
              {intl.formatMessage({ id: "credentials.removeOverride" })}
            </Button>
          )}
          <Button variant="secondary" onClick={onClose}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
          <Button type="submit" disabled={save.isPending}>
            {intl.formatMessage({ id: "credentials.saveOverride" })}
          </Button>
        </Modal.Footer>
      </Form>
    </Modal>
  );
}
