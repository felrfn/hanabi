export type MediaAsset = {
  id: string;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  url: string;
  thumbnail_url?: string;
};

export type MediaItem = {
  id: string;
  media: MediaAsset;
};

export type ContentVariant = {
  id: string;
  platform: string;
  caption: string;
  media: MediaItem[];
};

export type Distribution = {
  id: string;
  content_id: string;
  variant_id: string;
  social_account_id: string;
  platform: string;
  account_handle: string;
  account_name: string;
  status: "draft" | "queued" | "published" | "cancelled";
  stage: "plan" | "cart" | "posted" | "skipped";
  queue_position: number;
  planned_date: string;
  caption_override?: string;
  media_overridden: boolean;
  public_code: string;
  content_title?: string;
  content_caption?: string;
  updated_at?: string;
  media?: MediaItem[];
  replaces_distribution_id?: string;
  target_group_names?: string[];
};

export type ContentItem = {
  id: string;
  title: string;
  caption: string;
  notes: string;
  media: MediaItem[];
  variants: ContentVariant[];
  distributions: Distribution[];
  comments: ContentComment[];
  public_code: string;
  archived: boolean;
  created_at: string;
  updated_at: string;
};

import type { ModerationCase } from "./moderation";
import type { Comment, LinkUsage, PublicationRecord } from "./publishing";

export type ContentComment = {
  id: string;
  content_id: string;
  body: string;
  position: number;
  media: MediaItem[];
  links: LinkUsage[];
};

export type PostingTarget = {
  distribution: Distribution;
  caption: string;
  media: MediaItem[];
  comments: Comment[];
  publication_record?: PublicationRecord;
};

export type PostingSession = {
  content_id: string;
  content_title: string;
  public_code: string;
  targets: PostingTarget[];
};

export type DashboardData = {
  ready: Distribution[];
  scheduled: Distribution[];
  pending_comments: Comment[];
  links_to_check: LinkUsage[];
  open_moderation: ModerationCase[];
  tasks?: import("./publishing").Task[];
};

export function mediaAssets(items: MediaItem[]): MediaAsset[] {
  return items.map((item) => item.media);
}
