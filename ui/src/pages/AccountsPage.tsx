import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link } from "react-router-dom";
import { Avatar } from "src/components/Shared/Avatar/Avatar";
import { Pagination } from "src/components/Shared/Pagination/Pagination";
import type { AccountCategory, AccountGroup, AccountProfile, Platform } from "src/core/accounts";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import { type DeleteResult, deletionOutcomeMessage } from "src/core/deletion";
import { useErrorMessage } from "src/core/i18n";
import type { PaginationInfo } from "src/core/pagination";

type Tab = "accounts" | "groups";

export function AccountsPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const [tab, setTab] = useState<Tab>("accounts");
  const [showCategories, setShowCategories] = useState(false);
  const [groupModal, setGroupModal] = useState<{ group: AccountGroup | null } | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<AccountGroup | null>(null);
  const [notice, setNotice] = useState("");
  const [actionError, setActionError] = useState("");
  const [profilePage, setProfilePage] = useState(1);
  const [groupPage, setGroupPage] = useState(1);

  const profiles = useQuery({
    queryKey: ["profiles", profilePage],
    queryFn: () =>
      apiFetch<{ profiles: AccountProfile[]; pagination: PaginationInfo }>(
        `/api/v1/accounts?page=${profilePage}&page_size=20`,
      ),
  });
  const groups = useQuery({
    queryKey: ["groups", groupPage],
    queryFn: () =>
      apiFetch<{ groups: AccountGroup[]; pagination: PaginationInfo }>(
        `/api/v1/groups?page=${groupPage}&page_size=12`,
      ),
  });
  const allProfiles = useQuery({
    queryKey: ["profiles", "all"],
    queryFn: () => apiFetch<{ profiles: AccountProfile[] }>("/api/v1/accounts"),
    enabled: Boolean(groupModal),
  });
  const categories = useQuery({
    queryKey: ["categories"],
    queryFn: () => apiFetch<{ categories: AccountCategory[] }>("/api/v1/categories"),
  });
  const platforms = useQuery({
    queryKey: ["platforms"],
    queryFn: () => apiFetch<{ platforms: Platform[] }>("/api/v1/platforms"),
  });

  const handleActionError = (err: unknown) => {
    setNotice("");
    setActionError(
      err instanceof ApiError
        ? errorMessage(err.code, err.message)
        : intl.formatMessage({ id: "error.generic" }),
    );
  };
  const refreshAccounts = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["profiles"] }),
      queryClient.invalidateQueries({ queryKey: ["groups"] }),
      queryClient.invalidateQueries({ queryKey: ["categories"] }),
      queryClient.invalidateQueries({ queryKey: ["archive"] }),
    ]);
  };
  const deleteGroup = useMutation({
    mutationFn: (id: string) =>
      apiFetch<DeleteResult>(`/api/v1/groups/${id}`, { method: "DELETE" }),
    onSuccess: async (result) => {
      setDeleteTarget(null);
      setActionError("");
      setNotice(deletionOutcomeMessage(intl, result.outcome));
      await refreshAccounts();
    },
    onError: (err) => {
      setDeleteTarget(null);
      handleActionError(err);
    },
  });
  const archiveGroup = useMutation({
    mutationFn: (group: AccountGroup) =>
      apiJSON(`/api/v1/groups/${group.id}`, "PATCH", {
        name: group.name,
        archived: true,
        account_ids: group.account_ids,
      }),
    onSuccess: async () => {
      setActionError("");
      setNotice(intl.formatMessage({ id: "common.archived" }));
      await refreshAccounts();
    },
    onError: handleActionError,
  });
  const archiveProfile = useMutation({
    mutationFn: (profile: AccountProfile) =>
      apiJSON(`/api/v1/accounts/${profile.id}`, "PATCH", {
        name: profile.name,
        login_identifier: profile.login_identifier,
        login_method: profile.login_method,
        account_notes: profile.account_notes,
        category_ids: profile.categories.map((category) => category.id),
        default_upload_interval_unit: profile.default_upload_interval_unit,
        default_upload_interval_value: profile.default_upload_interval_value,
        archived: true,
      }),
    onSuccess: async () => {
      setActionError("");
      setNotice(intl.formatMessage({ id: "common.archived" }));
      await refreshAccounts();
    },
    onError: handleActionError,
  });
  const deleteProfile = useMutation({
    mutationFn: (id: string) =>
      apiFetch<DeleteResult>(`/api/v1/accounts/${id}`, { method: "DELETE" }),
    onSuccess: async (result) => {
      setActionError("");
      setNotice(deletionOutcomeMessage(intl, result.outcome));
      await refreshAccounts();
    },
    onError: handleActionError,
  });

  const platformName = (id: string) =>
    platforms.data?.platforms.find((platform) => platform.id === id)?.name ?? id;
  const profilesList = (profiles.data?.profiles ?? []).filter((profile) => !profile.archived);
  const groupsList = (groups.data?.groups ?? []).filter((group) => !group.archived);
  const categoryList = (categories.data?.categories ?? []).filter((category) => !category.archived);
  const allSocialAccounts = (allProfiles.data?.profiles ?? [])
    .filter((profile) => !profile.archived)
    .flatMap((profile) =>
      profile.social_accounts
        .filter((account) => !account.archived)
        .map((account) => ({ ...account, profileName: profile.name })),
    );

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <p className="hb-muted">{intl.formatMessage({ id: "accounts.description" })}</p>
        </div>
        <div className="hb-actions">
          <Button variant="secondary" onClick={() => setShowCategories(true)}>
            {intl.formatMessage({ id: "accounts.categories.manage" })}
          </Button>
          <Link className="btn btn-primary" to="/accounts/new">
            {intl.formatMessage({ id: "accounts.create" })}
          </Link>
        </div>
      </div>

      {notice && (
        <Alert variant="success" dismissible onClose={() => setNotice("")}>
          {notice}
        </Alert>
      )}
      {actionError && (
        <Alert variant="danger" dismissible onClose={() => setActionError("")}>
          {actionError}
        </Alert>
      )}

      <div className="hb-tabs" role="tablist">
        <button
          type="button"
          role="tab"
          aria-selected={tab === "accounts"}
          className={tab === "accounts" ? "is-active" : ""}
          onClick={() => setTab("accounts")}
        >
          {intl.formatMessage({ id: "accounts.tabs.accounts" })}
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "groups"}
          className={tab === "groups" ? "is-active" : ""}
          onClick={() => setTab("groups")}
        >
          {intl.formatMessage({ id: "accounts.tabs.groups" })}
        </button>
      </div>

      {tab === "accounts" && (
        <section>
          {profilesList.length === 0 ? (
            <div className="hb-card hb-empty">
              <p>{intl.formatMessage({ id: "accounts.empty" })}</p>
              <Link className="btn btn-primary" to="/accounts/new">
                {intl.formatMessage({ id: "accounts.create" })}
              </Link>
            </div>
          ) : (
            <div className="hb-account-grid">
              {profilesList.map((profile) => (
                <article key={profile.id} className="hb-card">
                  <div className="hb-account-card__identity">
                    <Avatar src={profile.avatar_url} name={profile.name} size={48} />
                    <div>
                      <h3>
                        <Link to={`/accounts/${profile.id}`}>{profile.name}</Link>
                      </h3>
                      <p className="hb-muted mb-0">
                        {profile.login_identifier} ·{" "}
                        {intl.formatMessage({
                          id:
                            profile.login_method === "google_sso"
                              ? "accounts.method.googleSso"
                              : "accounts.method.password",
                        })}
                      </p>
                    </div>
                  </div>
                  <div className="hb-chip-row">
                    {profile.social_accounts
                      .filter((account) => !account.archived)
                      .map((account) => (
                        <span className="hb-badge hb-badge--muted" key={account.id}>
                          {platformName(account.platform)}
                          {account.handle ? ` · ${account.handle}` : ""}
                        </span>
                      ))}
                  </div>
                  <div className="hb-actions hb-actions--wrap">
                    <Link className="btn btn-secondary btn-sm" to={`/accounts/${profile.id}`}>
                      {intl.formatMessage({ id: "accounts.detail.view" })}
                    </Link>
                    <Button
                      size="sm"
                      variant="secondary"
                      disabled={archiveProfile.isPending}
                      onClick={() => archiveProfile.mutate(profile)}
                    >
                      {intl.formatMessage({ id: "common.archive" })}
                    </Button>
                    <Button
                      size="sm"
                      variant="danger"
                      disabled={deleteProfile.isPending}
                      onClick={() => deleteProfile.mutate(profile.id)}
                    >
                      {intl.formatMessage({ id: "common.delete" })}
                    </Button>
                  </div>
                </article>
              ))}
            </div>
          )}
          {profiles.data?.pagination && (
            <Pagination
              page={profiles.data.pagination.page}
              totalPages={profiles.data.pagination.total_pages}
              onChange={setProfilePage}
            />
          )}
        </section>
      )}

      {tab === "groups" && (
        <section>
          <div className="hb-toolbar">
            <Button onClick={() => setGroupModal({ group: null })}>
              {intl.formatMessage({ id: "accounts.groups.createTitle" })}
            </Button>
          </div>
          {groupsList.length === 0 ? (
            <div className="hb-card hb-empty">
              <p>{intl.formatMessage({ id: "accounts.groups.empty" })}</p>
            </div>
          ) : (
            <div className="hb-account-grid">
              {groupsList.map((group) => (
                <article key={group.id} className="hb-card">
                  <div className="hb-card__title-row">
                    <h3>{group.name}</h3>
                  </div>
                  <p className="hb-muted">
                    {intl.formatMessage(
                      { id: "accounts.groups.memberCount" },
                      { count: group.account_ids.length },
                    )}
                  </p>
                  <div className="hb-actions">
                    <Button variant="secondary" size="sm" onClick={() => setGroupModal({ group })}>
                      {intl.formatMessage({ id: "accounts.groups.editTitle" })}
                    </Button>
                    <Button
                      variant="secondary"
                      size="sm"
                      disabled={archiveGroup.isPending}
                      onClick={() => archiveGroup.mutate(group)}
                    >
                      {intl.formatMessage({ id: "common.archive" })}
                    </Button>
                    <Button variant="danger" size="sm" onClick={() => setDeleteTarget(group)}>
                      {intl.formatMessage({ id: "accounts.groups.delete" })}
                    </Button>
                  </div>
                </article>
              ))}
            </div>
          )}
          {groups.data?.pagination && (
            <Pagination
              page={groups.data.pagination.page}
              totalPages={groups.data.pagination.total_pages}
              onChange={setGroupPage}
            />
          )}
        </section>
      )}

      {showCategories && (
        <CategoriesModal
          categories={categoryList}
          onClose={() => setShowCategories(false)}
          onChanged={refreshAccounts}
        />
      )}

      {groupModal && (
        <GroupModal
          group={groupModal.group}
          accounts={allSocialAccounts}
          platformName={platformName}
          onClose={() => setGroupModal(null)}
          onSaved={async () => {
            setGroupModal(null);
            await queryClient.invalidateQueries({ queryKey: ["groups"] });
          }}
        />
      )}

      <Modal show={Boolean(deleteTarget)} onHide={() => setDeleteTarget(null)} centered>
        <Modal.Header closeButton>
          <Modal.Title>{intl.formatMessage({ id: "accounts.groups.delete" })}</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          <p>{deleteTarget?.name}</p>
          <p className="hb-muted">{intl.formatMessage({ id: "common.deleteHint" })}</p>
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" onClick={() => setDeleteTarget(null)}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
          <Button
            variant="danger"
            disabled={deleteGroup.isPending}
            onClick={() => deleteTarget && deleteGroup.mutate(deleteTarget.id)}
          >
            {intl.formatMessage({ id: "accounts.groups.delete" })}
          </Button>
        </Modal.Footer>
      </Modal>

      {profiles.isError && (
        <Alert variant="danger">
          {profiles.error instanceof ApiError
            ? errorMessage(profiles.error.code, profiles.error.message)
            : intl.formatMessage({ id: "error.generic" })}
        </Alert>
      )}
    </div>
  );
}

