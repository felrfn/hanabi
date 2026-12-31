package api_test

import (
	"net/http"
	"testing"
)

func TestTasksPostingSessionAndBulkPublish(t *testing.T) {
	cfg := testConfig(t.TempDir())
	_, _, _, doJSON := newSetupTestServer(t, cfg)
	status, body := doJSON("POST", "/api/v1/setup", map[string]any{
		"workspace_name": "WS", "username": "admin", "password": "password123",
		"media_root": cfg.MediaRoot, "credential_key_file": cfg.CredentialKeyFile,
	}, "")
	if status != http.StatusCreated {
		t.Fatalf("setup: %d %v", status, body)
	}
	status, body = doJSON("GET", "/api/v1/auth/session", nil, "")
	csrf := body["csrf_token"].(string)
	status, body = doJSON("POST", "/api/v1/auth/login", map[string]any{
		"username": "admin", "password": "password123",
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("login: %d %v", status, body)
	}
	csrf = body["csrf_token"].(string)

	status, body = doJSON("POST", "/api/v1/accounts", map[string]any{
		"name": "Task Profile", "login_identifier": "task@example.com", "login_method": "password",
		"password": "defaultpass", "platforms": []string{"x", "threads"},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create profile: %d %v", status, body)
	}
	profile := body["profile"].(map[string]any)
	socials := profile["social_accounts"].([]any)
	accountIDs := make([]string, 0, len(socials))
	for _, raw := range socials {
		accountIDs = append(accountIDs, raw.(map[string]any)["id"].(string))
	}

	status, body = doJSON("POST", "/api/v1/contents", map[string]any{
		"title": "Task Content", "caption": "caption", "notes": "notes", "media_ids": []string{},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create content: %d %v", status, body)
	}
	contentID := body["content"].(map[string]any)["id"].(string)
	status, body = doJSON("POST", "/api/v1/contents/"+contentID+"/targets", map[string]any{
		"account_ids": accountIDs, "timezone": "UTC",
	}, csrf)
	if status != http.StatusOK || body["added"].(float64) != 2 {
		t.Fatalf("add targets: %d %v", status, body)
	}
	distIDs := make([]string, 0, 2)
	for _, raw := range body["content"].(map[string]any)["distributions"].([]any) {
		distIDs = append(distIDs, raw.(map[string]any)["id"].(string))
	}
	status, body = doJSON("POST", "/api/v1/contents/move-to-cart", map[string]any{
		"content_ids": []string{contentID},
	}, csrf)
	if status != http.StatusOK || body["moved"].(float64) != 2 {
		t.Fatalf("move to cart: %d %v", status, body)
	}
	status, body = doJSON("GET", "/api/v1/tasks?status=open", nil, "")
	if status != http.StatusOK || len(body["tasks"].([]any)) != 2 {
		t.Fatalf("post tasks: %d %v", status, body)
	}

	status, body = doJSON("PATCH", "/api/v1/distributions/"+distIDs[0], map[string]any{
		"caption_override": "custom caption",
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("override caption: %d %v", status, body)
	}
	status, body = doJSON("POST", "/api/v1/contents/"+contentID+"/posting-session", map[string]any{
		"distribution_ids": distIDs,
	}, "")
	if status != http.StatusOK {
		t.Fatalf("posting session: %d %v", status, body)
	}
	targets := body["session"].(map[string]any)["targets"].([]any)
	if len(targets) != 2 {
		t.Fatalf("session targets = %d", len(targets))
	}
	foundOverride := false
	for _, raw := range targets {
		target := raw.(map[string]any)
		if target["caption"] == "custom caption" {
			foundOverride = true
		}
	}
	if !foundOverride {
		t.Fatalf("posting session missing caption override: %v", targets)
	}

	status, body = doJSON("POST", "/api/v1/contents/"+contentID+"/comments", map[string]any{
		"body": "universal comment", "media_ids": []string{}, "link_ids": []string{},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create universal comment: %d %v", status, body)
	}
	status, body = doJSON("GET", "/api/v1/tasks?status=open", nil, "")
	if status != http.StatusOK || len(body["tasks"].([]any)) != 4 {
		t.Fatalf("comment tasks: %d %v", status, body)
	}
	tasks := body["tasks"].([]any)
	order := make([]string, 0, len(tasks))
	for _, raw := range tasks {
		order = append(order, raw.(map[string]any)["id"].(string))
	}
	reversed := []string{order[3], order[2], order[1], order[0]}
	status, body = doJSON("PUT", "/api/v1/tasks/order", map[string]any{"task_ids": reversed}, csrf)
	if status != http.StatusOK {
		t.Fatalf("reorder tasks: %d %v", status, body)
	}
	status, body = doJSON("GET", "/api/v1/tasks?status=open", nil, "")
	reordered := body["tasks"].([]any)
	for idx, raw := range reordered {
		if raw.(map[string]any)["id"].(string) != reversed[idx] {
			t.Fatalf("task order mismatch at %d: %v", idx, reordered)
		}
	}
	status, body = doJSON("PATCH", "/api/v1/tasks/"+reversed[0], map[string]any{"status": "done"}, csrf)
	if status != http.StatusOK || body["task"].(map[string]any)["status"] != "done" {
		t.Fatalf("complete task: %d %v", status, body)
	}

	status, body = doJSON("POST", "/api/v1/contents/"+contentID+"/bulk-publish", map[string]any{
		"distribution_ids": distIDs,
		"published_at":     "2026-12-31T10:00:00Z",
		"url":              "https://example.com/post",
		"note":             "bulk done",
	}, csrf)
	if status != http.StatusOK || body["count"].(float64) != 2 {
		t.Fatalf("bulk publish: %d %v", status, body)
	}
	records := body["records"].([]any)
	seen := map[string]bool{}
	for _, raw := range records {
		record := raw.(map[string]any)
		if record["published_at"] != "2026-12-31T10:00:00Z" || record["url"] != "https://example.com/post" {
			t.Fatalf("bulk record = %v", record)
		}
		seen[record["distribution_id"].(string)] = true
	}
	if !seen[distIDs[0]] || !seen[distIDs[1]] {
		t.Fatalf("publication records per distribution missing: %v", records)
	}
	status, body = doJSON("GET", "/api/v1/tasks?status=open", nil, "")
	if status != http.StatusOK {
		t.Fatalf("tasks after publish: %d %v", status, body)
	}
	for _, raw := range body["tasks"].([]any) {
		task := raw.(map[string]any)
		if task["type"] == "post" && task["distribution_id"] != "" {
			t.Fatalf("post task still open after bulk publish: %v", task)
		}
	}
	status, body = doJSON("GET", "/api/v1/dashboard?timezone=UTC", nil, "")
	if status != http.StatusOK || body["tasks"] == nil {
		t.Fatalf("dashboard tasks: %d %v", status, body)
	}
}
