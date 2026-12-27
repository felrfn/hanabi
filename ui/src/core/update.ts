export type UpdateStatus = {
  current_version: string;
  latest_version: string;
  latest_tag: string;
  changelog: string;
  release_url: string;
  last_checked_at: string;
  last_error: string;
  dismissed_version: string;
  update_available: boolean;
  dismissed: boolean;
  auto_check_enabled: boolean;
};
