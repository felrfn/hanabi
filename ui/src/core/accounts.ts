export type Platform = {
  id: string;
  name: string;
  capability: string;
};

export type AccountCategory = {
  id: string;
  name: string;
  archived: boolean;
};

export type SocialAccount = {
  id: string;
  profile_id: string;
  profile_name?: string;
  platform: string;
  handle: string;
  display_name: string;
  platform_status: "active" | "restricted" | "banned";
  archived: boolean;
  avatar_url?: string;
  upload_interval_unit: "" | "days" | "months";
  upload_interval_value: number;
  categories: AccountCategory[];
  categories_overridden: boolean;
  has_override: boolean;
  override_login_method?: string;
  override_login_identifier?: string;
};

export type AccountProfile = {
  id: string;
  name: string;
  login_identifier: string;
  login_method: "password" | "google_sso";
  account_notes: string;
  archived: boolean;
  avatar_url?: string;
  default_upload_interval_unit: "" | "days" | "months";
  default_upload_interval_value: number;
  categories: AccountCategory[];
  has_password: boolean;
  has_credential_notes: boolean;
  social_accounts: SocialAccount[];
};

export type AccountGroup = {
  id: string;
  name: string;
  archived: boolean;
  account_ids: string[];
};

export type RevealResult = {
  login_method: string;
  login_identifier: string;
  password?: string;
  credential_notes?: string;
  using_override: boolean;
};

export type CredentialStatus = {
  unlocked: boolean;
  expires_at: string | null;
  vault_available: boolean;
};

export type ProfilePayload = {
  name: string;
  login_identifier: string;
  login_method: "password" | "google_sso";
  password?: string;
  credential_notes?: string;
  account_notes: string;
  platforms: string[];
  category_ids: string[];
  avatar_media_id?: string;
  default_upload_interval_unit: "" | "days" | "months";
  default_upload_interval_value: number;
  archived: boolean;
};

export type SocialAccountPayload = {
  handle?: string;
  display_name?: string;
  platform_status?: string;
  archived?: boolean;
  upload_interval_unit?: string;
  upload_interval_value?: number;
  category_ids?: string[];
  categories_overridden?: boolean;
  avatar_media_id?: string;
  moderation_reason_category_id?: string;
  moderation_notes?: string;
};

export type OverridePayload = {
  login_method: "" | "password" | "google_sso";
  login_identifier: string;
  password?: string;
  credential_notes?: string;
};
