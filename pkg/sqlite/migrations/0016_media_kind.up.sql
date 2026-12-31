ALTER TABLE media_assets ADD COLUMN kind TEXT NOT NULL DEFAULT 'content' CHECK (kind IN ('content', 'comment', 'avatar'));
