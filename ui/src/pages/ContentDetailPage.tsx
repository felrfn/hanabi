import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { useIntl } from "react-intl";
import { Link, useParams } from "react-router-dom";
import { MediaUploader } from "src/components/MediaUploader/MediaUploader";
import { CopyButton } from "src/components/Shared/CopyButton";
import { MediaPreview } from "src/components/Shared/MediaPreview";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import type { AccountGroup, AccountProfile, Platform } from "src/core/accounts";
import { ApiError, apiFetch, apiJSON } from "src/core/api";
import {
  type ContentItem,
  type ContentVariant,
  type Distribution,
  type MediaAsset,
  mediaAssets,
} from "src/core/content";
import { useErrorMessage } from "src/core/i18n";
import { useTimeZone } from "src/core/timezone";

type Tab = "source" | "variants" | "targets";

export function ContentDetailPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const queryClient = useQueryClient();
  const { contentId } = useParams();
  const [tab, setTab] = useState<Tab>("source");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const [variantModal, setVariantModal] = useState<{ variant: ContentVariant | null } | null>(null);
  const [targetModal, setTargetModal] = useState(false);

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
    await queryClient.invalidateQueries({ queryKey: ["content", contentId] });
    await queryClient.invalidateQueries({ queryKey: ["contents"] });
  };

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
        <div>
          <h2>{item.title}</h2>
          <p className="hb-muted">
            {intl.formatMessage({ id: "content.publicCode" })}: <code>{item.public_code}</code>{" "}
            <CopyButton
              value={item.public_code}
              label={intl.formatMessage({ id: "content.copyCode" })}
            />
          </p>
        </div>
        <div className="hb-actions">
          <Link className="btn btn-secondary" to={`/content/${item.id}/edit`}>
            {intl.formatMessage({ id: "content.editSource" })}
          </Link>
          <Link to="/content">{intl.formatMessage({ id: "common.cancel" })}</Link>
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
        <section className="hb-card">
          <h3>{intl.formatMessage({ id: "content.form.title" })}</h3>
          <p>{item.title}</p>
          <h3>{intl.formatMessage({ id: "content.form.caption" })}</h3>
          <p className="hb-pre-line">{item.caption || "—"}</p>
          {item.notes && (
            <>
              <h3>{intl.formatMessage({ id: "content.form.notes" })}</h3>
              <p className="hb-pre-line">{item.notes}</p>
            </>
          )}
          <h3>{intl.formatMessage({ id: "content.form.media" })}</h3>
          <MediaGallery items={item.media} />
        </section>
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
                <article key={variant.id} className="hb-card">
                  <div className="hb-card__title-row">
                    <h3>{platformName(variant.platform)}</h3>
                    <Button
                      size="sm"
                      variant="secondary"
                      onClick={() => setVariantModal({ variant })}
                    >
                      {intl.formatMessage({ id: "common.edit" })}
                    </Button>
                  </div>
                  <p className="hb-pre-line">{variant.caption || "—"}</p>
                  <MediaGallery items={variant.media} />
                </article>
              ))}
            </div>
          )}
        </section>
      )}

      {tab === "targets" && (
        <section className="hb-page">
          <div className="hb-toolbar">
            <Button onClick={() => setTargetModal(true)}>
              {intl.formatMessage({ id: "content.addTargets" })}
            </Button>
          </div>
          {item.distributions.length === 0 ? (
            <div className="hb-card hb-empty">
              <p>{intl.formatMessage({ id: "content.noTargets" })}</p>
            </div>
          ) : (
            <div className="hb-card">
              {item.distributions.map((distribution) => (
                <DistributionRow
                  key={distribution.id}
                  distribution={distribution}
                  platformName={platformName}
                  onChanged={refresh}
                  onNotice={setNotice}
                  onError={setError}
                />
              ))}
            </div>
          )}
        </section>
      )}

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
  platformName,
  onChanged,
  onNotice,
  onError,
}: {
  distribution: Distribution;
  platformName: (id: string) => string;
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

  return (
    <div className="hb-distribution-row">
      <div className="hb-distribution-row__main">
        <strong>{platformName(distribution.platform)}</strong>
        <span>{distribution.account_handle || distribution.account_name}</span>
        <span className="hb-badge hb-badge--muted">{distribution.status}</span>
        <span className="hb-muted">
          {intl.formatMessage({ id: "content.queuePosition" })}: {distribution.queue_position}
        </span>
      </div>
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
        <code>{distribution.public_code}</code>
        <CopyButton
          value={distribution.public_code}
          label={intl.formatMessage({ id: "content.copyCode" })}
        />
        <Link className="btn btn-sm btn-secondary" to={`/distributions/${distribution.id}`}>
          {intl.formatMessage({ id: "common.open" })}
        </Link>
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
