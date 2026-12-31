package models

type MediaAsset struct {
	ID           string `json:"id"`
	Kind         string `json:"kind,omitempty"`
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	SizeBytes    int64  `json:"size_bytes"`
	URL          string `json:"url"`
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
}

type MediaItem struct {
	ID    string     `json:"id"`
	Media MediaAsset `json:"media"`
}

type ContentVariant struct {
	ID       string      `json:"id"`
	Platform string      `json:"platform"`
	Caption  string      `json:"caption"`
	Media    []MediaItem `json:"media"`
}

type ContentComment struct {
	ID        string      `json:"id"`
	ContentID string      `json:"content_id"`
	Body      string      `json:"body"`
	Position  int         `json:"position"`
	Media     []MediaItem `json:"media"`
	Links     []LinkUsage `json:"links"`
}

type Distribution struct {
	ID                     string      `json:"id"`
	ContentID              string      `json:"content_id"`
	VariantID              string      `json:"variant_id"`
	SocialAccountID        string      `json:"social_account_id"`
	Platform               string      `json:"platform"`
	AccountHandle          string      `json:"account_handle"`
	AccountName            string      `json:"account_name"`
	Status                 string      `json:"status"`
	Stage                  string      `json:"stage"`
	QueuePosition          int         `json:"queue_position"`
	PlannedDate            string      `json:"planned_date"`
	CaptionOverride        *string     `json:"caption_override,omitempty"`
	MediaOverridden        bool        `json:"media_overridden"`
	PublicCode             string      `json:"public_code"`
	ContentTitle           string      `json:"content_title,omitempty"`
	ContentCaption         string      `json:"content_caption,omitempty"`
	UpdatedAt              string      `json:"updated_at,omitempty"`
	Media                  []MediaItem `json:"media,omitempty"`
	ReplacesDistributionID string      `json:"replaces_distribution_id,omitempty"`
	TargetGroupNames       []string    `json:"target_group_names,omitempty"`
}

type Content struct {
	ID            string           `json:"id"`
	Title         string           `json:"title"`
	Caption       string           `json:"caption"`
	Notes         string           `json:"notes"`
	Media         []MediaItem      `json:"media"`
	Variants      []ContentVariant `json:"variants"`
	Distributions []Distribution   `json:"distributions"`
	Comments      []ContentComment `json:"comments"`
	PublicCode    string           `json:"public_code"`
	Archived      bool             `json:"archived"`
	CreatedAt     string           `json:"created_at"`
	UpdatedAt     string           `json:"updated_at"`
}

type DashboardData struct {
	Ready           []Distribution   `json:"ready"`
	Scheduled       []Distribution   `json:"scheduled"`
	PendingComments []Comment        `json:"pending_comments"`
	LinksToCheck    []LinkUsage      `json:"links_to_check"`
	OpenModeration  []ModerationCase `json:"open_moderation"`
}

type PostingTarget struct {
	Distribution      Distribution       `json:"distribution"`
	Caption           string             `json:"caption"`
	Media             []MediaItem        `json:"media"`
	Comments          []Comment          `json:"comments"`
	PublicationRecord *PublicationRecord `json:"publication_record,omitempty"`
}

type PostingSession struct {
	ContentID    string          `json:"content_id"`
	ContentTitle string          `json:"content_title"`
	PublicCode   string          `json:"public_code"`
	Targets      []PostingTarget `json:"targets"`
}
