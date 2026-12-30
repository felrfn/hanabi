package models

type AccountCategory struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Archived bool   `json:"archived"`
}

type SocialAccount struct {
	ID                      string            `json:"id"`
	ProfileID               string            `json:"profile_id"`
	ProfileName             string            `json:"profile_name,omitempty"`
	Platform                string            `json:"platform"`
	Handle                  string            `json:"handle"`
	DisplayName             string            `json:"display_name"`
	PlatformStatus          string            `json:"platform_status"`
	Archived                bool              `json:"archived"`
	AvatarURL               string            `json:"avatar_url,omitempty"`
	UploadIntervalUnit      string            `json:"upload_interval_unit"`
	UploadIntervalValue     int               `json:"upload_interval_value"`
	Categories              []AccountCategory `json:"categories"`
	CategoriesOverridden    bool              `json:"categories_overridden"`
	HasOverride             bool              `json:"has_override"`
	OverrideLoginMethod     string            `json:"override_login_method,omitempty"`
	OverrideLoginIdentifier string            `json:"override_login_identifier,omitempty"`
}

type AccountProfile struct {
	ID                         string            `json:"id"`
	Name                       string            `json:"name"`
	LoginIdentifier            string            `json:"login_identifier"`
	LoginMethod                string            `json:"login_method"`
	AccountNotes               string            `json:"account_notes"`
	Archived                   bool              `json:"archived"`
	AvatarURL                  string            `json:"avatar_url,omitempty"`
	DefaultUploadIntervalUnit  string            `json:"default_upload_interval_unit"`
	DefaultUploadIntervalValue int               `json:"default_upload_interval_value"`
	Categories                 []AccountCategory `json:"categories"`
	HasPassword                bool              `json:"has_password"`
	HasCredentialNotes         bool              `json:"has_credential_notes"`
	SocialAccounts             []SocialAccount   `json:"social_accounts"`
}

type AccountGroup struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Archived   bool     `json:"archived"`
	AccountIDs []string `json:"account_ids"`
}

type PlatformInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Capability string `json:"capability"`
}

// Internal credential records are never returned by account listing endpoints.
type ProfileCredentials struct {
	LoginMethod               string
	LoginIdentifier           string
	PasswordCiphertext        string
	CredentialNotesCiphertext string
}

type SocialAccountRecord struct {
	ID                         string
	WorkspaceID                string
	ProfileID                  string
	Platform                   string
	Handle                     string
	DisplayName                string
	PlatformStatus             string
	Archived                   bool
	UploadIntervalUnit         string
	UploadIntervalValue        int
	CategoriesOverridden       bool
	OverrideLoginMethod        string
	OverrideLoginIdentifier    string
	OverridePasswordCiphertext string
	OverrideNotesCiphertext    string
}
