package models

type Link struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	URL            string      `json:"url"`
	Notes          string      `json:"notes"`
	Archived       bool        `json:"archived"`
	UsageCount     int         `json:"usage_count"`
	UsageLocations []LinkUsage `json:"usage_locations"`
}

type LinkUsage struct {
	ID              string `json:"id"`
	CommentID       string `json:"comment_id"`
	LinkID          string `json:"link_id"`
	Name            string `json:"name"`
	URL             string `json:"url"`
	Status          string `json:"status"`
	DistributionID  string `json:"distribution_id,omitempty"`
	ContentID       string `json:"content_id,omitempty"`
	ContentTitle    string `json:"content_title,omitempty"`
	Platform        string `json:"platform,omitempty"`
	AccountHandle   string `json:"account_handle,omitempty"`
	AccountName     string `json:"account_name,omitempty"`
	CommentBody     string `json:"comment_body,omitempty"`
	CommentStatus   string `json:"comment_status,omitempty"`
	CommentPosition int    `json:"comment_position,omitempty"`
	CommentArchived bool   `json:"comment_archived,omitempty"`
}

type Comment struct {
	ID                string      `json:"id"`
	DistributionID    string      `json:"distribution_id"`
	Body              string      `json:"body"`
	Position          int         `json:"position"`
	Status            string      `json:"status"`
	Archived          bool        `json:"archived"`
	SourceCommentID   string      `json:"source_comment_id,omitempty"`
	Overridden        bool        `json:"overridden,omitempty"`
	ReplacesCommentID string      `json:"replaces_comment_id,omitempty"`
	Media             []MediaItem `json:"media"`
	Links             []LinkUsage `json:"links"`
	ContentTitle      string      `json:"content_title,omitempty"`
	Platform          string      `json:"platform,omitempty"`
	AccountHandle     string      `json:"account_handle,omitempty"`
}

type PublicationRecord struct {
	ID              string      `json:"id"`
	DistributionID  string      `json:"distribution_id"`
	PublishedAt     string      `json:"published_at"`
	URL             string      `json:"url"`
	Note            string      `json:"note"`
	SnapshotCaption string      `json:"snapshot_caption"`
	SnapshotMedia   []MediaItem `json:"snapshot_media"`
	CreatedAt       string      `json:"created_at"`
	UpdatedAt       string      `json:"updated_at"`
	ContentTitle    string      `json:"content_title,omitempty"`
	Platform        string      `json:"platform,omitempty"`
	AccountHandle   string      `json:"account_handle,omitempty"`
}

type PublicationHistoryItem struct {
	ID             string `json:"id"`
	PublishedAt    string `json:"published_at"`
	URL            string `json:"url"`
	Note           string `json:"note"`
	ContentTitle   string `json:"content_title"`
	Platform       string `json:"platform"`
	AccountHandle  string `json:"account_handle"`
	DistributionID string `json:"distribution_id"`
}

type ActivityLogItem struct {
	ID         int    `json:"id"`
	Actor      string `json:"actor"`
	Action     string `json:"action"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	CreatedAt  string `json:"created_at"`
}

type Task struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	Status         string `json:"status"`
	Position       int    `json:"position"`
	Title          string `json:"title"`
	DistributionID string `json:"distribution_id,omitempty"`
	ContentID      string `json:"content_id,omitempty"`
	ContentTitle   string `json:"content_title,omitempty"`
	Platform       string `json:"platform,omitempty"`
	AccountHandle  string `json:"account_handle,omitempty"`
	AccountName    string `json:"account_name,omitempty"`
	CommentID      string `json:"comment_id,omitempty"`
	CommentBody    string `json:"comment_body,omitempty"`
	LinkID         string `json:"link_id,omitempty"`
	LinkUsageID    string `json:"link_usage_id,omitempty"`
	LinkName       string `json:"link_name,omitempty"`
	LinkURL        string `json:"link_url,omitempty"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type LinkReplacementDetail struct {
	UsageID        string `json:"usage_id"`
	CommentID      string `json:"comment_id"`
	DistributionID string `json:"distribution_id"`
	Action         string `json:"action"`
	NewCommentID   string `json:"new_comment_id,omitempty"`
}

type LinkReplacement struct {
	ID           string                  `json:"id"`
	OldLinkID    string                  `json:"old_link_id"`
	NewLinkID    string                  `json:"new_link_id"`
	OldLinkName  string                  `json:"old_link_name"`
	OldLinkURL   string                  `json:"old_link_url"`
	NewLinkName  string                  `json:"new_link_name"`
	NewLinkURL   string                  `json:"new_link_url"`
	AppliedCount int                     `json:"applied_count"`
	TaskCount    int                     `json:"task_count"`
	Details      []LinkReplacementDetail `json:"details"`
	CreatedBy    string                  `json:"created_by"`
	CreatedAt    string                  `json:"created_at"`
}
