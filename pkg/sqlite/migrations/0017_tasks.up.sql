CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (type IN ('post', 'comment', 'link')),
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'done')),
    position INTEGER NOT NULL DEFAULT 0,
    title TEXT NOT NULL DEFAULT '',
    distribution_id TEXT REFERENCES distributions(id) ON DELETE CASCADE,
    comment_id TEXT REFERENCES comments(id) ON DELETE SET NULL,
    link_usage_id TEXT REFERENCES link_usages(id) ON DELETE SET NULL,
    link_id TEXT REFERENCES links(id) ON DELETE SET NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_workspace_status_position
    ON tasks(workspace_id, status, position);

CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_post_distribution
    ON tasks(distribution_id) WHERE type = 'post' AND distribution_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_comment_target
    ON tasks(distribution_id, comment_id)
    WHERE type = 'comment' AND distribution_id IS NOT NULL AND comment_id IS NOT NULL;
