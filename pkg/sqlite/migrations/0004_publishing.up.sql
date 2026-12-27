CREATE TABLE IF NOT EXISTS links (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    archived_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS comments (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    distribution_id TEXT NOT NULL REFERENCES distributions(id) ON DELETE CASCADE,
    body TEXT NOT NULL DEFAULT '',
    position INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'done')),
    replaces_comment_id TEXT REFERENCES comments(id) ON DELETE SET NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_comments_distribution ON comments(distribution_id, position);

CREATE TABLE IF NOT EXISTS comment_media_items (
    id TEXT PRIMARY KEY,
    comment_id TEXT NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    media_id TEXT NOT NULL REFERENCES media_assets(id),
    position INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_comment_media_comment ON comment_media_items(comment_id, position);

CREATE TABLE IF NOT EXISTS link_usages (
    id TEXT PRIMARY KEY,
    comment_id TEXT NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    link_id TEXT NOT NULL REFERENCES links(id),
    status TEXT NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'posted', 'missing', 'failed_verification')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(comment_id, link_id)
);

CREATE INDEX IF NOT EXISTS idx_link_usages_comment ON link_usages(comment_id);
CREATE INDEX IF NOT EXISTS idx_link_usages_link ON link_usages(link_id);

CREATE TABLE IF NOT EXISTS publication_records (
    id TEXT PRIMARY KEY,
    distribution_id TEXT NOT NULL UNIQUE REFERENCES distributions(id) ON DELETE CASCADE,
    published_at TEXT NOT NULL,
    url TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    snapshot_caption TEXT NOT NULL,
    snapshot_media_json TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS publication_attempts (
    id TEXT PRIMARY KEY,
    distribution_id TEXT NOT NULL REFERENCES distributions(id) ON DELETE CASCADE,
    action TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);
