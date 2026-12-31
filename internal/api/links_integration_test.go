package api_test

import (
	"net/http"
	"testing"
)

func TestLinkUsageAndReplacement(t *testing.T) {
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
		"name": "Link Profile", "login_identifier": "link@example.com", "login_method": "password",
		"password": "defaultpass", "platforms": []string{"x", "threads"},
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create profile: %d %v", status, body)
	}
	accountIDs := make([]string, 0, 2)
	for _, raw := range body["profile"].(map[string]any)["social_accounts"].([]any) {
		accountIDs = append(accountIDs, raw.(map[string]any)["id"].(string))
	}
	status, body = doJSON("POST", "/api/v1/links", map[string]any{
		"name": "Old product page", "url": "https://example.com/old", "notes": "old",
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create old link: %d %v", status, body)
	}
	oldLinkID := body["link"].(map[string]any)["id"].(string)
	status, body = doJSON("POST", "/api/v1/links", map[string]any{
		"name": "New product page", "url": "https://example.com/new", "notes": "new",
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create new link: %d %v", status, body)
	}
	newLinkID := body["link"].(map[string]any)["id"].(string)

	status, body = doJSON("POST", "/api/v1/contents", map[string]any{
		"title": "Link Content", "caption": "caption", "media_ids": []string{},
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

	makeComment := func(distID, statusValue string) (string, string) {
		t.Helper()
		status, body := doJSON("POST", "/api/v1/distributions/"+distID+"/comments", map[string]any{
			"body": "Check link", "link_ids": []string{oldLinkID},
		}, csrf)
		if status != http.StatusCreated {
			t.Fatalf("create comment: %d %v", status, body)
		}
		comment := body["comment"].(map[string]any)
		commentID := comment["id"].(string)
		usageID := comment["links"].([]any)[0].(map[string]any)["id"].(string)
		if statusValue == "done" {
			status, body = doJSON("PATCH", "/api/v1/comments/"+commentID, map[string]any{"status": "done"}, csrf)
			if status != http.StatusOK {
				t.Fatalf("mark comment done: %d %v", status, body)
			}
			status, body = doJSON("PATCH", "/api/v1/link-usages/"+usageID, map[string]any{"status": "posted"}, csrf)
			if status != http.StatusOK {
				t.Fatalf("mark usage posted: %d %v", status, body)
			}
		}
		return commentID, usageID
	}
	_, pendingUsageID := makeComment(distIDs[0], "planned")
	postedCommentID, postedUsageID := makeComment(distIDs[1], "done")

	status, body = doJSON("GET", "/api/v1/links?page=1&page_size=1&filter=active&sort=usage_desc&query=product", nil, "")
	if status != http.StatusOK {
		t.Fatalf("list links: %d %v", status, body)
	}
	links := body["links"].([]any)
	if len(links) != 1 || links[0].(map[string]any)["usage_count"].(float64) != 2 {
		t.Fatalf("link usage count = %v", links)
	}
	locations := links[0].(map[string]any)["usage_locations"].([]any)
	if len(locations) != 2 {
		t.Fatalf("link usage locations = %v", locations)
	}
	pagination := body["pagination"].(map[string]any)
	if pagination["total"].(float64) != 2 || pagination["total_pages"].(float64) != 2 {
		t.Fatalf("link pagination = %v", pagination)
	}

	status, body = doJSON("POST", "/api/v1/links/"+oldLinkID+"/replacement-preview", map[string]any{
		"new_link_id": newLinkID,
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("preview replacement: %d %v", status, body)
	}
	preview := body["preview"].(map[string]any)
	if len(preview["usages"].([]any)) != 2 {
		t.Fatalf("preview usages = %v", preview)
	}
	status, body = doJSON("POST", "/api/v1/links/"+oldLinkID+"/replace", map[string]any{
		"new_link_id": newLinkID, "usage_ids": []string{pendingUsageID, postedUsageID},
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("replace link: %d %v", status, body)
	}
	result := body["result"].(map[string]any)
	if result["applied_count"].(float64) != 1 || result["task_count"].(float64) != 1 {
		t.Fatalf("replacement result = %v", result)
	}

	status, body = doJSON("GET", "/api/v1/links/"+oldLinkID, nil, "")
	if status != http.StatusOK {
		t.Fatalf("old link detail: %d %v", status, body)
	}
	oldLink := body["link"].(map[string]any)
	if oldLink["archived"] != true {
		t.Fatalf("old link should be archived: %v", oldLink)
	}
	oldUsages := body["usages"].([]any)
	if len(oldUsages) != 1 || oldUsages[0].(map[string]any)["id"] != postedUsageID {
		t.Fatalf("posted usage must stay unchanged: %v", oldUsages)
	}
	replacements := body["replacements"].([]any)
	if len(replacements) != 1 || replacements[0].(map[string]any)["new_link_id"] != newLinkID {
		t.Fatalf("replacement history = %v", replacements)
	}

	status, body = doJSON("GET", "/api/v1/links/"+newLinkID, nil, "")
	if status != http.StatusOK {
		t.Fatalf("new link detail: %d %v", status, body)
	}
	newUsages := body["usages"].([]any)
	if len(newUsages) != 2 {
		t.Fatalf("new link usages = %v", newUsages)
	}
	if len(body["replacements"].([]any)) != 1 {
		t.Fatalf("new link replacement history = %v", body["replacements"])
	}

	status, body = doJSON("GET", "/api/v1/distributions/"+distIDs[1], nil, "")
	if status != http.StatusOK {
		t.Fatalf("posted distribution detail: %d %v", status, body)
	}
	comments := body["comments"].([]any)
	if len(comments) != 2 {
		t.Fatalf("posted distribution should have follow-up comment: %v", comments)
	}
	foundFollowUp := false
	for _, raw := range comments {
		comment := raw.(map[string]any)
		if comment["id"] == postedCommentID {
			links := comment["links"].([]any)
			if len(links) != 1 || links[0].(map[string]any)["id"] != postedUsageID {
				t.Fatalf("posted comment link changed: %v", comment)
			}
		} else if comment["status"] == "pending" && len(comment["links"].([]any)) == 1 {
			usage := comment["links"].([]any)[0].(map[string]any)
			if usage["link_id"] == newLinkID {
				foundFollowUp = true
			}
		}
	}
	if !foundFollowUp {
		t.Fatalf("new pending comment with new link not found: %v", comments)
	}

	status, body = doJSON("GET", "/api/v1/tasks?status=open", nil, "")
	if status != http.StatusOK {
		t.Fatalf("tasks: %d %v", status, body)
	}
	foundTask := false
	for _, raw := range body["tasks"].([]any) {
		task := raw.(map[string]any)
		if task["type"] == "link" && task["link_id"] == newLinkID && task["distribution_id"] == distIDs[1] {
			foundTask = true
		}
	}
	if !foundTask {
		t.Fatalf("link replacement task not found: %v", body["tasks"])
	}
	status, body = doJSON("GET", "/api/v1/history/activity", nil, "")
	if status != http.StatusOK {
		t.Fatalf("activity history: %d %v", status, body)
	}
	foundActivity := false
	for _, raw := range body["items"].([]any) {
		if raw.(map[string]any)["action"] == "link.replaced" {
			foundActivity = true
		}
	}
	if !foundActivity {
		t.Fatalf("replacement activity missing: %v", body["items"])
	}

	// Replace with a newly created link and no usages.
	status, body = doJSON("POST", "/api/v1/links", map[string]any{
		"name": "Another old link", "url": "https://example.com/another-old",
	}, csrf)
	if status != http.StatusCreated {
		t.Fatalf("create second old link: %d %v", status, body)
	}
	secondOldID := body["link"].(map[string]any)["id"].(string)
	status, body = doJSON("POST", "/api/v1/links/"+secondOldID+"/replace", map[string]any{
		"new_link":  map[string]any{"name": "Brand new link", "url": "https://example.com/brand-new"},
		"usage_ids": []string{},
	}, csrf)
	if status != http.StatusOK {
		t.Fatalf("replace with new link: %d %v", status, body)
	}
	newID := body["result"].(map[string]any)["new_link_id"].(string)
	status, body = doJSON("GET", "/api/v1/links/"+newID, nil, "")
	if status != http.StatusOK || body["link"].(map[string]any)["url"] != "https://example.com/brand-new" {
		t.Fatalf("inline new link: %d %v", status, body)
	}
}
