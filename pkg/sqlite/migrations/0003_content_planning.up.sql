CREATE TABLE IF NOT EXISTS media_assets (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    relative_path TEXT NOT NULL UNIQUE,
    original_name TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    created_by TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS contents (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    title TEXT NOT NULL DEFAULT '',
    caption TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS content_media_items (
    id TEXT PRIMARY KEY,
    content_id TEXT NOT NULL REFERENCES contents(id) ON DELETE CASCADE,
    media_id TEXT NOT NULL REFERENCES media_assets(id),
    position INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_content_media_content ON content_media_items(content_id, position);

CREATE TABLE IF NOT EXISTS content_variants (
    id TEXT PRIMARY KEY,
    content_id TEXT NOT NULL REFERENCES contents(id) ON DELETE CASCADE,
    platform TEXT NOT NULL,
    caption TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(content_id, platform)
);

CREATE TABLE IF NOT EXISTS variant_media_items (
    id TEXT PRIMARY KEY,
    variant_id TEXT NOT NULL REFERENCES content_variants(id) ON DELETE CASCADE,
    media_id TEXT NOT NULL REFERENCES media_assets(id),
    position INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_variant_media_variant ON variant_media_items(variant_id, position);

CREATE TABLE IF NOT EXISTS distributions (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    content_id TEXT NOT NULL REFERENCES contents(id) ON DELETE CASCADE,
    variant_id TEXT NOT NULL REFERENCES content_variants(id) ON DELETE CASCADE,
    social_account_id TEXT NOT NULL REFERENCES social_accounts(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'queued', 'published', 'cancelled')),
    queue_position INTEGER NOT NULL DEFAULT 0,
    planned_date TEXT,
    caption_override TEXT,
    media_overridden INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_distributions_content ON distributions(content_id);
CREATE INDEX IF NOT EXISTS idx_distributions_account_queue ON distributions(social_account_id, status, queue_position);
CREATE INDEX IF NOT EXISTS idx_distributions_planned ON distributions(workspace_id, planned_date);

CREATE TABLE IF NOT EXISTS distribution_media_items (
    id TEXT PRIMARY KEY,
    distribution_id TEXT NOT NULL REFERENCES distributions(id) ON DELETE CASCADE,
    media_id TEXT NOT NULL REFERENCES media_assets(id),
    position INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_distribution_media_distribution ON distribution_media_items(distribution_id, position);

CREATE TABLE IF NOT EXISTS public_refs (
    code TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('content', 'distribution')),
    entity_id TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE(entity_type, entity_id)
);

CREATE INDEX IF NOT EXISTS idx_public_refs_entity ON public_refs(entity_type, entity_id);
