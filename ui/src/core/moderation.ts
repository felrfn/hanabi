import type { MediaItem } from "./content";
import type { Comment } from "./publishing";

export type ModerationReasonCategory = {
  id: string;
  name: string;
  archived: boolean;
};

export type ModerationCaseType =
  "post_takedown" | "account_banned" | "account_restricted" | "comment_deleted";

export type ModerationCaseStatus = "open" | "resolved" | "dismissed";

export type ModerationTargetType =
  "caption" | "media" | "comment" | "link_usage" | "account" | "unknown";

export type ModerationTarget = {
  id: string;
  case_id: string;
  target_type: ModerationTargetType;
  entity_id: string;
  snapshot: Record<string, unknown>;
  created_at: string;
};

export type ModerationReplacement = {
  id: string;
  status: string;
  platform: string;
  account_handle: string;
  account_name: string;
  planned_date: string;
  created_at: string;
};

export type ModerationAffectedDistribution = {
  id: string;
  status: string;
  platform: string;
  account_handle: string;
  account_name: string;
  content_id: string;
  content_title?: string;
  planned_date?: string;
};

export type ModerationCase = {
  id: string;
  case_type: ModerationCaseType;
  status: ModerationCaseStatus;
  reason_category_id: string;
  reason_name: string;
  notes: string;
  detected_at: string;
  evidence_url: string;
  evidence_note: string;
  distribution_id?: string;
  social_account_id?: string;
  content_id?: string;
  content_title?: string;
  platform?: string;
  account_handle?: string;
  account_name?: string;
  targets: ModerationTarget[];
  replacements: ModerationReplacement[];
  comment_replacements: Comment[];
  affected_distributions?: ModerationAffectedDistribution[];
  has_replacement: boolean;
  resolved_at?: string;
  created_at: string;
  updated_at: string;
};

export type DistributionModeration = {
  open_cases: ModerationCase[];
  affected_comment_ids: string[];
  affected_link_usage_ids: string[];
  replacements: ModerationReplacement[];
};

export type ReplacementCommentPreview = {
  source_comment_id: string;
  body: string;
  media: MediaItem[];
  link_ids: string[];
  position: number;
};

export type ReplacementPreview = {
  case_id: string;
  source_distribution_id: string;
  content_id: string;
  content_title: string;
  source_caption: string;
  source_media: MediaItem[];
  clean_caption: string;
  clean_media: MediaItem[];
  comments: ReplacementCommentPreview[];
};

export type CommentReplacementPreview = {
  case_id: string;
  distribution_id: string;
  source_comment_id: string;
  body: string;
  media: MediaItem[];
  link_ids: string[];
  targeted: boolean;
};
