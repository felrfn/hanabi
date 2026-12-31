import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ContentCommentsSection } from "src/components/Content/ContentCommentsSection";
import { MediaUploader } from "src/components/MediaUploader/MediaUploader";
import { Avatar } from "src/components/Shared/Avatar/Avatar";
import { ClickableCode } from "src/components/Shared/ClickableCode";
import { MediaPreview } from "src/components/Shared/MediaPreview";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import type { AccountGroup, AccountProfile, Platform, SocialAccount } from "src/core/accounts";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import {
  type ContentItem,
  type ContentVariant,
  type Distribution,
  type MediaAsset,
  mediaAssets,
} from "src/core/content";
import type { DeleteResult } from "src/core/deletion";
import { deletionOutcomeMessage } from "src/core/deletion";
import { useErrorMessage } from "src/core/i18n";
import { useTimeZone } from "src/core/timezone";

type Tab = "source" | "variants" | "targets";

export function ContentDetailPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const { contentId } = useParams();
  const [tab, setTab] = useState<Tab>("source");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const [variantModal, setVariantModal] = useState<{ variant: ContentVariant | null } | null>(null);
  const [targetModal, setTargetModal] = useState(false);
  const [selectedTargets, setSelectedTargets] = useState<string[]>([]);

  const content = useQuery({
    queryKey: ["content", contentId],
    queryFn: () => apiFetch<{ content: ContentItem }>(`/api/v1/contents/${contentId}`),
  });
  const platforms = useQuery({
    queryKey: ["platforms"],
    queryFn: () => apiFetch<{ platforms: Platform[] }>("/api/v1/platforms"),
  });
  const groups = useQuery({
    queryKey: ["groups"],
    queryFn: () => apiFetch<{ groups: AccountGroup[] }>("/api/v1/groups"),
  });
  const profiles = useQuery({
    queryKey: ["profiles"],
    queryFn: () => apiFetch<{ profiles: AccountProfile[] }>("/api/v1/accounts"),
  });

  const platformName = (id: string) =>
    platforms.data?.platforms.find((platform) => platform.id === id)?.name ?? id;
  const refresh = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["content", contentId] }),
      queryClient.invalidateQueries({ queryKey: ["contents"] }),
      queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
    ]);
  };
  const archiveContent = useMutation({
    mutationFn: () =>
      apiJSON(`/api/v1/contents/${contentId}`, "PATCH", {
        title: content.data?.content.title ?? "",
        archived: true,
      }),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["contents"] }),
        queryClient.invalidateQueries({ queryKey: ["archive"] }),
      ]);
      navigate("/content");
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const deleteContent = useMutation({
    mutationFn: () => apiFetch<DeleteResult>(`/api/v1/contents/${contentId}`, { method: "DELETE" }),
    onSuccess: async (result) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["contents"] }),
        queryClient.invalidateQueries({ queryKey: ["archive"] }),
      ]);
      setNotice(deletionOutcomeMessage(intl, result.outcome));
      navigate("/content");
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });

  if (content.isLoading) {
    return <p>{intl.formatMessage({ id: "common.loading" })}</p>;
  }
  if (content.isError || !content.data) {
    return <Alert variant="danger">{intl.formatMessage({ id: "error.generic" })}</Alert>;
  }
  const item = content.data.content;

  return (
    <div className="hb-page">
      <div className="hb-page__header">
        <div className="hb-content-title-block">
          <ContentTitleEditor
            item={item}
            onSaved={refresh}
            onError={setError}
            errorMessage={errorMessage}
          />
          <p className="hb-muted mb-0">
            {intl.formatMessage({ id: "content.publicCode" })}:{" "}
            <ClickableCode value={item.public_code} />
          </p>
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

      <div className="hb-tabs" role="tablist">
        {(
          [
            ["source", "content.tabs.source"],
            ["variants", "content.tabs.variants"],
            ["targets", "content.tabs.targets"],
          ] as [Tab, string][]
        ).map(([key, label]) => (
          <button
            key={key}
            type="button"
            role="tab"
            aria-selected={tab === key}
            className={tab === key ? "is-active" : ""}
            onClick={() => setTab(key)}
          >
            {intl.formatMessage({ id: label })}
          </button>
        ))}
      </div>

      {tab === "source" && (
        <>
          <SourceEditor
            key={item.id}
            item={item}
            onSaved={refresh}
            onNotice={setNotice}
            onError={setError}
            errorMessage={errorMessage}
          />
          <ContentCommentsSection content={item} onChanged={refresh} />
        </>
      )}

      {tab === "variants" && (
        <section className="hb-page">
          <div className="hb-toolbar">
            <Button onClick={() => setVariantModal({ variant: null })}>
              {intl.formatMessage({ id: "content.addVariant" })}
            </Button>
          </div>
          {item.variants.length === 0 ? (
            <div className="hb-card hb-empty">
              <p>{intl.formatMessage({ id: "content.noVariants" })}</p>
            </div>
          ) : (
            <div className="hb-account-grid">
              {item.variants.map((variant) => (
                <button
                  type="button"
                  key={variant.id}
                  className="hb-card hb-clickable-card"
                  onClick={() => setVariantModal({ variant })}
                >
                  <div className="hb-card__title-row">
                    <h3>{platformName(variant.platform)}</h3>
                  </div>
                  <p className="hb-pre-line">{variant.caption || "—"}</p>
                  <MediaGallery items={variant.media} />
                </button>
              ))}
            </div>
          )}
        </section>
      )}

      {tab === "targets" && (
        <section className="hb-page">
          <div className="hb-toolbar hb-actions--wrap">
            <Button onClick={() => setTargetModal(true)}>
              {intl.formatMessage({ id: "content.addTargets" })}
            </Button>
            <Button
              variant="secondary"
              disabled={selectedTargets.length === 0}
              onClick={() =>
                navigate(`/content/${item.id}/posting?targets=${selectedTargets.join(",")}`)
              }
            >
              {intl.formatMessage({ id: "content.bulkPost" }, { count: selectedTargets.length })}
            </Button>
            {item.distributions.some((distribution) => distribution.stage === "cart") && (
              <Button
                variant="secondary"
                onClick={() => {
                  const cartIDs = item.distributions
                    .filter((distribution) => distribution.stage === "cart")
                    .map((distribution) => distribution.id);
                  setSelectedTargets(selectedTargets.length === cartIDs.length ? [] : cartIDs);
                }}
              >
                {intl.formatMessage({ id: "content.selectAllCart" })}
              </Button>
            )}
          </div>
          {item.distributions.length === 0 ? (
            <div className="hb-card hb-empty">
              <p>{intl.formatMessage({ id: "content.noTargets" })}</p>
            </div>
          ) : (
            <TargetGroups
              distributions={item.distributions}
              groups={groups.data?.groups ?? []}
              profiles={profiles.data?.profiles ?? []}
              platformName={platformName}
              selectedTargets={selectedTargets}
              onToggleTarget={(id) =>
                setSelectedTargets((current) =>
                  current.includes(id) ? current.filter((item) => item !== id) : [...current, id],
                )
              }
              onChanged={refresh}
              onNotice={setNotice}
              onError={setError}
            />
          )}
        </section>
      )}

      <section className="hb-card hb-danger-zone">
        <div className="hb-actions hb-actions--wrap">
          <Button
            variant="secondary"
            disabled={archiveContent.isPending}
            onClick={() => archiveContent.mutate()}
          >
            {intl.formatMessage({ id: "common.archive" })}
          </Button>
          <Button
            variant="danger"
            disabled={deleteContent.isPending}
            onClick={() => {
              if (window.confirm(intl.formatMessage({ id: "content.deleteConfirm" }))) {
                deleteContent.mutate();
              }
            }}
          >
            {intl.formatMessage({ id: "common.delete" })}
          </Button>
        </div>
      </section>

      {variantModal && (
        <VariantModal
          content={item}
          variant={variantModal.variant}
          platforms={platforms.data?.platforms ?? []}
          onClose={() => setVariantModal(null)}
          onSaved={async () => {
            setVariantModal(null);
            await refresh();
          }}
          errorMessage={errorMessage}
        />
      )}

      {targetModal && (
        <TargetModal
          content={item}
          groups={groups.data?.groups ?? []}
          profiles={profiles.data?.profiles ?? []}
          platformName={platformName}
          onClose={() => setTargetModal(false)}
          onSaved={async (added: number, skipped: number) => {
            setTargetModal(false);
            setNotice(intl.formatMessage({ id: "content.targetsAdded" }, { added, skipped }));
            await refresh();
          }}
          errorMessage={errorMessage}
        />
      )}
    </div>
  );
}

