ALTER TABLE account_profiles ADD COLUMN avatar_media_id TEXT REFERENCES media_assets(id) ON DELETE SET NULL;
ALTER TABLE account_profiles ADD COLUMN default_upload_interval_unit TEXT CHECK (default_upload_interval_unit IN ('days', 'months') OR default_upload_interval_unit IS NULL);
ALTER TABLE account_profiles ADD COLUMN default_upload_interval_value INTEGER;

ALTER TABLE social_accounts ADD COLUMN avatar_media_id TEXT REFERENCES media_assets(id) ON DELETE SET NULL;
ALTER TABLE social_accounts ADD COLUMN categories_overridden INTEGER NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS account_profile_categories (
    profile_id TEXT NOT NULL REFERENCES account_profiles(id) ON DELETE CASCADE,
    category_id TEXT NOT NULL REFERENCES account_categories(id) ON DELETE CASCADE,
    PRIMARY KEY (profile_id, category_id)
);

INSERT OR IGNORE INTO account_profile_categories (profile_id, category_id)
SELECT DISTINCT sa.profile_id, sac.category_id
FROM social_accounts sa
JOIN social_account_categories sac ON sac.social_account_id = sa.id;
