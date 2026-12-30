package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/felrfn/hanabi/internal/api"
	"github.com/felrfn/hanabi/internal/config"
	"github.com/felrfn/hanabi/internal/web"
	"github.com/felrfn/hanabi/pkg/accounts"
	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/backup"
	"github.com/felrfn/hanabi/pkg/content"
	"github.com/felrfn/hanabi/pkg/credentials"
	"github.com/felrfn/hanabi/pkg/media"
	"github.com/felrfn/hanabi/pkg/moderation"
	"github.com/felrfn/hanabi/pkg/publishing"
	"github.com/felrfn/hanabi/pkg/setup"
	"github.com/felrfn/hanabi/pkg/sqlite"
	"github.com/felrfn/hanabi/pkg/update"
)

func TestSetupLoginSettingsAndBackup(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		ListenAddr:        "127.0.0.1:0",
		DataDir:           filepath.Join(dir, "data"),
		ConfigDir:         filepath.Join(dir, "config"),
		DatabasePath:      filepath.Join(dir, "data", "hanabi.db"),
		MediaRoot:         filepath.Join(dir, "data", "media"),
		CredentialKeyFile: filepath.Join(dir, "config", "credential.key"),
	}
	for _, d := range []string{cfg.DataDir, cfg.ConfigDir, cfg.MediaRoot} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	setupSvc := setup.NewService(store, "setup-secret")
	authSvc := auth.NewService(store)
	sessions := auth.NewSessionManager(bytes.Repeat([]byte("s"), 32), false)
	vault := credentials.NewVault(cfg.CredentialKeyFile)
	server := httptest.NewServer(api.NewServer(cfg, store, setupSvc, authSvc, accounts.NewService(store, vault), content.NewService(store), media.NewService(store), moderation.NewService(store), publishing.NewService(store), update.NewService(store, ""), vault, sessions, web.New(), "test").Router())
	defer server.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	doJSON := func(method, path string, body any, csrf string) (int, map[string]any, *http.Response) {
		t.Helper()
		var reader io.Reader
		if body != nil {
			payload, _ := json.Marshal(body)
			reader = bytes.NewReader(payload)
		}
		req, _ := http.NewRequest(method, server.URL+path, reader)
		req.Header.Set("Content-Type", "application/json")
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		var decoded map[string]any
		_ = json.Unmarshal(data, &decoded)
		return resp.StatusCode, decoded, resp
	}

	status, body, _ := doJSON("GET", "/api/v1/setup/status", nil, "")
	if status != 200 || body["configured"] != false {
		t.Fatalf("setup status: %d %v", status, body)
	}

	status, _, _ = doJSON("POST", "/api/v1/setup", map[string]any{
		"token": "wrong", "workspace_name": "WS", "username": "admin", "password": "password123",
	}, "")
	if status != http.StatusForbidden {
		t.Fatalf("invalid token status = %d", status)
	}
	status, body, _ = doJSON("POST", "/api/v1/setup", map[string]any{
		"token": "setup-secret", "workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": cfg.MediaRoot, "credential_key_file": cfg.CredentialKeyFile,
	}, "")
	if status != http.StatusCreated {
		t.Fatalf("setup status: %d %v", status, body)
	}
	if body["credential_key"] == "" {
		t.Fatal("setup must return the master key once")
	}
	info, err := os.Stat(cfg.CredentialKeyFile)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("key file permission: %v %v", info, err)
	}
	status, _, _ = doJSON("POST", "/api/v1/setup", map[string]any{
		"token": "setup-secret", "workspace_name": "WS", "username": "admin2", "password": "password123",
	}, "")
	if status != http.StatusConflict {
		t.Fatalf("second setup status = %d", status)
	}

	badCookieReq, _ := http.NewRequest("GET", server.URL+"/api/v1/auth/session", nil)
	badCookieReq.Header.Set("Cookie", "hanabi_session=invalid-cookie-value")
	badCookieResp, err := http.DefaultClient.Do(badCookieReq)
	if err != nil {
		t.Fatal(err)
	}
	var badCookieBody map[string]any
	_ = json.NewDecoder(badCookieResp.Body).Decode(&badCookieBody)
	_ = badCookieResp.Body.Close()
	if badCookieResp.StatusCode != 200 || badCookieBody["authenticated"] != false ||
		len(badCookieResp.Cookies()) == 0 || badCookieResp.Cookies()[0].Name != "hanabi_session" {
		t.Fatalf("invalid session cookie recovery: %d %v cookies=%v", badCookieResp.StatusCode, badCookieBody, badCookieResp.Cookies())
	}

	status, body, _ = doJSON("GET", "/api/v1/auth/session", nil, "")
	if status != 200 || body["authenticated"] != false {
		t.Fatalf("initial session: %d %v", status, body)
	}
	preCSRF := body["csrf_token"].(string)
	status, _, _ = doJSON("POST", "/api/v1/auth/login", map[string]any{"username": "admin", "password": "wrong"}, preCSRF)
	if status != http.StatusUnauthorized {
		t.Fatalf("wrong login status = %d", status)
	}
	status, body, _ = doJSON("POST", "/api/v1/auth/login", map[string]any{"username": "admin", "password": "password123"}, preCSRF)
	if status != 200 || body["authenticated"] != true {
		t.Fatalf("login: %d %v", status, body)
	}
	csrf := body["csrf_token"].(string)

	status, body, _ = doJSON("GET", "/api/v1/settings", nil, "")
	if status != 200 {
		t.Fatalf("settings: %d %v", status, body)
	}
	workspace := body["workspace"].(map[string]any)
	if workspace["name"] != "WS" {
		t.Fatalf("workspace name = %v", workspace["name"])
	}

	status, _, _ = doJSON("PATCH", "/api/v1/settings", map[string]any{"workspace_name": "Renamed"}, "")
	if status != http.StatusForbidden {
		t.Fatalf("missing CSRF status = %d", status)
	}
	status, body, _ = doJSON("PATCH", "/api/v1/settings", map[string]any{"workspace_name": "Renamed", "username": "owner"}, csrf)
	if status != 200 || body["saved"] != true {
		t.Fatalf("patch settings: %d %v", status, body)
	}

	status, body, _ = doJSON("GET", "/api/v1/platforms", nil, "")
	if status != 200 {
		t.Fatalf("platforms: %d %v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/categories", map[string]any{"name": "Promo"}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create category: %d %v", status, body)
	}
	categoryID := body["category"].(map[string]any)["id"].(string)

	status, body, _ = doJSON("POST", "/api/v1/accounts", map[string]any{
		"name": "Main Profile", "login_identifier": "main@example.com", "login_method": "password",
		"password": "defaultpass", "credential_notes": "secret note", "account_notes": "plain note",
		"platforms": []string{"x", "threads"}, "category_ids": []string{categoryID},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create profile: %d %v", status, body)
	}
	profile := body["profile"].(map[string]any)
	profileID := profile["id"].(string)
	socials := profile["social_accounts"].([]any)
	if len(socials) != 2 {
		t.Fatalf("social account count = %d", len(socials))
	}
	accountID := socials[0].(map[string]any)["id"].(string)

	var passwordCipher string
	if err := store.Read.GetContext(context.Background(), &passwordCipher, `SELECT password_ciphertext FROM account_profiles WHERE id = ?`, profileID); err != nil {
		t.Fatal(err)
	}
	if passwordCipher == "" || strings.Contains(passwordCipher, "defaultpass") || !strings.HasPrefix(passwordCipher, "v1.") {
		t.Fatalf("password not encrypted correctly: %q", passwordCipher)
	}

	status, body, _ = doJSON("GET", "/api/v1/moderation/categories", nil, "")
	if status != http.StatusOK || len(body["categories"].([]any)) < 8 {
		t.Fatalf("moderation categories: %d %v", status, body)
	}
	moderationReasonID := body["categories"].([]any)[0].(map[string]any)["id"].(string)
	status, body, _ = doJSON("POST", "/api/v1/moderation/categories", map[string]any{"name": "custom reason"}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create moderation category: %d %v", status, body)
	}
	customReasonID := body["category"].(map[string]any)["id"].(string)
	status, body, _ = doJSON("PATCH", "/api/v1/moderation/categories/"+customReasonID, map[string]any{
		"name": "custom reason renamed", "archived": true,
	}, csrf)
	if status != 200 {
		t.Fatalf("update moderation category: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/moderation/categories", nil, "")
	foundArchivedReason := false
	for _, raw := range body["categories"].([]any) {
		category := raw.(map[string]any)
		if category["id"] == customReasonID && category["name"] == "custom reason renamed" && category["archived"] == true {
			foundArchivedReason = true
		}
	}
	if !foundArchivedReason {
		t.Fatalf("archived moderation category missing: %v", body)
	}
	status, body, _ = doJSON("PATCH", "/api/v1/social-accounts/"+accountID, map[string]any{
		"handle": "@main", "display_name": "Main", "platform_status": "restricted",
		"moderation_reason_category_id": moderationReasonID, "moderation_notes": "review",
		"upload_interval_unit": "days", "upload_interval_value": 3, "category_ids": []string{categoryID},
	}, csrf)
	if status != 200 {
		t.Fatalf("patch social account: %d %v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/groups", map[string]any{
		"name": "Core Group", "account_ids": []string{accountID},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create group: %d %v", status, body)
	}
	groupID := body["group"].(map[string]any)["id"].(string)
	status, body, _ = doJSON("PATCH", "/api/v1/groups/"+groupID, map[string]any{
		"name": "Core Group Updated", "archived": false, "account_ids": []string{accountID},
	}, csrf)
	if status != 200 {
		t.Fatalf("update group: %d %v", status, body)
	}

	status, body, _ = doJSON("PUT", "/api/v1/social-accounts/"+accountID+"/credentials", map[string]any{
		"login_method": "password", "login_identifier": "override@example.com", "password": "overridepass",
	}, csrf)
	if status != 200 {
		t.Fatalf("set override: %d %v", status, body)
	}
	status, body, _ = doJSON("PATCH", "/api/v1/accounts/"+profileID, map[string]any{
		"name": "Main Profile", "login_identifier": "main@example.com", "login_method": "password",
		"password": "changeddefault", "account_notes": "plain note", "platforms": []string{}, "archived": false,
	}, csrf)
	if status != 200 {
		t.Fatalf("update profile password: %d %v", status, body)
	}

	status, body, _ = doJSON("POST", "/api/v1/social-accounts/"+accountID+"/credentials/reveal", map[string]any{"action": "view"}, csrf)
	if status != http.StatusForbidden || body["error"].(map[string]any)["code"] != "credential_locked" {
		t.Fatalf("locked reveal: %d %v", status, body)
	}
	status, _, _ = doJSON("POST", "/api/v1/credentials/unlock", map[string]any{"password": "wrong"}, csrf)
	if status != http.StatusBadRequest {
		t.Fatalf("wrong unlock status = %d", status)
	}
	status, body, _ = doJSON("POST", "/api/v1/credentials/unlock", map[string]any{"password": "password123"}, csrf)
	if status != 200 || body["unlocked"] != true {
		t.Fatalf("unlock: %d %v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/social-accounts/"+accountID+"/credentials/reveal", map[string]any{"action": "copy"}, csrf)
	if status != 200 || body["password"] != "overridepass" {
		t.Fatalf("override reveal: %d %v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/accounts/"+profileID+"/credentials/reveal", map[string]any{"action": "view"}, csrf)
	if status != 200 || body["password"] != "changeddefault" {
		t.Fatalf("profile reveal: %d %v", status, body)
	}
	status, _, _ = doJSON("DELETE", "/api/v1/social-accounts/"+accountID+"/credentials", nil, csrf)
	if status != 200 {
		t.Fatalf("clear override status = %d", status)
	}
	status, body, _ = doJSON("POST", "/api/v1/social-accounts/"+accountID+"/credentials/reveal", map[string]any{"action": "view"}, csrf)
	if status != 200 || body["password"] != "changeddefault" {
		t.Fatalf("fallback reveal: %d %v", status, body)
	}
	status, _, _ = doJSON("POST", "/api/v1/credentials/lock", map[string]any{}, csrf)
	if status != 200 {
		t.Fatalf("lock status = %d", status)
	}
	status, _, _ = doJSON("POST", "/api/v1/social-accounts/"+accountID+"/credentials/reveal", map[string]any{"action": "view"}, csrf)
	if status != http.StatusForbidden {
		t.Fatalf("locked after lock status = %d", status)
	}
	var leaked int
	if err := store.Read.GetContext(context.Background(), &leaked, `SELECT COUNT(*) FROM activity_logs WHERE metadata LIKE '%overridepass%' OR metadata LIKE '%changeddefault%'`); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Fatal("plaintext secret leaked into activity log")
	}

	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
	var uploadBody bytes.Buffer
	writer := multipart.NewWriter(&uploadBody)
	part, err := writer.CreateFormFile("file", "sample.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(png); err != nil {
		t.Fatal(err)
	}
	_ = writer.Close()
	uploadReq, _ := http.NewRequest("POST", server.URL+"/api/v1/media", &uploadBody)
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())
	uploadReq.Header.Set("X-CSRF-Token", csrf)
	uploadResp, err := client.Do(uploadReq)
	if err != nil {
		t.Fatal(err)
	}
	var uploadDecoded map[string]any
	_ = json.NewDecoder(uploadResp.Body).Decode(&uploadDecoded)
	_ = uploadResp.Body.Close()
	if uploadResp.StatusCode != http.StatusCreated {
		t.Fatalf("upload media: %d %v", uploadResp.StatusCode, uploadDecoded)
	}
	mediaID := uploadDecoded["media"].(map[string]any)["id"].(string)
	mediaResp, err := client.Get(server.URL + "/api/v1/media/" + mediaID)
	if err != nil {
		t.Fatal(err)
	}
	if mediaResp.StatusCode != 200 || mediaResp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("serve media: %d %s", mediaResp.StatusCode, mediaResp.Header.Get("Content-Type"))
	}
	_ = mediaResp.Body.Close()

	status, body, _ = doJSON("POST", "/api/v1/contents", map[string]any{
		"title": "Launch", "caption": "first caption", "notes": "source notes", "media_ids": []string{mediaID},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create content: %d %v", status, body)
	}
	contentObj := body["content"].(map[string]any)
	contentID := contentObj["id"].(string)
	contentCode := contentObj["public_code"].(string)
	if len(contentCode) != 11 || contentCode[5] != '-' {
		t.Fatalf("unexpected content public code: %q", contentCode)
	}
	status, body, _ = doJSON("POST", "/api/v1/contents/"+contentID+"/targets", map[string]any{
		"group_ids": []string{groupID}, "account_ids": []string{}, "timezone": "Asia/Jakarta",
	}, csrf)
	if status != 200 || body["added"].(float64) != 1 {
		t.Fatalf("add targets: %d %v", status, body)
	}
	contentObj = body["content"].(map[string]any)
	distributions := contentObj["distributions"].([]any)
	if len(distributions) != 1 {
		t.Fatalf("distribution count = %d", len(distributions))
	}
	firstDist := distributions[0].(map[string]any)
	firstDistID := firstDist["id"].(string)
	firstDistCode := firstDist["public_code"].(string)
	firstDate := firstDist["planned_date"].(string)
	jakarta := time.FixedZone("Asia/Jakarta", 7*60*60)
	expectedDate := time.Now().In(jakarta).AddDate(0, 0, 3).Format("2006-01-02")
	if firstDate != expectedDate {
		t.Fatalf("first planned date = %q, want %q", firstDate, expectedDate)
	}
	variants := contentObj["variants"].([]any)
	if len(variants) != 1 {
		t.Fatalf("auto variant count = %d", len(variants))
	}
	variantID := variants[0].(map[string]any)["id"].(string)

	status, body, _ = doJSON("POST", "/api/v1/contents", map[string]any{
		"title": "Launch 2", "caption": "second caption", "media_ids": []string{},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create second content: %d %v", status, body)
	}
	secondID := body["content"].(map[string]any)["id"].(string)
	status, body, _ = doJSON("POST", "/api/v1/contents/"+secondID+"/targets", map[string]any{
		"account_ids": []string{accountID}, "timezone": "Asia/Jakarta",
	}, csrf)
	if status != 200 || body["added"].(float64) != 1 {
		t.Fatalf("add second target: %d %v", status, body)
	}
	secondDist := body["content"].(map[string]any)["distributions"].([]any)[0].(map[string]any)
	secondIDDist := secondDist["id"].(string)
	expectedSecond := time.Now().In(jakarta).AddDate(0, 0, 6).Format("2006-01-02")
	if secondDist["planned_date"].(string) != expectedSecond {
		t.Fatalf("second planned date = %v, want %q", secondDist["planned_date"], expectedSecond)
	}
	if secondDist["queue_position"].(float64) != 2 {
		t.Fatalf("second queue position = %v", secondDist["queue_position"])
	}

	status, body, _ = doJSON("GET", "/api/v1/social-accounts/"+accountID+"/queue", nil, "")
	if status != 200 || len(body["queue"].([]any)) != 2 {
		t.Fatalf("queue: %d %v", status, body)
	}
	status, body, _ = doJSON("PUT", "/api/v1/social-accounts/"+accountID+"/queue", map[string]any{
		"distribution_ids": []string{secondIDDist, firstDistID},
	}, csrf)
	if status != 200 {
		t.Fatalf("reorder queue: %d %v", status, body)
	}
	queue := body["queue"].([]any)
	if queue[0].(map[string]any)["id"] != secondIDDist {
		t.Fatalf("queue order not updated: %v", queue)
	}
	status, body, _ = doJSON("POST", "/api/v1/contents", map[string]any{
		"title": "Launch 3", "caption": "third caption", "media_ids": []string{},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create third content: %d %v", status, body)
	}
	thirdID := body["content"].(map[string]any)["id"].(string)
	status, body, _ = doJSON("POST", "/api/v1/contents/"+thirdID+"/targets", map[string]any{
		"account_ids": []string{accountID}, "timezone": "Asia/Jakarta",
	}, csrf)
	if status != 200 || body["added"].(float64) != 1 {
		t.Fatalf("add third target: %d %v", status, body)
	}
	thirdDist := body["content"].(map[string]any)["distributions"].([]any)[0].(map[string]any)
	if thirdDist["planned_date"].(string) != expectedSecond {
		t.Fatalf("third planned date = %v, want %q based on last queued item", thirdDist["planned_date"], expectedSecond)
	}
	if thirdDist["queue_position"].(float64) != 3 {
		t.Fatalf("third queue position = %v", thirdDist["queue_position"])
	}

	status, body, _ = doJSON("PATCH", "/api/v1/distributions/"+firstDistID, map[string]any{
		"planned_date": "2027-01-15",
	}, csrf)
	if status != 200 || body["distribution"].(map[string]any)["planned_date"] != "2027-01-15" {
		t.Fatalf("update planned date: %d %v", status, body)
	}
	status, body, _ = doJSON("PATCH", "/api/v1/distributions/"+firstDistID, map[string]any{
		"clear_planned_date": true,
	}, csrf)
	if status != 200 || body["distribution"].(map[string]any)["planned_date"] != "" {
		t.Fatalf("clear planned date: %d %v", status, body)
	}

	status, body, _ = doJSON("GET", "/api/v1/dashboard?timezone=Asia%2FJakarta", nil, "")
	if status != 200 || len(body["scheduled"].([]any)) < 1 {
		t.Fatalf("dashboard: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/dashboard?timezone=Invalid%2FZone", nil, "")
	if status != http.StatusBadRequest {
		t.Fatalf("invalid timezone status = %d body=%v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/calendar?timezone=Invalid%2FZone", nil, "")
	if status != http.StatusBadRequest {
		t.Fatalf("invalid calendar timezone status = %d body=%v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/contents/"+contentID+"/targets", map[string]any{
		"account_ids": []string{accountID}, "timezone": "Invalid/Zone",
	}, csrf)
	if status != http.StatusBadRequest {
		t.Fatalf("invalid target timezone status = %d body=%v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/calendar?month="+expectedSecond[:7]+"&timezone=Asia%2FJakarta", nil, "")
	if status != 200 || len(body["items"].([]any)) < 1 {
		t.Fatalf("calendar: %d %v", status, body)
	}

	status, body, _ = doJSON("PATCH", "/api/v1/contents/"+contentID, map[string]any{
		"title": "Launch Updated", "caption": "new caption", "media_ids": []string{mediaID},
	}, csrf)
	if status != 200 {
		t.Fatalf("update content: %d %v", status, body)
	}
	variants = body["content"].(map[string]any)["variants"].([]any)
	if variants[0].(map[string]any)["caption"] != "new caption" {
		t.Fatalf("source caption did not overwrite variant: %v", variants[0])
	}
	status, body, _ = doJSON("PATCH", "/api/v1/variants/"+variantID, map[string]any{
		"caption": "variant custom",
	}, csrf)
	if status != 200 || body["content"].(map[string]any)["variants"].([]any)[0].(map[string]any)["caption"] != "variant custom" {
		t.Fatalf("update variant: %d %v", status, body)
	}
	status, body, _ = doJSON("PATCH", "/api/v1/contents/"+contentID, map[string]any{
		"title": "Launch Final",
	}, csrf)
	if status != 200 || body["content"].(map[string]any)["variants"].([]any)[0].(map[string]any)["caption"] != "variant custom" {
		t.Fatalf("title-only update overwrote variant: %d %v", status, body)
	}

	status, body, _ = doJSON("POST", "/api/v1/links", map[string]any{
		"name": "Product page", "url": "https://example.com/product", "notes": "public link",
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create link: %d %v", status, body)
	}
	linkID := body["link"].(map[string]any)["id"].(string)
	status, _, _ = doJSON("POST", "/api/v1/links", map[string]any{
		"name": "Bad link", "url": "javascript:alert(1)",
	}, csrf)
	if status != http.StatusBadRequest {
		t.Fatalf("invalid link URL status = %d", status)
	}
	status, body, _ = doJSON("POST", "/api/v1/distributions/"+firstDistID+"/comments", map[string]any{
		"body": "Check the product page", "link_ids": []string{linkID},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create comment: %d %v", status, body)
	}
	comment := body["comment"].(map[string]any)
	commentID := comment["id"].(string)
	usageID := comment["links"].([]any)[0].(map[string]any)["id"].(string)
	status, body, _ = doJSON("PATCH", "/api/v1/comments/"+commentID, map[string]any{
		"body": "Check the product page", "status": "done", "link_ids": []string{linkID},
	}, csrf)
	if status != 200 || body["comment"].(map[string]any)["status"] != "done" {
		t.Fatalf("update comment: %d %v", status, body)
	}
	status, _, _ = doJSON("PATCH", "/api/v1/link-usages/"+usageID, map[string]any{"status": "posted"}, csrf)
	if status != 200 {
		t.Fatalf("update link usage status = %d", status)
	}
	status, body, _ = doJSON("DELETE", "/api/v1/links/"+linkID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "archived" {
		t.Fatalf("delete used link should archive: %d %v", status, body)
	}

	publicResp, err := client.Get(server.URL + "/api/public/v1/refs/" + firstDistCode)
	if err != nil {
		t.Fatal(err)
	}
	if publicResp.StatusCode != http.StatusNotFound {
		t.Fatalf("queued public ref status = %d", publicResp.StatusCode)
	}
	_ = publicResp.Body.Close()

	status, body, _ = doJSON("POST", "/api/v1/distributions/"+firstDistID+"/publish", map[string]any{
		"url": "https://social.example/post/1", "note": "posted manually",
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("publish distribution: %d %v", status, body)
	}
	record := body["publication_record"].(map[string]any)
	if record["snapshot_caption"] != "variant custom" || len(record["snapshot_media"].([]any)) != 1 {
		t.Fatalf("publication snapshot: %v", record)
	}
	status, body, _ = doJSON("POST", "/api/v1/distributions/"+firstDistID+"/publish", map[string]any{}, csrf)
	if status != http.StatusBadRequest || body["error"].(map[string]any)["code"] != "already_published" {
		t.Fatalf("second publish: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/distributions/"+firstDistID, nil, "")
	if status != 200 || body["publication_record"] == nil || len(body["comments"].([]any)) != 1 {
		t.Fatalf("distribution detail: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/history/publications", nil, "")
	if status != 200 || len(body["items"].([]any)) != 1 {
		t.Fatalf("publication history: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/history/activity", nil, "")
	if status != 200 || len(body["items"].([]any)) == 0 {
		t.Fatalf("activity history: %d %v", status, body)
	}

	// Moderation and replacement workflow.
	mediaItemID := record["snapshot_media"].([]any)[0].(map[string]any)["id"].(string)
	status, body, _ = doJSON("PATCH", "/api/v1/social-accounts/"+accountID, map[string]any{
		"platform_status": "active",
	}, csrf)
	if status != 200 {
		t.Fatalf("activate account: %d %v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/moderation/cases", map[string]any{
		"case_type": "post_takedown", "distribution_id": firstDistID,
		"reason_category_id": moderationReasonID, "notes": "media takedown",
		"targets": []map[string]any{{"target_type": "media", "entity_id": mediaItemID}},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create moderation case: %d %v", status, body)
	}
	moderationCase := body["case"].(map[string]any)
	moderationCaseID := moderationCase["id"].(string)
	if moderationCase["status"] != "open" || len(moderationCase["targets"].([]any)) != 1 {
		t.Fatalf("moderation case detail: %v", moderationCase)
	}
	status, body, _ = doJSON("GET", "/api/v1/distributions/"+firstDistID, nil, "")
	if status != 200 || len(body["moderation"].(map[string]any)["open_cases"].([]any)) != 1 {
		t.Fatalf("distribution moderation: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/moderation/replacements/preview?case_id="+moderationCaseID+"&distribution_id="+firstDistID, nil, "")
	if status != 200 {
		t.Fatalf("replacement preview: %d %v", status, body)
	}
	preview := body["preview"].(map[string]any)
	if preview["clean_caption"] != "variant custom" || len(preview["clean_media"].([]any)) != 0 || len(preview["comments"].([]any)) != 1 {
		t.Fatalf("replacement preview payload: %v", preview)
	}
	status, body, _ = doJSON("POST", "/api/v1/moderation/cases/"+moderationCaseID+"/replacements", map[string]any{
		"source_distribution_id": firstDistID, "social_account_id": accountID,
		"caption": "Replacement caption", "media_ids": []string{},
		"planned_date": "2027-02-01", "queue": true,
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create replacement: %d %v", status, body)
	}
	replacement := body["distribution"].(map[string]any)
	replacementID := replacement["id"].(string)
	if replacement["replaces_distribution_id"] != firstDistID || replacement["status"] != "queued" || replacement["caption_override"] != "Replacement caption" || replacement["media_overridden"] != true {
		t.Fatalf("replacement distribution: %v", replacement)
	}
	status, body, _ = doJSON("GET", "/api/v1/distributions/"+replacementID, nil, "")
	if status != 200 || len(body["comments"].([]any)) != 1 {
		t.Fatalf("replacement detail: %d %v", status, body)
	}
	replacementComment := body["comments"].([]any)[0].(map[string]any)
	if replacementComment["status"] != "pending" || replacementComment["id"] == commentID || len(replacementComment["links"].([]any)) != 1 {
		t.Fatalf("replacement comment copy: %v", replacementComment)
	}
	status, body, _ = doJSON("GET", "/api/v1/moderation/cases/"+moderationCaseID, nil, "")
	if status != 200 || len(body["case"].(map[string]any)["replacements"].([]any)) != 1 {
		t.Fatalf("case replacements: %d %v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/distributions/"+replacementID+"/publish", map[string]any{
		"url": "https://social.example/replacement",
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("publish replacement: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/moderation/cases/"+moderationCaseID, nil, "")
	if status != 200 || body["case"].(map[string]any)["status"] != "resolved" {
		t.Fatalf("case auto resolve distribution: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/distributions/"+firstDistID, nil, "")
	originalRecord := body["publication_record"].(map[string]any)
	if status != 200 || body["distribution"].(map[string]any)["status"] != "published" || originalRecord["url"] != "https://social.example/post/1" {
		t.Fatalf("original publication preserved: %d %v", status, body)
	}

	status, body, _ = doJSON("POST", "/api/v1/moderation/cases", map[string]any{
		"case_type": "comment_deleted", "distribution_id": firstDistID,
		"reason_category_id": moderationReasonID, "notes": "comment removed",
		"targets": []map[string]any{{"target_type": "comment", "entity_id": commentID}},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create comment moderation case: %d %v", status, body)
	}
	commentCaseID := body["case"].(map[string]any)["id"].(string)
	status, body, _ = doJSON("GET", "/api/v1/moderation/cases/"+commentCaseID+"/comment-replacement-preview?comment_id="+commentID, nil, "")
	if status != 200 || body["preview"].(map[string]any)["targeted"] != true {
		t.Fatalf("comment replacement preview: %d %v", status, body)
	}
	status, body, _ = doJSON("POST", "/api/v1/distributions/"+firstDistID+"/comments", map[string]any{
		"body": "Replacement comment", "link_ids": []string{linkID}, "replaces_comment_id": commentID,
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create replacement comment: %d %v", status, body)
	}
	replacementCommentID := body["comment"].(map[string]any)["id"].(string)
	if body["comment"].(map[string]any)["replaces_comment_id"] != commentID {
		t.Fatalf("replacement comment relation: %v", body["comment"])
	}
	status, body, _ = doJSON("GET", "/api/v1/moderation/cases/"+commentCaseID, nil, "")
	if status != 200 || body["case"].(map[string]any)["status"] != "open" {
		t.Fatalf("comment case should remain open before done: %d %v", status, body)
	}
	status, body, _ = doJSON("PATCH", "/api/v1/comments/"+replacementCommentID, map[string]any{"status": "done"}, csrf)
	if status != 200 {
		t.Fatalf("mark replacement comment done: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/moderation/cases/"+commentCaseID, nil, "")
	if status != 200 || body["case"].(map[string]any)["status"] != "resolved" {
		t.Fatalf("comment case auto resolve: %d %v", status, body)
	}

	status, body, _ = doJSON("PATCH", "/api/v1/social-accounts/"+accountID, map[string]any{
		"platform_status": "banned",
	}, csrf)
	if status != http.StatusBadRequest {
		t.Fatalf("banned without moderation details: %d %v", status, body)
	}
	status, body, _ = doJSON("PATCH", "/api/v1/social-accounts/"+accountID, map[string]any{
		"platform_status": "banned", "moderation_reason_category_id": moderationReasonID,
		"moderation_notes": "account banned by platform",
	}, csrf)
	if status != 200 {
		t.Fatalf("ban account with moderation details: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/moderation/cases?case_type=account_banned&account_id="+accountID, nil, "")
	if status != 200 || len(body["cases"].([]any)) != 1 {
		t.Fatalf("account banned case: %d %v", status, body)
	}
	bannedCase := body["cases"].([]any)[0].(map[string]any)
	if len(bannedCase["targets"].([]any)) != 1 || len(bannedCase["affected_distributions"].([]any)) < 2 {
		t.Fatalf("account banned affected distributions: %v", bannedCase)
	}
	status, body, _ = doJSON("GET", "/api/v1/distributions/"+firstDistID, nil, "")
	if status != 200 || len(body["moderation"].(map[string]any)["open_cases"].([]any)) < 1 {
		t.Fatalf("distribution affected by banned account: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/moderation/cases?case_type=account_restricted&account_id="+accountID, nil, "")
	if status != 200 || len(body["cases"].([]any)) != 1 {
		t.Fatalf("restricted account case: %d %v", status, body)
	}
	restrictedCaseID := body["cases"].([]any)[0].(map[string]any)["id"].(string)
	status, body, _ = doJSON("POST", "/api/v1/moderation/cases/"+restrictedCaseID+"/distributions", map[string]any{
		"distribution_id": firstDistID,
	}, csrf)
	if status != 200 || len(body["case"].(map[string]any)["affected_distributions"].([]any)) != 1 {
		t.Fatalf("link restricted case distribution: %d %v", status, body)
	}

	normalized := strings.ToUpper(strings.ReplaceAll(firstDistCode, "-", ""))
	publicResp, err = client.Get(server.URL + "/api/public/v1/refs/" + normalized)
	if err != nil {
		t.Fatal(err)
	}
	var publicBody map[string]any
	_ = json.NewDecoder(publicResp.Body).Decode(&publicBody)
	_ = publicResp.Body.Close()
	if publicResp.StatusCode != 200 || publicBody["type"] != "distribution" || publicBody["title"] != "Launch Final" {
		t.Fatalf("public ref: %d %v", publicResp.StatusCode, publicBody)
	}
	links := publicBody["links"].([]any)
	if len(links) != 1 || links[0].(map[string]any)["url"] != "https://example.com/product" {
		t.Fatalf("public links: %v", links)
	}
	publicResp, err = client.Get(server.URL + "/api/public/v1/refs/" + contentCode)
	if err != nil {
		t.Fatal(err)
	}
	_ = json.NewDecoder(publicResp.Body).Decode(&publicBody)
	_ = publicResp.Body.Close()
	if publicResp.StatusCode != 200 || len(publicBody["links"].([]any)) != 1 {
		t.Fatalf("content public ref status = %d body=%v", publicResp.StatusCode, publicBody)
	}

	status, _, _ = doJSON("POST", "/api/v1/settings/password", map[string]any{
		"current_password": "password123", "new_password": "newpassword123",
	}, csrf)
	if status != 200 {
		t.Fatalf("change password status = %d", status)
	}

	resp, err := client.Get(server.URL + "/api/v1/database/backup")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("backup status = %d", resp.StatusCode)
	}
	snapshot := filepath.Join(t.TempDir(), "download.db")
	file, err := os.Create(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(file, resp.Body); err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	if err := backup.Validate(snapshot); err != nil {
		t.Fatalf("downloaded backup invalid: %v", err)
	}
	if !strings.Contains(resp.Header.Get("Content-Disposition"), "hanabi-backup-") {
		t.Fatalf("content disposition = %q", resp.Header.Get("Content-Disposition"))
	}

	// Delete falls back to archive when references still exist.
	status, body, _ = doJSON("DELETE", "/api/v1/moderation/categories/"+customReasonID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "deleted" {
		t.Fatalf("delete unreferenced moderation category: %d %v", status, body)
	}
	status, body, _ = doJSON("DELETE", "/api/v1/moderation/categories/"+moderationReasonID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "archived" {
		t.Fatalf("delete referenced moderation category: %d %v", status, body)
	}

	status, body, _ = doJSON("POST", "/api/v1/categories", map[string]any{"name": "Temporary"}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create temporary category: %d %v", status, body)
	}
	tempCategoryID := body["category"].(map[string]any)["id"].(string)
	status, body, _ = doJSON("DELETE", "/api/v1/categories/"+tempCategoryID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "deleted" {
		t.Fatalf("delete unreferenced category: %d %v", status, body)
	}
	status, body, _ = doJSON("DELETE", "/api/v1/categories/"+categoryID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "archived" {
		t.Fatalf("delete referenced category: %d %v", status, body)
	}
	status, body, _ = doJSON("DELETE", "/api/v1/groups/"+groupID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "deleted" {
		t.Fatalf("delete group: %d %v", status, body)
	}
	status, body, _ = doJSON("DELETE", "/api/v1/comments/"+commentID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "archived" {
		t.Fatalf("delete referenced comment: %d %v", status, body)
	}
	status, body, _ = doJSON("DELETE", "/api/v1/social-accounts/"+accountID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "archived" {
		t.Fatalf("delete referenced social account: %d %v", status, body)
	}
	status, body, _ = doJSON("DELETE", "/api/v1/accounts/"+profileID, nil, csrf)
	if status != http.StatusOK || body["outcome"] != "archived" {
		t.Fatalf("delete referenced profile: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/archive", nil, "")
	if status != http.StatusOK {
		t.Fatalf("archive list: %d %v", status, body)
	}
	archivedKeyFound := map[string]bool{}
	for _, key := range []string{"profiles", "social_accounts", "account_categories", "account_groups", "links", "moderation_categories", "comments"} {
		if _, ok := body[key].([]any); !ok {
			t.Fatalf("archive key %s missing or not an array: %v", key, body)
		}
	}
	for _, raw := range body["profiles"].([]any) {
		if raw.(map[string]any)["id"] == profileID {
			archivedKeyFound["profile"] = true
		}
	}
	for _, raw := range body["social_accounts"].([]any) {
		if raw.(map[string]any)["id"] == accountID {
			archivedKeyFound["social_account"] = true
		}
	}
	for _, raw := range body["account_categories"].([]any) {
		if raw.(map[string]any)["id"] == categoryID {
			archivedKeyFound["account_category"] = true
		}
	}
	for _, raw := range body["links"].([]any) {
		if raw.(map[string]any)["id"] == linkID {
			archivedKeyFound["link"] = true
		}
	}
	for _, raw := range body["moderation_categories"].([]any) {
		if raw.(map[string]any)["id"] == moderationReasonID {
			archivedKeyFound["moderation_category"] = true
		}
	}
	for _, raw := range body["comments"].([]any) {
		if raw.(map[string]any)["id"] == commentID {
			archivedKeyFound["comment"] = true
		}
	}
	for _, key := range []string{"profile", "social_account", "account_category", "link", "moderation_category", "comment"} {
		if !archivedKeyFound[key] {
			t.Fatalf("archive missing %s: %v", key, body)
		}
	}
	status, body, _ = doJSON("PATCH", "/api/v1/categories/"+categoryID, map[string]any{
		"name": "Promo", "archived": false,
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("restore category: %d %v", status, body)
	}
	status, body, _ = doJSON("GET", "/api/v1/categories", nil, "")
	if status != http.StatusOK {
		t.Fatalf("list categories after restore: %d %v", status, body)
	}
	restoredCategory := false
	for _, raw := range body["categories"].([]any) {
		category := raw.(map[string]any)
		if category["id"] == categoryID && category["archived"] == false {
			restoredCategory = true
		}
	}
	if !restoredCategory {
		t.Fatalf("category was not restored: %v", body)
	}

	status, body, _ = doJSON("POST", "/api/v1/auth/logout", map[string]any{}, csrf)
	if status != 200 {
		t.Fatalf("logout: %d %v", status, body)
	}
}