function CategoriesModal({
  categories,
  onClose,
  onChanged,
}: {
  categories: AccountCategory[];
  onClose: () => void;
  onChanged: () => Promise<unknown>;
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const create = useMutation({
    mutationFn: () => apiJSON("/api/v1/categories", "POST", { name }),
    onSuccess: async () => {
      setName("");
      setError("");
      await onChanged();
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const update = useMutation({
    mutationFn: ({ id, nextName, archived }: { id: string; nextName: string; archived: boolean }) =>
      apiJSON(`/api/v1/categories/${id}`, "PATCH", { name: nextName, archived }),
    onSuccess: async () => {
      setError("");
      setNotice(intl.formatMessage({ id: "common.archived" }));
      await onChanged();
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const remove = useMutation({
    mutationFn: (id: string) =>
      apiFetch<DeleteResult>(`/api/v1/categories/${id}`, { method: "DELETE" }),
    onSuccess: async (result) => {
      setError("");
      setNotice(deletionOutcomeMessage(intl, result.outcome));
      await onChanged();
    },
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
        <Modal.Title>{intl.formatMessage({ id: "accounts.categories.title" })}</Modal.Title>
      </Modal.Header>
      <Modal.Body>
        {notice && <Alert variant="success">{notice}</Alert>}
        {error && <Alert variant="danger">{error}</Alert>}
        <ul className="hb-list">
          {categories.map((category) => (
            <li key={category.id} className="hb-list__row">
              <span>{category.name}</span>
              <div className="hb-actions">
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={update.isPending}
                  onClick={() =>
                    update.mutate({
                      id: category.id,
                      nextName: category.name,
                      archived: true,
                    })
                  }
                >
                  {intl.formatMessage({ id: "accounts.categories.archive" })}
                </Button>
                <Button
                  size="sm"
                  variant="danger"
                  disabled={remove.isPending}
                  onClick={() => remove.mutate(category.id)}
                >
                  {intl.formatMessage({ id: "common.delete" })}
                </Button>
              </div>
            </li>
          ))}
        </ul>
      </Modal.Body>
      <Modal.Footer>
        <Form.Control
          value={name}
          placeholder={intl.formatMessage({ id: "accounts.categories.name" })}
          aria-label={intl.formatMessage({ id: "accounts.categories.name" })}
          onChange={(event) => setName(event.target.value)}
        />
        <Button
          disabled={!name.trim() || create.isPending}
          onClick={() => {
            setError("");
            create.mutate();
          }}
        >
          {intl.formatMessage({ id: "accounts.categories.add" })}
        </Button>
      </Modal.Footer>
    </Modal>
  );
}

function GroupModal({
  group,
  accounts,
  platformName,
  onClose,
  onSaved,
}: {
  group: AccountGroup | null;
  accounts: Array<{
    id: string;
    platform: string;
    handle: string;
    display_name: string;
    profileName: string;
    archived: boolean;
  }>;
  platformName: (id: string) => string;
  onClose: () => void;
  onSaved: () => Promise<void>;
}) {
  const intl = useIntl();
  const [name, setName] = useState(group?.name ?? "");
  const [archived, setArchived] = useState(group?.archived ?? false);
  const [selected, setSelected] = useState<string[]>(group?.account_ids ?? []);
  const [error, setError] = useState("");
  const save = useMutation({
    mutationFn: () =>
      group
        ? apiJSON(`/api/v1/groups/${group.id}`, "PATCH", {
            name,
            archived,
            account_ids: selected,
          })
        : apiJSON("/api/v1/groups", "POST", { name, account_ids: selected }),
    onSuccess: onSaved,
    onError: (err) => setError(err instanceof ApiError ? err.message : "error"),
  });
  const toggle = (id: string) =>
    setSelected((current) =>
      current.includes(id) ? current.filter((item) => item !== id) : [...current, id],
    );

  return (
    <Modal show onHide={onClose} centered size="lg">
      <Modal.Header closeButton>
        <Modal.Title>
          {intl.formatMessage({
            id: group ? "accounts.groups.editTitle" : "accounts.groups.createTitle",
          })}
        </Modal.Title>
      </Modal.Header>
      <Modal.Body>
        {error && <Alert variant="danger">{error}</Alert>}
        <Form.Group className="mb-3" controlId="group-name">
          <Form.Label>{intl.formatMessage({ id: "accounts.groups.name" })}</Form.Label>
          <Form.Control value={name} onChange={(event) => setName(event.target.value)} />
        </Form.Group>
        {group && (
          <Form.Check
            className="mb-3"
            type="checkbox"
            id="group-archived"
            checked={archived}
            onChange={(event) => setArchived(event.target.checked)}
            label={intl.formatMessage({ id: "accounts.groups.archived" })}
          />
        )}
        <h3 className="hb-subheading">{intl.formatMessage({ id: "accounts.groups.members" })}</h3>
        {accounts.length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "accounts.groups.noAccounts" })}</p>
        ) : (
          <div className="hb-checkbox-list">
            {accounts.map((account) => (
              <Form.Check
                key={account.id}
                type="checkbox"
                id={`group-member-${account.id}`}
                checked={selected.includes(account.id)}
                onChange={() => toggle(account.id)}
                label={`${platformName(account.platform)} · ${account.profileName} · ${account.handle || account.display_name || account.id}`}
              />
            ))}
          </div>
        )}
      </Modal.Body>
      <Modal.Footer>
        <Button variant="secondary" onClick={onClose}>
          {intl.formatMessage({ id: "common.cancel" })}
        </Button>
        <Button disabled={!name.trim() || save.isPending} onClick={() => save.mutate()}>
          {intl.formatMessage({ id: "accounts.groups.save" })}
        </Button>
      </Modal.Footer>
    </Modal>
  );
}
