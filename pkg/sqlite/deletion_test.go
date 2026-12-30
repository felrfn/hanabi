package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/felrfn/hanabi/pkg/deletion"
)

const testWorkspace = "ws"

func openDeletionTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "hanabi.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.CreateInitial(context.Background(), SetupRecord{
		WorkspaceID: testWorkspace, Workspace: "Test", AdminID: "admin", Username: "admin",
		PasswordHash: "hash", MediaRoot: t.TempDir(),
	}, time.Now()); err != nil {
		t.Fatal(err)
	}
	return store
}

func createTestProfile(t *testing.T, store *Store, id string, categoryIDs []string) string {
	t.Helper()
	if err := store.CreateProfile(context.Background(), CreateProfileRecord{
		ID: id, WorkspaceID: testWorkspace, Name: id, LoginIdentifier: id + "@example.com",
		LoginMethod: "password", PasswordCiphertext: "v1.cipher", Platforms: []string{"x"},
		CategoryIDs: categoryIDs, CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	profile, err := store.GetProfile(context.Background(), testWorkspace, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(profile.SocialAccounts) != 1 {
		t.Fatalf("expected one social account for %s", id)
	}
	return profile.SocialAccounts[0].ID
}

func createTestDistribution(t *testing.T, store *Store, accountID string) string {
	t.Helper()
	ctx := context.Background()
	if err := store.CreateContent(ctx, ContentRecord{
		ID: "content-" + accountID, WorkspaceID: testWorkspace, Title: "Content",
		PublicCode: "code-content-" + accountID, CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateVariant(ctx, testWorkspace, CreateVariantRecord{
		ID: "variant-" + accountID, ContentID: "content-" + accountID,
		Platform: "x", Now: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	distID := "dist-" + accountID
	if err := store.CreateDistributions(ctx, []DistributionRecord{{
		ID: distID, WorkspaceID: testWorkspace, ContentID: "content-" + accountID,
		VariantID: "variant-" + accountID, SocialAccountID: accountID,
		Status: "draft", QueuePosition: 1, PublicCode: "code-dist-" + accountID,
		CreatedAt: time.Now(),
	}}); err != nil {
		t.Fatal(err)
	}
	return distID
}

func TestDeleteAccountEntitiesUseArchiveFallback(t *testing.T) {
	store := openDeletionTestStore(t)
	ctx := context.Background()

	if err := store.CreateCategory(ctx, testWorkspace, "cat", "Promo", time.Now()); err != nil {
		t.Fatal(err)
	}
	accountID := createTestProfile(t, store, "profile", []string{"cat"})

	outcome, err := store.DeleteAccountCategory(ctx, testWorkspace, "cat")
	if err != nil || outcome != deletion.Archived {
		t.Fatalf("delete referenced category: outcome=%q err=%v", outcome, err)
	}
	categories, err := store.ListCategories(ctx, testWorkspace)
	if err != nil {
		t.Fatal(err)
	}
	foundArchived := false
	for _, category := range categories {
		if category.ID == "cat" {
			foundArchived = category.Archived
		}
	}
	if !foundArchived {
		t.Fatal("referenced category should be archived")
	}

	if outcome, err := store.DeleteAccountProfile(ctx, testWorkspace, "profile"); err != nil || outcome != deletion.Archived {
		t.Fatalf("delete profile with social account: outcome=%q err=%v", outcome, err)
	}

	if outcome, err := store.DeleteSocialAccount(ctx, testWorkspace, accountID); err != nil || outcome != deletion.Deleted {
		t.Fatalf("delete unreferenced social account: outcome=%q err=%v", outcome, err)
	}
	if _, err := store.GetSocialAccountRecord(ctx, testWorkspace, accountID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("social account should be hard deleted: %v", err)
	}

	if outcome, err := store.DeleteAccountCategory(ctx, testWorkspace, "cat"); err != nil || outcome != deletion.Deleted {
		t.Fatalf("delete unreferenced archived category: outcome=%q err=%v", outcome, err)
	}
	categories, err = store.ListCategories(ctx, testWorkspace)
	if err != nil {
		t.Fatal(err)
	}
	for _, category := range categories {
		if category.ID == "cat" {
			t.Fatal("unreferenced category should be hard deleted")
		}
	}

	if outcome, err := store.DeleteAccountProfile(ctx, testWorkspace, "profile"); err != nil || outcome != deletion.Deleted {
		t.Fatalf("delete unreferenced profile: outcome=%q err=%v", outcome, err)
	}
}

func TestDeleteSocialAccountCountsDistributionReference(t *testing.T) {
	store := openDeletionTestStore(t)
	ctx := context.Background()
	accountID := createTestProfile(t, store, "profile", nil)
	createTestDistribution(t, store, accountID)

	outcome, err := store.DeleteSocialAccount(ctx, testWorkspace, accountID)
	if err != nil || outcome != deletion.Archived {
		t.Fatalf("delete social account with distribution: outcome=%q err=%v", outcome, err)
	}
	if outcome, err := store.DeleteAccountProfile(ctx, testWorkspace, "profile"); err != nil || outcome != deletion.Archived {
		t.Fatalf("delete profile with archived social account: outcome=%q err=%v", outcome, err)
	}
	record, err := store.GetSocialAccountRecord(ctx, testWorkspace, accountID)
	if err != nil || !record.Archived {
		t.Fatalf("social account should remain archived: %+v err=%v", record, err)
	}
}

func TestDeleteModerationCategoryUsesArchiveFallback(t *testing.T) {
	store := openDeletionTestStore(t)
	ctx := context.Background()
	if err := store.CreateModerationCategory(ctx, testWorkspace, "reason-free", "Free", time.Now()); err != nil {
		t.Fatal(err)
	}
	if outcome, err := store.DeleteModerationCategory(ctx, testWorkspace, "reason-free"); err != nil || outcome != deletion.Deleted {
		t.Fatalf("delete unreferenced moderation category: outcome=%q err=%v", outcome, err)
	}
	if err := store.CreateModerationCategory(ctx, testWorkspace, "reason-used", "Used", time.Now()); err != nil {
		t.Fatal(err)
	}
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := store.Write.ExecContext(ctx, `
		INSERT INTO moderation_cases
		(id, workspace_id, case_type, status, reason_category_id, notes, detected_at,
		 evidence_url, evidence_note, created_at, updated_at)
		VALUES ('case-1', ?, 'comment_deleted', 'open', 'reason-used', '', ?, '', '', ?, ?)`,
		testWorkspace, ts, ts, ts); err != nil {
		t.Fatal(err)
	}
	if outcome, err := store.DeleteModerationCategory(ctx, testWorkspace, "reason-used"); err != nil || outcome != deletion.Archived {
		t.Fatalf("delete referenced moderation category: outcome=%q err=%v", outcome, err)
	}
	category, err := store.GetModerationCategory(ctx, testWorkspace, "reason-used")
	if err != nil || !category.Archived {
		t.Fatalf("moderation category should be archived: %+v err=%v", category, err)
	}
}

func TestDeleteLinkAndCommentUseArchiveFallback(t *testing.T) {
	store := openDeletionTestStore(t)
	ctx := context.Background()
	accountID := createTestProfile(t, store, "profile", nil)
	distID := createTestDistribution(t, store, accountID)

	if err := store.CreateLink(ctx, LinkRecord{
		ID: "link-free", WorkspaceID: testWorkspace, Name: "Free", URL: "https://example.com/free", Now: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if outcome, err := store.DeleteLink(ctx, testWorkspace, "link-free"); err != nil || outcome != deletion.Deleted {
		t.Fatalf("delete unreferenced link: outcome=%q err=%v", outcome, err)
	}

	if err := store.CreateLink(ctx, LinkRecord{
		ID: "link-used", WorkspaceID: testWorkspace, Name: "Used", URL: "https://example.com/used", Now: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateComment(ctx, testWorkspace, distID, "comment-used", "With link", 1, nil, []string{"link-used"}, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if outcome, err := store.DeleteLink(ctx, testWorkspace, "link-used"); err != nil || outcome != deletion.Archived {
		t.Fatalf("delete used link: outcome=%q err=%v", outcome, err)
	}
	links, err := store.ListLinks(ctx, testWorkspace)
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range links {
		if link.ID == "link-used" && !link.Archived {
			t.Fatal("used link should be archived")
		}
	}

	if err := store.CreateComment(ctx, testWorkspace, distID, "comment-free", "Free comment", 2, nil, nil, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if outcome, err := store.DeleteComment(ctx, testWorkspace, "comment-free"); err != nil || outcome != deletion.Deleted {
		t.Fatalf("delete unreferenced comment: outcome=%q err=%v", outcome, err)
	}
	if _, err := store.GetComment(ctx, testWorkspace, "comment-free"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unreferenced comment should be hard deleted: %v", err)
	}

	if err := store.CreateComment(ctx, testWorkspace, distID, "comment-old", "Old comment", 3, nil, nil, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateComment(ctx, testWorkspace, distID, "comment-new", "Replacement", 4, nil, nil, "comment-old", time.Now()); err != nil {
		t.Fatal(err)
	}
	if outcome, err := store.DeleteComment(ctx, testWorkspace, "comment-old"); err != nil || outcome != deletion.Archived {
		t.Fatalf("delete replaced comment: outcome=%q err=%v", outcome, err)
	}
	archivedComment, err := store.GetComment(ctx, testWorkspace, "comment-old")
	if err != nil || !archivedComment.Archived {
		t.Fatalf("replaced comment should be archived: %+v err=%v", archivedComment, err)
	}
	activeComments, err := store.ListComments(ctx, testWorkspace, distID)
	if err != nil {
		t.Fatal(err)
	}
	for _, comment := range activeComments {
		if comment.ID == "comment-old" {
			t.Fatal("archived comment should not be listed as active")
		}
	}
	if outcome, err := store.DeleteComment(ctx, testWorkspace, "comment-new"); err != nil || outcome != deletion.Deleted {
		t.Fatalf("delete replacement comment without dependents: outcome=%q err=%v", outcome, err)
	}
	if outcome, err := store.DeleteComment(ctx, testWorkspace, "comment-old"); err != nil || outcome != deletion.Deleted {
		t.Fatalf("delete archived comment after reference is gone: outcome=%q err=%v", outcome, err)
	}
}