function ContentTitleEditor({
  item,
  onSaved,
  onError,
  errorMessage,
}: {
  item: ContentItem;
  onSaved: () => Promise<void>;
  onError: (message: string) => void;
  errorMessage: (code?: string, fallback?: string) => string;
}) {
  const intl = useIntl();
  const [title, setTitle] = useState(item.title);
  const save = useMutation({
    mutationFn: (nextTitle: string) =>
      apiJSON(`/api/v1/contents/${item.id}`, "PATCH", { title: nextTitle }),
    onSuccess: onSaved,
    onError: (err) => {
      setTitle(item.title);
      onError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      );
    },
  });
  return (
    <Form.Control
      className="hb-title-input"
      value={title}
      aria-label={intl.formatMessage({ id: "content.form.title" })}
      onChange={(event) => setTitle(event.target.value)}
      onBlur={() => {
        const trimmed = title.trim();
        if (trimmed && trimmed !== item.title) {
          save.mutate(trimmed);
        } else if (!trimmed) {
          setTitle(item.title);
        }
      }}
    />
  );
}

function SourceEditor({
  item,
  onSaved,
  onNotice,
  onError,
  errorMessage,
}: {
  item: ContentItem;
  onSaved: () => Promise<void>;
  onNotice: (message: string) => void;
  onError: (message: string) => void;
  errorMessage: (code?: string, fallback?: string) => string;
}) {
  const intl = useIntl();
  const [caption, setCaption] = useState(item.caption);
  const [notes, setNotes] = useState(item.notes);
  const [media, setMedia] = useState<MediaAsset[]>(mediaAssets(item.media));
  const save = useMutation({
    mutationFn: () =>
      apiJSON(`/api/v1/contents/${item.id}`, "PATCH", {
        title: item.title,
        caption,
        notes,
        media_ids: media.map((asset) => asset.id),
      }),
    onSuccess: async () => {
      onNotice(intl.formatMessage({ id: "common.saved" }));
      await onSaved();
    },
    onError: (err) =>
      onError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  return (
    <section className="hb-card hb-post-editor">
      <MediaUploader value={media} onChange={setMedia} />
      <Form.Control
        as="textarea"
        rows={4}
        value={caption}
        onChange={(event) => setCaption(event.target.value)}
        aria-label={intl.formatMessage({ id: "content.form.caption" })}
        placeholder={intl.formatMessage({ id: "content.form.caption" })}
        className="mt-3 mb-2"
      />
      <Form.Control
        as="textarea"
        rows={2}
        value={notes}
        onChange={(event) => setNotes(event.target.value)}
        aria-label={intl.formatMessage({ id: "content.form.notes" })}
        placeholder={intl.formatMessage({ id: "content.form.notes" })}
      />
      <div className="hb-form-actions">
        <Button disabled={save.isPending} onClick={() => save.mutate()}>
          {intl.formatMessage({ id: save.isPending ? "common.saving" : "common.save" })}
        </Button>
      </div>
    </section>
  );
}

function TargetGroups({
  distributions,
  groups,
  profiles,
  platformName,
  selectedTargets,
  onToggleTarget,
  onChanged,
  onNotice,
  onError,
}: {
  distributions: Distribution[];
  groups: AccountGroup[];
  profiles: AccountProfile[];
  platformName: (id: string) => string;
  selectedTargets: string[];
  onToggleTarget: (id: string) => void;
  onChanged: () => Promise<void>;
  onNotice: (message: string) => void;
  onError: (message: string) => void;
}) {
  const intl = useIntl();
  const accounts = new Map<string, { account: SocialAccount; profileName: string }>();
  for (const profile of profiles) {
    for (const account of profile.social_accounts) {
      accounts.set(account.id, { account, profileName: profile.name });
    }
  }
  const sortedGroups = [...groups].sort((a, b) => a.name.localeCompare(b.name));
  const ungroupedLabel = intl.formatMessage({ id: "content.noGroup" });
  const grouped = new Map<string, Distribution[]>();
  for (const distribution of distributions) {
    const group = sortedGroups.find((item) =>
      item.account_ids.includes(distribution.social_account_id),
    );
    const name = group?.name ?? distribution.target_group_names?.[0] ?? ungroupedLabel;
    const list = grouped.get(name) ?? [];
    list.push(distribution);
    grouped.set(name, list);
  }
  return (
    <div className="hb-target-groups">
      {Array.from(grouped.entries()).map(([groupName, items]) => (
        <section key={groupName} className="hb-card hb-target-group">
          <h3>{groupName}</h3>
          {items.map((distribution) => (
            <DistributionRow
              key={distribution.id}
              distribution={distribution}
              accountInfo={accounts.get(distribution.social_account_id)}
              platformName={platformName}
              selected={selectedTargets.includes(distribution.id)}
              onToggleTarget={() => onToggleTarget(distribution.id)}
              onChanged={onChanged}
              onNotice={onNotice}
              onError={onError}
            />
          ))}
        </section>
      ))}
    </div>
  );
}

function MediaGallery({ items }: { items: Array<{ id: string; media: MediaAsset }> }) {
  if (items.length === 0) return <p className="hb-muted">—</p>;
  return (
    <div className="hb-media-gallery">
      {items.map((item) => (
        <div key={item.id} className="hb-media-gallery__item">
          <MediaPreview
            src={item.media.url}
            mimeType={item.media.mime_type}
            name={item.media.original_name}
          />
        </div>
      ))}
    </div>
  );
}

function DistributionRow({
  distribution,
  accountInfo,
  platformName,
  selected,
  onToggleTarget,
  onChanged,
  onNotice,
  onError,
}: {
  distribution: Distribution;
  accountInfo?: { account: SocialAccount; profileName: string };
  platformName: (id: string) => string;
  selected: boolean;
  onToggleTarget: () => void;
  onChanged: () => Promise<void>;
  onNotice: (message: string) => void;
  onError: (message: string) => void;
}) {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const [date, setDate] = useState(distribution.planned_date);
  useEffect(() => setDate(distribution.planned_date), [distribution.planned_date]);
  const saveDate = useMutation({
    mutationFn: () =>
      apiJSON(`/api/v1/distributions/${distribution.id}`, "PATCH", { planned_date: date }),
    onSuccess: async () => {
      onNotice(intl.formatMessage({ id: "common.saved" }));
      await onChanged();
    },
    onError: (err) =>
      onError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const clearDate = useMutation({
    mutationFn: () =>
      apiJSON(`/api/v1/distributions/${distribution.id}`, "PATCH", { clear_planned_date: true }),
    onSuccess: async () => {
      onNotice(intl.formatMessage({ id: "common.saved" }));
      await onChanged();
    },
    onError: (err) =>
      onError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });
  const updateStage = useMutation({
    mutationFn: (stage: string) =>
      apiJSON(`/api/v1/distributions/${distribution.id}`, "PATCH", { stage }),
    onSuccess: async () => {
      onNotice(intl.formatMessage({ id: "common.saved" }));
      await onChanged();
    },
    onError: (err) =>
      onError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });

  const accountName =
    distribution.account_handle ||
    distribution.account_name ||
    distribution.social_account_id.slice(0, 8);
  return (
    <div className="hb-distribution-row">
      <div className="hb-distribution-row__main">
        {distribution.stage === "cart" && (
          <input
            type="checkbox"
            className="hb-target-select"
            checked={selected}
            onChange={onToggleTarget}
            aria-label={intl.formatMessage(
              { id: "content.selectTarget" },
              { account: accountName },
            )}
          />
        )}
        <Avatar src={accountInfo?.account.avatar_url} name={accountName} size={38} />
        <div>
          <strong>{accountName}</strong>
          <div className="hb-muted hb-distribution-row__platform">
            {platformName(distribution.platform)}
            {accountInfo?.profileName ? ` · ${accountInfo.profileName}` : ""}
          </div>
        </div>
      </div>
      <div className="hb-distribution-row__controls">
        <div className="hb-chip-row">
          <span className="hb-muted">{intl.formatMessage({ id: "content.plannedDate" })}:</span>
          <Form.Control
            type="date"
            size="sm"
            value={date}
            onChange={(event) => setDate(event.target.value)}
            aria-label={intl.formatMessage({ id: "content.plannedDate" })}
          />
          <Button
            size="sm"
            variant="secondary"
            disabled={!date || saveDate.isPending}
            onClick={() => saveDate.mutate()}
          >
            {intl.formatMessage({ id: "common.save" })}
          </Button>
          <Button
            size="sm"
            variant="secondary"
            disabled={!distribution.planned_date || clearDate.isPending}
            onClick={() => clearDate.mutate()}
          >
            {intl.formatMessage({ id: "content.clearDate" })}
          </Button>
        </div>
        <div className="hb-chip-row">
          <ClickableCode value={distribution.public_code} />
          {distribution.stage === "posted" ? (
            <span className="hb-badge hb-badge--active">
              {intl.formatMessage({ id: "content.stage.posted" })}
            </span>
          ) : (
            <Form.Select
              size="sm"
              className="hb-stage-select"
              value={distribution.stage}
              disabled={updateStage.isPending}
              aria-label={intl.formatMessage({ id: "content.stageLabel" })}
              onChange={(event) => updateStage.mutate(event.target.value)}
            >
              <option value="plan">{intl.formatMessage({ id: "content.stage.plan" })}</option>
              <option value="cart">{intl.formatMessage({ id: "content.stage.cart" })}</option>
              <option value="skipped">{intl.formatMessage({ id: "content.stage.skipped" })}</option>
            </Form.Select>
          )}
          <Link className="btn btn-sm btn-secondary" to={`/distributions/${distribution.id}`}>
            {intl.formatMessage({ id: "common.open" })}
          </Link>
        </div>
      </div>
    </div>
  );
}

function VariantModal({
  content,
  variant,
  platforms,
  onClose,
  onSaved,
  errorMessage,
}: {
  content: ContentItem;
  variant: ContentVariant | null;
  platforms: Platform[];
  onClose: () => void;
  onSaved: () => Promise<void>;
  errorMessage: (code?: string, fallback?: string) => string;
}) {
  const intl = useIntl();
  const used = new Set(content.variants.map((item) => item.platform));
  const available = platforms.filter((platform) => !used.has(platform.id));
  const [platform, setPlatform] = useState(variant?.platform ?? available[0]?.id ?? "");
  const [caption, setCaption] = useState(variant?.caption ?? content.caption);
  const [media, setMedia] = useState<MediaAsset[]>(
    variant ? mediaAssets(variant.media) : mediaAssets(content.media),
  );
  const [error, setError] = useState("");
  const save = useMutation({
    mutationFn: () => {
      const payload = variant
        ? { caption, media_ids: media.map((asset) => asset.id) }
        : { platform, caption, media_ids: media.map((asset) => asset.id) };
      return variant
        ? apiJSON(`/api/v1/variants/${variant.id}`, "PATCH", payload)
        : apiJSON(`/api/v1/contents/${content.id}/variants`, "POST", payload);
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
    <Modal show onHide={onClose} centered size="lg">
      <Form
        onSubmit={(event) => {
          event.preventDefault();
          setError("");
          save.mutate();
        }}
      >
        <Modal.Header closeButton>
          <Modal.Title>
            {intl.formatMessage({ id: variant ? "content.editVariant" : "content.addVariant" })}
          </Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {error && <Alert variant="danger">{error}</Alert>}
          {!variant && (
            <Form.Group className="mb-3" controlId="variant-platform">
              <Form.Label>
                {intl.formatMessage({ id: "content.form.platform" })}
                <RequiredMark />
              </Form.Label>
              <Form.Select value={platform} onChange={(event) => setPlatform(event.target.value)}>
                {available.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.name}
                  </option>
                ))}
              </Form.Select>
            </Form.Group>
          )}
          <Form.Group className="mb-3" controlId="variant-caption">
            <Form.Label>{intl.formatMessage({ id: "content.form.caption" })}</Form.Label>
            <Form.Control
              as="textarea"
              rows={5}
              value={caption}
              onChange={(event) => setCaption(event.target.value)}
            />
          </Form.Group>
          <Form.Group className="mb-3">
            <Form.Label>{intl.formatMessage({ id: "content.form.media" })}</Form.Label>
            <MediaUploader value={media} onChange={setMedia} />
          </Form.Group>
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" type="button" onClick={onClose}>
            {intl.formatMessage({ id: "common.cancel" })}
          </Button>
          <Button type="submit" disabled={save.isPending || (!variant && !platform)}>
            {intl.formatMessage({ id: "common.save" })}
          </Button>
        </Modal.Footer>
      </Form>
    </Modal>
  );
}

function TargetModal({
  content,
  groups,
  profiles,
  platformName,
  onClose,
  onSaved,
  errorMessage,
}: {
  content: ContentItem;
  groups: AccountGroup[];
  profiles: AccountProfile[];
  platformName: (id: string) => string;
  onClose: () => void;
  onSaved: (added: number, skipped: number) => Promise<void>;
  errorMessage: (code?: string, fallback?: string) => string;
}) {
  const intl = useIntl();
  const { timeZone } = useTimeZone();
  const existing = new Set(
    content.distributions.filter((d) => d.status !== "cancelled").map((d) => d.social_account_id),
  );
  const accounts = profiles.flatMap((profile) =>
    profile.social_accounts.map((account) => ({
      ...account,
      profileName: profile.name,
    })),
  );
  const unavailable = (account: (typeof accounts)[number]) =>
    existing.has(account.id) || account.archived || account.platform_status === "banned";
  const availableIDs = new Set(accounts.filter((a) => !unavailable(a)).map((a) => a.id));
  const [selectedGroups, setSelectedGroups] = useState<string[]>([]);
  const [selected, setSelected] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [result, setResult] = useState<{ added: number; skipped: number } | null>(null);

  const groupMembers = (group: AccountGroup) =>
    group.account_ids.filter((id) => availableIDs.has(id));
  const toggleGroup = (group: AccountGroup) => {
    if (selectedGroups.includes(group.id)) {
      const remainingGroups = groups.filter(
        (item) => item.id !== group.id && selectedGroups.includes(item.id),
      );
      const keep = new Set(remainingGroups.flatMap(groupMembers));
      const removed = groupMembers(group).filter((id) => !keep.has(id));
      setSelectedGroups(remainingGroups.map((item) => item.id));
      setSelected((current) => current.filter((id) => !removed.includes(id)));
    } else {
      setSelectedGroups([...selectedGroups, group.id]);
      setSelected((current) => Array.from(new Set([...current, ...groupMembers(group)])));
    }
  };
  const toggleAccount = (id: string) =>
    setSelected((current) =>
      current.includes(id) ? current.filter((item) => item !== id) : [...current, id],
    );

  const save = useMutation({
    mutationFn: () =>
      apiJSON<{ added: number; skipped: number }>(
        `/api/v1/contents/${content.id}/targets`,
        "POST",
        {
          group_ids: selectedGroups,
          account_ids: selected,
          timezone: timeZone,
        },
      ),
    onSuccess: async (data) => {
      setResult(data);
      await onSaved(data.added, data.skipped);
    },
    onError: (err) =>
      setError(
        err instanceof ApiError
          ? errorMessage(err.code, err.message)
          : intl.formatMessage({ id: "error.generic" }),
      ),
  });

  const platforms = Array.from(new Set(accounts.map((account) => account.platform)));
  return (
    <Modal show onHide={onClose} centered size="lg">
      <Modal.Header closeButton>
        <Modal.Title>{intl.formatMessage({ id: "content.addTargets" })}</Modal.Title>
      </Modal.Header>
      <Modal.Body>
        {error && <Alert variant="danger">{error}</Alert>}
        {result && (
          <Alert variant="success">
            {intl.formatMessage({ id: "content.targetsAdded" }, result)}
          </Alert>
        )}
        <h3 className="hb-subheading">{intl.formatMessage({ id: "content.groups" })}</h3>
        {groups.filter((group) => !group.archived).length === 0 ? (
          <p className="hb-muted">{intl.formatMessage({ id: "content.noGroups" })}</p>
        ) : (
          <div className="hb-checkbox-list mb-3">
            {groups
              .filter((group) => !group.archived)
              .map((group) => (
                <Form.Check
                  key={group.id}
                  type="checkbox"
                  id={`target-group-${group.id}`}
                  checked={selectedGroups.includes(group.id)}
                  onChange={() => toggleGroup(group)}
                  label={`${group.name} (${groupMembers(group).length})`}
                />
              ))}
          </div>
        )}
        <h3 className="hb-subheading">{intl.formatMessage({ id: "content.accounts" })}</h3>
        {platforms.map((platform) => (
          <div key={platform} className="mb-3">
            <h4 className="hb-subheading">{platformName(platform)}</h4>
            <div className="hb-checkbox-list">
              {accounts
                .filter((account) => account.platform === platform)
                .map((account) => (
                  <Form.Check
                    key={account.id}
                    type="checkbox"
                    id={`target-account-${account.id}`}
                    disabled={unavailable(account)}
                    checked={selected.includes(account.id)}
                    onChange={() => toggleAccount(account.id)}
                    label={`${account.profileName} · ${account.handle || account.display_name || account.id.slice(0, 8)}${existing.has(account.id) ? " (target)" : ""}${account.archived ? " (archived)" : ""}${account.platform_status === "banned" ? " (banned)" : ""}`}
                  />
                ))}
            </div>
          </div>
        ))}
      </Modal.Body>
      <Modal.Footer>
        <Button variant="secondary" onClick={onClose}>
          {intl.formatMessage({ id: "common.cancel" })}
        </Button>
        <Button disabled={selected.length === 0 || save.isPending} onClick={() => save.mutate()}>
          {intl.formatMessage({ id: "content.addSelected" }, { count: selected.length })}
        </Button>
      </Modal.Footer>
    </Modal>
  );
}
