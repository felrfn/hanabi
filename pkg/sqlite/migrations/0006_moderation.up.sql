CREATE TABLE IF NOT EXISTS moderation_reason_categories (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    archived_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(workspace_id, name)
);

CREATE TABLE IF NOT EXISTS moderation_cases (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    case_type TEXT NOT NULL CHECK (case_type IN ('post_takedown', 'account_banned', 'account_restricted', 'comment_deleted')),
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved', 'dismissed')),
    reason_category_id TEXT NOT NULL REFERENCES moderation_reason_categories(id),
    notes TEXT NOT NULL DEFAULT '',
    detected_at TEXT NOT NULL,
    evidence_url TEXT NOT NULL DEFAULT '',
    evidence_note TEXT NOT NULL DEFAULT '',
    distribution_id TEXT REFERENCES distributions(id) ON DELETE SET NULL,
    social_account_id TEXT REFERENCES social_accounts(id) ON DELETE SET NULL,
    resolved_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_moderation_cases_workspace ON moderation_cases(workspace_id, status, detected_at);
CREATE INDEX IF NOT EXISTS idx_moderation_cases_distribution ON moderation_cases(distribution_id);
CREATE INDEX IF NOT EXISTS idx_moderation_cases_account ON moderation_cases(social_account_id);

CREATE TABLE IF NOT EXISTS moderation_targets (
    id TEXT PRIMARY KEY,
    case_id TEXT NOT NULL REFERENCES moderation_cases(id) ON DELETE CASCADE,
    target_type TEXT NOT NULL CHECK (target_type IN ('caption', 'media', 'comment', 'link_usage', 'account', 'unknown')),
    entity_id TEXT NOT NULL,
    snapshot_json TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_moderation_targets_case ON moderation_targets(case_id);
CREATE INDEX IF NOT EXISTS idx_moderation_targets_entity ON moderation_targets(target_type, entity_id);

CREATE TABLE IF NOT EXISTS moderation_case_distributions (
    case_id TEXT NOT NULL REFERENCES moderation_cases(id) ON DELETE CASCADE,
    distribution_id TEXT NOT NULL REFERENCES distributions(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    PRIMARY KEY (case_id, distribution_id)
);

CREATE INDEX IF NOT EXISTS idx_moderation_case_distributions_distribution ON moderation_case_distributions(distribution_id);

ALTER TABLE distributions ADD COLUMN replaces_distribution_id TEXT REFERENCES distributions(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_distributions_replaces ON distributions(replaces_distribution_id);

INSERT OR IGNORE INTO moderation_reason_categories (id, workspace_id, name, created_at, updated_at)
SELECT 'mrc-' || lower(hex(randomblob(16))), w.id, r.name,
       strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
FROM workspaces w
CROSS JOIN (
    SELECT 'copyright' AS name
    UNION ALL SELECT 'community guidelines'
    UNION ALL SELECT 'spam'
    UNION ALL SELECT 'misleading'
    UNION ALL SELECT 'sensitive'
    UNION ALL SELECT 'account issue'
    UNION ALL SELECT 'unknown'
    UNION ALL SELECT 'other'
) r;
