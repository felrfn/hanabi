package models

type Admin struct {
	ID           string `db:"id"`
	WorkspaceID  string `db:"workspace_id"`
	Username     string `db:"username"`
	PasswordHash string `db:"password_hash"`
}

type Workspace struct {
	ID   string
	Name string
}

type WorkspaceSettings struct {
	WorkspaceID            string
	MediaRoot              string
	CredentialKeyFile      string
	MaxUploadBytes         int64
	AllowedMIMETypes       string
	UploadIntervalUnit     string
	UploadIntervalValue    int
	UpdateCheckEnabled     bool
	UpdateDismissedVersion string
}
