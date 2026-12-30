package models

import "encoding/json"

type ModerationReasonCategory struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Archived bool   `json:"archived"`
}

type ModerationTarget struct {
	ID         string          `json:"id"`
	CaseID     string          `json:"case_id"`
	TargetType string          `json:"target_type"`
	EntityID   string          `json:"entity_id"`
	Snapshot   json.RawMessage `json:"snapshot"`
	CreatedAt  string          `json:"created_at"`
}

type ModerationReplacement struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	Platform      string `json:"platform"`
	AccountHandle string `json:"account_handle"`
	AccountName   string `json:"account_name"`
	PlannedDate   string `json:"planned_date"`
	CreatedAt     string `json:"created_at"`
}

type ModerationCase struct {
	ID                    string                  `json:"id"`
	CaseType              string                  `json:"case_type"`
	Status                string                  `json:"status"`
	ReasonCategoryID      string                  `json:"reason_category_id"`
	ReasonName            string                  `json:"reason_name"`
	Notes                 string                  `json:"notes"`
	DetectedAt            string                  `json:"detected_at"`
	EvidenceURL           string                  `json:"evidence_url"`
	EvidenceNote          string                  `json:"evidence_note"`
	DistributionID        string                  `json:"distribution_id,omitempty"`
	SocialAccountID       string                  `json:"social_account_id,omitempty"`
	ContentID             string                  `json:"content_id,omitempty"`
	ContentTitle          string                  `json:"content_title,omitempty"`
	Platform              string                  `json:"platform,omitempty"`
	AccountHandle         string                  `json:"account_handle,omitempty"`
	AccountName           string                  `json:"account_name,omitempty"`
	Targets               []ModerationTarget      `json:"targets"`
	Replacements          []ModerationReplacement `json:"replacements"`
	CommentReplacements   []Comment               `json:"comment_replacements"`
	AffectedDistributions []Distribution          `json:"affected_distributions,omitempty"`
	HasReplacement        bool                    `json:"has_replacement"`
	ResolvedAt            string                  `json:"resolved_at,omitempty"`
	CreatedAt             string                  `json:"created_at"`
	UpdatedAt             string                  `json:"updated_at"`
}

type DistributionModeration struct {
	OpenCases            []ModerationCase        `json:"open_cases"`
	AffectedCommentIDs   []string                `json:"affected_comment_ids"`
	AffectedLinkUsageIDs []string                `json:"affected_link_usage_ids"`
	Replacements         []ModerationReplacement `json:"replacements"`
}
