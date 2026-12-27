CREATE TABLE IF NOT EXISTS account_categories (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    archived_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(workspace_id, name)
);

CREATE TABLE IF NOT EXISTS account_profiles (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    login_identifier TEXT NOT NULL,
    login_method TEXT NOT NULL CHECK (login_method IN ('password', 'google_sso')),
    password_ciphertext TEXT,
    credential_notes_ciphertext TEXT,
    account_notes TEXT NOT NULL DEFAULT '',
    archived_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS social_accounts (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    profile_id TEXT NOT NULL REFERENCES account_profiles(id) ON DELETE CASCADE,
    platform TEXT NOT NULL,
    handle TEXT NOT NULL DEFAULT '',
    display_name TEXT NOT NULL DEFAULT '',
    platform_status TEXT NOT NULL DEFAULT 'active' CHECK (platform_status IN ('active', 'restricted', 'banned')),
    archived_at TEXT,
    upload_interval_unit TEXT CHECK (upload_interval_unit IN ('days', 'months') OR upload_interval_unit IS NULL),
    upload_interval_value INTEGER,
    override_login_method TEXT CHECK (override_login_method IN ('password', 'google_sso') OR override_login_method IS NULL),
    override_login_identifier TEXT,
    override_password_ciphertext TEXT,
    override_credential_notes_ciphertext TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(profile_id, platform)
);

CREATE TABLE IF NOT EXISTS social_account_categories (
    social_account_id TEXT NOT NULL REFERENCES social_accounts(id) ON DELETE CASCADE,
    category_id TEXT NOT NULL REFERENCES account_categories(id) ON DELETE CASCADE,
    PRIMARY KEY (social_account_id, category_id)
);

CREATE TABLE IF NOT EXISTS account_groups (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    archived_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(workspace_id, name)
);

CREATE TABLE IF NOT EXISTS account_group_members (
    group_id TEXT NOT NULL REFERENCES account_groups(id) ON DELETE CASCADE,
    account_id TEXT NOT NULL REFERENCES social_accounts(id) ON DELETE CASCADE,
    PRIMARY KEY (group_id, account_id)
);

CREATE INDEX IF NOT EXISTS idx_social_accounts_profile ON social_accounts(profile_id);
CREATE INDEX IF NOT EXISTS idx_social_accounts_platform ON social_accounts(workspace_id, platform);
CREATE INDEX IF NOT EXISTS idx_account_group_members_account ON account_group_members(account_id);
