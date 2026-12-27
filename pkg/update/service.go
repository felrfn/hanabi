package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/felrfn/hanabi/pkg/sqlite"
)

type Service struct {
	store    *sqlite.Store
	repo     string
	apiBase  string
	client   *http.Client
	interval time.Duration
	now      func() time.Time
}

type Status struct {
	CurrentVersion   string `json:"current_version"`
	LatestVersion    string `json:"latest_version"`
	LatestTag        string `json:"latest_tag"`
	Changelog        string `json:"changelog"`
	ReleaseURL       string `json:"release_url"`
	LastCheckedAt    string `json:"last_checked_at"`
	LastError        string `json:"last_error"`
	DismissedVersion string `json:"dismissed_version"`
	UpdateAvailable  bool   `json:"update_available"`
	Dismissed        bool   `json:"dismissed"`
	AutoCheckEnabled bool   `json:"auto_check_enabled"`
}

func NewService(store *sqlite.Store, repo string) *Service {
	return &Service{
		store: store, repo: strings.TrimSpace(repo), apiBase: "https://api.github.com",
		client: &http.Client{Timeout: 10 * time.Second}, interval: 24 * time.Hour, now: time.Now,
	}
}

func (s *Service) SetAPIBase(base string)             { s.apiBase = strings.TrimRight(base, "/") }
func (s *Service) SetClient(client *http.Client)      { s.client = client }
func (s *Service) SetInterval(interval time.Duration) { s.interval = interval }

var versionPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

func parseVersion(value string) ([3]int, bool) {
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(value))
	if match == nil {
		return [3]int{}, false
	}
	var out [3]int
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(match[i+1])
		if err != nil {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

func newerVersion(latest, current string) bool {
	a, okA := parseVersion(latest)
	b, okB := parseVersion(current)
	if !okA || !okB {
		return false
	}
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func (s *Service) Status(ctx context.Context, workspaceID, currentVersion string) (Status, error) {
	state, err := s.store.GetUpdateState(ctx, workspaceID)
	if err != nil {
		return Status{}, err
	}
	settings, err := s.store.WorkspaceSettings(ctx, workspaceID)
	if err != nil {
		return Status{}, err
	}
	return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
}

func buildStatus(state sqlite.UpdateState, autoCheck bool, currentVersion string) Status {
	latest := state.LatestTag
	if state.LatestVersion != "" {
		latest = state.LatestVersion
	}
	newer := newerVersion(latest, currentVersion)
	hasNotes := strings.TrimSpace(state.Changelog) != ""
	dismissed := state.DismissedVersion != "" &&
		(state.DismissedVersion == latest || state.DismissedVersion == state.LatestTag)
	return Status{
		CurrentVersion: currentVersion, LatestVersion: state.LatestVersion, LatestTag: state.LatestTag,
		Changelog: state.Changelog, ReleaseURL: state.ReleaseURL, LastCheckedAt: state.LastCheckedAt,
		LastError: state.LastError, DismissedVersion: state.DismissedVersion,
		UpdateAvailable: newer && hasNotes && !dismissed, Dismissed: dismissed && newer && hasNotes,
		AutoCheckEnabled: autoCheck,
	}
}

type releaseResponse struct {
	TagName    string `json:"tag_name"`
	Body       string `json:"body"`
	HTMLURL    string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

func (s *Service) Check(ctx context.Context, workspaceID, currentVersion string, manual bool) (Status, error) {
	settings, err := s.store.WorkspaceSettings(ctx, workspaceID)
	if err != nil {
		return Status{}, err
	}
	state, err := s.store.GetUpdateState(ctx, workspaceID)
	if err != nil {
		return Status{}, err
	}
	if !manual && !settings.UpdateCheckEnabled {
		return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
	}
	now := s.now().UTC()
	state.LastCheckedAt = now.Format(time.RFC3339)
	if _, ok := parseVersion(currentVersion); !ok && !manual {
		return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
	}
	if s.repo == "" {
		state.LastError = "update_repo_not_configured"
		_ = s.store.SaveUpdateState(ctx, workspaceID, state, now)
		return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
	}
	url := fmt.Sprintf("%s/repos/%s/releases/latest", s.apiBase, s.repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Status{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Hanabi/"+currentVersion)
	if state.ETag != "" {
		req.Header.Set("If-None-Match", state.ETag)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		state.LastError = "network_error"
		_ = s.store.SaveUpdateState(ctx, workspaceID, state, now)
		return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		state.LastError = ""
		_ = s.store.SaveUpdateState(ctx, workspaceID, state, now)
		return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
	}
	if resp.StatusCode != http.StatusOK {
		state.LastError = fmt.Sprintf("github_status_%d", resp.StatusCode)
		_ = s.store.SaveUpdateState(ctx, workspaceID, state, now)
		return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		state.LastError = "response_read_error"
		_ = s.store.SaveUpdateState(ctx, workspaceID, state, now)
		return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
	}
	var release releaseResponse
	if err := json.Unmarshal(body, &release); err != nil {
		state.LastError = "invalid_release_payload"
		_ = s.store.SaveUpdateState(ctx, workspaceID, state, now)
		return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
	}
	state.LastError = ""
	state.ETag = resp.Header.Get("ETag")
	if !release.Draft && !release.Prerelease {
		state.LatestTag = release.TagName
		if _, ok := parseVersion(release.TagName); ok {
			state.LatestVersion = release.TagName
		} else {
			state.LatestVersion = ""
		}
		state.Changelog = release.Body
		state.ReleaseURL = release.HTMLURL
	}
	if err := s.store.SaveUpdateState(ctx, workspaceID, state, now); err != nil {
		return Status{}, err
	}
	return buildStatus(state, settings.UpdateCheckEnabled, currentVersion), nil
}

func (s *Service) Dismiss(ctx context.Context, workspaceID, version string) (Status, error) {
	state, err := s.store.GetUpdateState(ctx, workspaceID)
	if err != nil {
		return Status{}, err
	}
	if strings.TrimSpace(version) == "" {
		version = state.LatestVersion
	}
	if version == "" {
		version = state.LatestTag
	}
	if err := s.store.DismissUpdate(ctx, workspaceID, version, s.now()); err != nil {
		return Status{}, err
	}
	state.DismissedVersion = version
	settings, err := s.store.WorkspaceSettings(ctx, workspaceID)
	if err != nil {
		return Status{}, err
	}
	return buildStatus(state, settings.UpdateCheckEnabled, ""), nil
}

func (s *Service) SetAutoCheck(ctx context.Context, workspaceID string, enabled bool) error {
	return s.store.SetUpdateCheckEnabled(ctx, workspaceID, enabled, s.now())
}

func (s *Service) Run(ctx context.Context, workspaceID, currentVersion string) {
	if _, ok := parseVersion(currentVersion); !ok || s.repo == "" {
		return
	}
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	_, _ = s.Check(ctx, workspaceID, currentVersion, false)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = s.Check(ctx, workspaceID, currentVersion, false)
		}
	}
}
