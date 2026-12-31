import type { AccountCategory, AccountGroup, AccountProfile, SocialAccount } from "./accounts";
import type { ContentItem } from "./content";
import type { ModerationReasonCategory } from "./moderation";
import type { Comment, Link } from "./publishing";

export type ArchiveData = {
  contents: ContentItem[];
  profiles: AccountProfile[];
  social_accounts: SocialAccount[];
  account_categories: AccountCategory[];
  account_groups: AccountGroup[];
  links: Link[];
  moderation_categories: ModerationReasonCategory[];
  comments: Comment[];
};
