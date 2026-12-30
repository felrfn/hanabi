package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestContentStageAndUniversalComments(t *testing.T) {
	store := openDeletionTestStore(t)
	ctx := context.Background()
	accountID := createTestProfile(t, store, "workflow-profile", nil)
	distID := createTestDistribution(t, store, accountID)
	contentID := "content-" + accountID

	cart := "cart"
	if err := store.UpdateDistribution(ctx, testWorkspace, distID, nil, &cart, false, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	dist, err := store.GetDistribution(ctx, testWorkspace, distID)
	if err != nil || dist.Stage != "cart" {
		t.Fatalf("distribution stage: %+v err=%v", dist, err)
	}
	dashboard, err := store.Dashboard(ctx, testWorkspace, "2026-12-30")
	if err != nil {
		t.Fatal(err)
	}
	foundReady := false
	for _, item := range dashboard.Ready {
		if item.ID == distID {
			foundReady = true
		}
	}
	if !foundReady {
		t.Fatalf("cart distribution should appear in ready list: %+v", dashboard.Ready)
	}

	commentID := uuid.NewString()
	if err := store.CreateContentComment(ctx, ContentCommentRecord{
		ID: commentID, WorkspaceID: testWorkspace, ContentID: contentID,
		Body: "universal", Now: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	comments, err := store.ListComments(ctx, testWorkspace, distID)
	if err != nil || len(comments) != 1 || comments[0].Body != "universal" || comments[0].SourceCommentID != commentID {
		t.Fatalf("universal comment propagation: %+v err=%v", comments, err)
	}
	if err := store.UpdateContentComment(ctx, testWorkspace, contentID, commentID, "universal updated", nil, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	comments, err = store.ListComments(ctx, testWorkspace, distID)
	if err != nil || len(comments) != 1 || comments[0].Body != "universal updated" {
		t.Fatalf("universal comment update propagation: %+v err=%v", comments, err)
	}

	overrideBody := "account override"
	if err := store.UpdateComment(ctx, testWorkspace, comments[0].ID, &overrideBody, nil, nil, nil, nil, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateContentComment(ctx, testWorkspace, contentID, commentID, "universal again", nil, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	comments, err = store.ListComments(ctx, testWorkspace, distID)
	if err != nil || len(comments) != 1 || comments[0].Body != "account override" || !comments[0].Overridden {
		t.Fatalf("overridden comment should be preserved: %+v err=%v", comments, err)
	}

	if err := store.CreateLink(ctx, LinkRecord{
		ID: "workflow-link", WorkspaceID: testWorkspace, Name: "Link",
		URL: "https://example.com", Now: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	linkCommentID := uuid.NewString()
	if err := store.CreateContentComment(ctx, ContentCommentRecord{
		ID: linkCommentID, WorkspaceID: testWorkspace, ContentID: contentID,
		LinkIDs: []string{"workflow-link"}, Now: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	comments, err = store.ListComments(ctx, testWorkspace, distID)
	if err != nil || len(comments) != 2 || len(comments[1].Links) != 1 {
		t.Fatalf("link-only universal comment: %+v err=%v", comments, err)
	}
	if err := store.DeleteContentComment(ctx, testWorkspace, contentID, commentID); err != nil {
		t.Fatal(err)
	}
	comments, err = store.ListComments(ctx, testWorkspace, distID)
	if err != nil || len(comments) != 2 || comments[0].Body != "account override" {
		t.Fatalf("deleting universal comment should keep override and other universal: %+v err=%v", comments, err)
	}
	if err := store.DeleteContentComment(ctx, testWorkspace, contentID, linkCommentID); err != nil {
		t.Fatal(err)
	}
	comments, err = store.ListComments(ctx, testWorkspace, distID)
	if err != nil || len(comments) != 1 || comments[0].Body != "account override" {
		t.Fatalf("deleting all universal comments should keep override only: %+v err=%v", comments, err)
	}
}
