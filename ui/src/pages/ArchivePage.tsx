import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { Alert, Button } from "react-bootstrap";
import { useIntl } from "react-intl";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import type { ArchiveData } from "src/core/archive";
import { type DeleteResult, deletionOutcomeMessage } from "src/core/deletion";
import { useErrorMessage } from "src/core/i18n";
import type { Link } from "src/core/publishing";

type ArchiveKind =
  | "contents"
  | "profiles"
  | "social_accounts"
  | "account_categories"
  | "account_groups"
  | "links"
  | "moderation_categories"
  | "comments";

const deleteEndpoints: Record<ArchiveKind, string> = {
  contents: "/api/v1/contents",
  profiles: "/api/v1/accounts",
  social_accounts: "/api/v1/social-accounts",
  account_categories: "/api/v1/categories",
  account_groups: "/api/v1/groups",
  links: "/api/v1/links",
  moderation_categories: "/api/v1/moderation/categories",
  comments: "/api/v1/comments",
};

export function ArchivePage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const archive = useQuery({
    queryKey: ["archive"],
    queryFn: () => apiFetch<ArchiveData>("/api/v1/archive"),
  });
  const platforms = useQuery({
    queryKey: ["platforms"],
    queryFn: () =>
      apiFetch<{ platforms: Array<{ id: string; name: string; capability: string }> }>(
        "/api/v1/platforms",
      ),
  });

  const handleError = (err: unknown) => {
    setNotice("");
    setError(
      err instanceof ApiError
        ? errorMessage(err.code, err.message)
        : intl.formatMessage({ id: "error.generic" }),
    );
  };
  const onChanged = async () => {
    await queryClient.invalidateQueries();
  };
  const restore = useMutation({
    mutationFn: ({ kind, id }: { kind: ArchiveKind; id: string }) => restoreArchiveItem(kind, id),
    onSuccess: async () => {
      setError("");
      setNotice(intl.formatMessage({ id: "common.restored" }));
      await onChanged();
    },
    onError: handleError,
  });
  const remove = useMutation({
    mutationFn: ({ kind, id }: { kind: ArchiveKind; id: string }) =>
      apiFetch<DeleteResult>(`${deleteEndpoints[kind]}/${id}`, { method: "DELETE" }),
    onSuccess: async (result) => {
      setError("");
      setNotice(deletionOutcomeMessage(intl, result.outcome));
      await onChanged();
    },
    onError: handleError,
  });

  const data = archive.data;
  const platformName = (id: string) =>
    platforms.data?.platforms.find((platform) => platform.id === id)?.name ?? id;
  const hasAny = Boolean(
    data &&
      (data.contents.length > 0 ||
        data.profiles.length > 0 ||
        data.social_accounts.length > 0 ||
        data.account_categories.length > 0 ||
        data.account_groups.length > 0 ||
        data.links.length > 0 ||
        data.moderation_categories.length > 0 ||
        data.comments.length > 0),
  );

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div>
          <p className="hb-muted">{intl.formatMessage({ id: "archive.description" })}</p>
        </div>
      </div>
      {notice && (
        <Alert variant="success" dismissible onClose={() => setNotice("")}>
          {notice}
        </Alert>
      )}
      {error && (
        <Alert variant="danger" dismissible onClose={() => setError("")}>
          {error}
        </Alert>
      )}
      {archive.isError && (
        <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>
      )}
      {!data && !archive.isError && <p>{intl.formatMessage({ id: "common.loading" })}</p>}
      {data && !hasAny && (
        <div className="hb-card hb-empty">
          <p>{intl.formatMessage({ id: "archive.empty" })}</p>
        </div>
      )}
      {data && data.contents.length > 0 && (
        <ArchiveSection title={intl.formatMessage({ id: "archive.section.contents" })}>
          {data.contents.map((content) => (
            <li key={content.id} className="hb-list__row">
              <span>
                {content.title} · <code>{content.public_code}</code>
              </span>
              <ArchiveActions
                restore={() => restore.mutate({ kind: "contents", id: content.id })}
                remove={() => remove.mutate({ kind: "contents", id: content.id })}
                pending={restore.isPending || remove.isPending}
              />
            </li>
          ))}
        </ArchiveSection>
      )}
      {data && data.profiles.length > 0 && (
        <ArchiveSection title={intl.formatMessage({ id: "archive.section.profiles" })}>
          {data.profiles.map((profile) => (
            <li key={profile.id} className="hb-list__row">
              <span>
                {profile.name} · {profile.login_identifier}
              </span>
              <ArchiveActions
                restore={() => restore.mutate({ kind: "profiles", id: profile.id })}
                remove={() => remove.mutate({ kind: "profiles", id: profile.id })}
                pending={restore.isPending || remove.isPending}
              />
            </li>
          ))}
        </ArchiveSection>
      )}
      {data && data.social_accounts.length > 0 && (
        <ArchiveSection title={intl.formatMessage({ id: "archive.section.socialAccounts" })}>
          {data.social_accounts.map((account) => (
            <li key={account.id} className="hb-list__row">
              <span>
                {platformName(account.platform)} ·{" "}
                {account.handle || account.display_name || account.id.slice(0, 8)}
                {account.profile_name ? ` · ${account.profile_name}` : ""}
              </span>
              <ArchiveActions
                restore={() => restore.mutate({ kind: "social_accounts", id: account.id })}
                remove={() => remove.mutate({ kind: "social_accounts", id: account.id })}
                pending={restore.isPending || remove.isPending}
              />
            </li>
          ))}
        </ArchiveSection>
      )}
      {data && data.account_categories.length > 0 && (
        <ArchiveSection title={intl.formatMessage({ id: "archive.section.accountCategories" })}>
          {data.account_categories.map((category) => (
            <li key={category.id} className="hb-list__row">
              <span>{category.name}</span>
              <ArchiveActions
                restore={() => restore.mutate({ kind: "account_categories", id: category.id })}
                remove={() => remove.mutate({ kind: "account_categories", id: category.id })}
                pending={restore.isPending || remove.isPending}
              />
            </li>
          ))}
        </ArchiveSection>
      )}
      {data && data.account_groups.length > 0 && (
        <ArchiveSection title={intl.formatMessage({ id: "archive.section.accountGroups" })}>
          {data.account_groups.map((group) => (
            <li key={group.id} className="hb-list__row">
              <span>
                {group.name} ·{" "}
                {intl.formatMessage(
                  { id: "accounts.groups.memberCount" },
                  { count: group.account_ids.length },
                )}
              </span>
              <ArchiveActions
                restore={() => restore.mutate({ kind: "account_groups", id: group.id })}
                remove={() => remove.mutate({ kind: "account_groups", id: group.id })}
                pending={restore.isPending || remove.isPending}
              />
            </li>
          ))}
        </ArchiveSection>
      )}
      {data && data.links.length > 0 && (
        <ArchiveSection title={intl.formatMessage({ id: "archive.section.links" })}>
          {data.links.map((link) => (
            <li key={link.id} className="hb-list__row">
              <span>
                {link.name} · {link.url}
              </span>
              <ArchiveActions
                restore={() => restore.mutate({ kind: "links", id: link.id })}
                remove={() => remove.mutate({ kind: "links", id: link.id })}
                pending={restore.isPending || remove.isPending}
              />
            </li>
          ))}
        </ArchiveSection>
      )}
      {data && data.moderation_categories.length > 0 && (
        <ArchiveSection title={intl.formatMessage({ id: "archive.section.moderationCategories" })}>
          {data.moderation_categories.map((category) => (
            <li key={category.id} className="hb-list__row">
              <span>{category.name}</span>
              <ArchiveActions
                restore={() => restore.mutate({ kind: "moderation_categories", id: category.id })}
                remove={() => remove.mutate({ kind: "moderation_categories", id: category.id })}
                pending={restore.isPending || remove.isPending}
              />
            </li>
          ))}
        </ArchiveSection>
      )}
      {data && data.comments.length > 0 && (
        <ArchiveSection title={intl.formatMessage({ id: "archive.section.comments" })}>
          {data.comments.map((comment) => (
            <li key={comment.id} className="hb-list__row">
              <span>
                {comment.content_title || comment.distribution_id} · {comment.platform || ""}{" "}
                {comment.body || `#${comment.position}`}
              </span>
              <ArchiveActions
                restore={() => restore.mutate({ kind: "comments", id: comment.id })}
                remove={() => remove.mutate({ kind: "comments", id: comment.id })}
                pending={restore.isPending || remove.isPending}
              />
            </li>
          ))}
        </ArchiveSection>
      )}
    </div>
  );
}

function ArchiveSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="hb-card">
      <h2>{title}</h2>
      <ul className="hb-list">{children}</ul>
    </section>
  );
}

function ArchiveActions({
  restore,
  remove,
  pending,
}: {
  restore: () => void;
  remove: () => void;
  pending: boolean;
}) {
  const intl = useIntl();
  return (
    <div className="hb-actions">
      <Button size="sm" variant="secondary" disabled={pending} onClick={restore}>
        {intl.formatMessage({ id: "common.restore" })}
      </Button>
      <Button size="sm" variant="danger" disabled={pending} onClick={remove}>
        {intl.formatMessage({ id: "common.delete" })}
      </Button>
    </div>
  );
}

async function restoreArchiveItem(kind: ArchiveKind, id: string): Promise<unknown> {
  const archive = await apiFetch<ArchiveData>("/api/v1/archive");
  switch (kind) {
    case "contents": {
      const content = archive.contents.find((item) => item.id === id);
      if (!content) throw new Error("archive item not found");
      return apiJSON(`/api/v1/contents/${id}`, "PATCH", {
        title: content.title,
        archived: false,
      });
    }
    case "profiles": {
      const profile = archive.profiles.find((item) => item.id === id);
      if (!profile) throw new Error("archive item not found");
      return apiJSON(`/api/v1/accounts/${id}`, "PATCH", {
        name: profile.name,
        login_identifier: profile.login_identifier,
        login_method: profile.login_method,
        account_notes: profile.account_notes,
        category_ids: profile.categories.map((category) => category.id),
        default_upload_interval_unit: profile.default_upload_interval_unit,
        default_upload_interval_value: profile.default_upload_interval_value,
        archived: false,
      });
    }
    case "social_accounts":
      return apiJSON(`/api/v1/social-accounts/${id}`, "PATCH", { archived: false });
    case "account_categories": {
      const category = archive.account_categories.find((item) => item.id === id);
      if (!category) throw new Error("archive item not found");
      return apiJSON(`/api/v1/categories/${id}`, "PATCH", {
        name: category.name,
        archived: false,
      });
    }
    case "account_groups": {
      const group = archive.account_groups.find((item) => item.id === id);
      if (!group) throw new Error("archive item not found");
      return apiJSON(`/api/v1/groups/${id}`, "PATCH", {
        name: group.name,
        archived: false,
        account_ids: group.account_ids,
      });
    }
    case "links": {
      const link: Link | undefined = archive.links.find((item) => item.id === id);
      if (!link) throw new Error("archive item not found");
      return apiJSON(`/api/v1/links/${id}`, "PATCH", {
        name: link.name,
        url: link.url,
        notes: link.notes,
        archived: false,
      });
    }
    case "moderation_categories": {
      const category = archive.moderation_categories.find((item) => item.id === id);
      if (!category) throw new Error("archive item not found");
      return apiJSON(`/api/v1/moderation/categories/${id}`, "PATCH", {
        name: category.name,
        archived: false,
      });
    }
    case "comments":
      return apiJSON(`/api/v1/comments/${id}`, "PATCH", { archived: false });
  }
}
