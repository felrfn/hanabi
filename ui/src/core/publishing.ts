import type { Distribution, MediaItem } from "./content";
import type { DistributionModeration } from "./moderation";

export type Link = {
  id: string;
  name: string;
  url: string;
  notes: string;
  archived: boolean;
  usage_count: number;
  usage_locations?: LinkUsage[];
};

export type LinkUsage = {
  id: string;
  comment_id: string;
  link_id: string;
  name: string;
  url: string;
  status: "planned" | "posted" | "missing" | "failed_verification";
  distribution_id?: string;
  content_id?: string;
  content_title?: string;
  platform?: string;
  account_handle?: string;
  account_name?: string;
  comment_body?: string;
  comment_status?: "pending" | "done";
  comment_position?: number;
  comment_archived?: boolean;
};

export type LinkReplacementDetail = {
  usage_id: string;
  comment_id: string;
  distribution_id: string;
  action: "applied" | "comment_task";
  new_comment_id?: string;
};

export type LinkReplacement = {
  id: string;
  old_link_id: string;
  new_link_id: string;
  old_link_name: string;
  old_link_url: string;
  new_link_name: string;
  new_link_url: string;
  applied_count: number;
  task_count: number;
  details: LinkReplacementDetail[];
  created_by: string;
  created_at: string;
};

export type LinkDetail = {
  link: Link;
  usages: LinkUsage[];
  replacements: LinkReplacement[];
};

export type LinkReplacementPreview = {
  old_link: Link;
  new_link: Link;
  usages: LinkUsage[];
};

export type LinkReplacementResult = {
  id: string;
  old_link_id: string;
  new_link_id: string;
  applied_count: number;
  task_count: number;
};

export type Comment = {
  id: string;
  distribution_id: string;
  body: string;
  position: number;
  status: "pending" | "done";
  archived: boolean;
  source_comment_id?: string;
  overridden?: boolean;
  replaces_comment_id?: string;
  media: MediaItem[];
  links: LinkUsage[];
  content_title?: string;
  platform?: string;
  account_handle?: string;
};

export type PublicationRecord = {
  id: string;
  distribution_id: string;
  published_at: string;
  url: string;
  note: string;
  snapshot_caption: string;
  snapshot_media: MediaItem[];
  created_at: string;
  updated_at: string;
};

export type DistributionDetail = {
  distribution: Distribution;
  comments: Comment[];
  publication_record: PublicationRecord | null;
  moderation: DistributionModeration;
};

export type PublicationHistoryItem = {
  id: string;
  published_at: string;
  url: string;
  note: string;
  content_title: string;
  platform: string;
  account_handle: string;
  distribution_id: string;
};

export type ActivityLogItem = {
  id: number;
  actor: string;
  action: string;
  entity_type: string;
  entity_id: string;
  created_at: string;
};

export type Task = {
  id: string;
  type: "post" | "comment" | "link";
  status: "open" | "done";
  position: number;
  title: string;
  distribution_id?: string;
  content_id?: string;
  content_title?: string;
  platform?: string;
  account_handle?: string;
  account_name?: string;
  comment_id?: string;
  comment_body?: string;
  link_id?: string;
  link_usage_id?: string;
  link_name?: string;
  link_url?: string;
  created_at: string;
  updated_at: string;
};
