CREATE TABLE IF NOT EXISTS link_replacements (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    old_link_id TEXT NOT NULL REFERENCES links(id),
    new_link_id TEXT NOT NULL REFERENCES links(id),
    applied_count INTEGER NOT NULL DEFAULT 0,
    task_count INTEGER NOT NULL DEFAULT 0,
    details TEXT NOT NULL DEFAULT '[]',
    created_by TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_link_replacements_old ON link_replacements(workspace_id, old_link_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_link_replacements_new ON link_replacements(workspace_id, new_link_id, created_at DESC);
