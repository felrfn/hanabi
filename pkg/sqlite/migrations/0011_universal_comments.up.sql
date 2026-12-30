CREATE TABLE IF NOT EXISTS content_comments (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    content_id TEXT NOT NULL REFERENCES contents(id) ON DELETE CASCADE,
    body TEXT NOT NULL DEFAULT '',
    position INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_content_comments_content ON content_comments(content_id, position);

CREATE TABLE IF NOT EXISTS content_comment_media_items (
    id TEXT PRIMARY KEY,
    content_comment_id TEXT NOT NULL REFERENCES content_comments(id) ON DELETE CASCADE,
    media_id TEXT NOT NULL REFERENCES media_assets(id),
    position INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_content_comment_media_comment ON content_comment_media_items(content_comment_id, position);

CREATE TABLE IF NOT EXISTS content_comment_links (
    content_comment_id TEXT NOT NULL REFERENCES content_comments(id) ON DELETE CASCADE,
    link_id TEXT NOT NULL REFERENCES links(id),
    PRIMARY KEY (content_comment_id, link_id)
);

ALTER TABLE comments ADD COLUMN source_comment_id TEXT REFERENCES content_comments(id) ON DELETE SET NULL;
ALTER TABLE comments ADD COLUMN overridden INTEGER NOT NULL DEFAULT 0;
