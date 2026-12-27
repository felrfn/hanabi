package accounts

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/felrfn/hanabi/pkg/credentials"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func TestSetCredentialOverridePreservesNotesWhenOmitted(t *testing.T) {
	dir := t.TempDir()
	store, err := sqlite.Open(filepath.Join(dir, "hanabi.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	if err := store.CreateInitial(ctx, sqlite.SetupRecord{
		WorkspaceID: "ws", Workspace: "Test", AdminID: "admin", Username: "admin",
		PasswordHash: "hash", MediaRoot: t.TempDir(),
	}, time.Now()); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(dir, "credential.key")
	key := make([]byte, 32)
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(key)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	vault := credentials.NewVault(keyPath)
	if err := vault.Load(); err != nil {
		t.Fatal(err)
	}
	svc := NewService(store, vault)
	password := "profile-password"
	profile, err := svc.CreateProfile(ctx, "ws", "admin", ProfileInput{
		Name: "Main", LoginIdentifier: "profile@example.com", LoginMethod: "password",
		Password: &password, Platforms: []string{"x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	accountID := profile.SocialAccounts[0].ID
	notes := "recovery codes in safe"
	if _, err := svc.SetCredentialOverride(ctx, "ws", "admin", accountID, OverrideInput{
		LoginMethod: "google_sso", LoginIdentifier: "override@example.com", CredentialNotes: &notes,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetCredentialOverride(ctx, "ws", "admin", accountID, OverrideInput{
		LoginMethod: "google_sso", LoginIdentifier: "override2@example.com",
	}); err != nil {
		t.Fatal(err)
	}
	revealed, err := svc.RevealSocialAccountCredentials(ctx, "ws", accountID)
	if err != nil {
		t.Fatal(err)
	}
	if revealed.LoginIdentifier != "override2@example.com" || revealed.CredentialNotes != notes {
		t.Fatalf("override notes were not preserved: %+v", revealed)
	}
	empty := ""
	if _, err := svc.SetCredentialOverride(ctx, "ws", "admin", accountID, OverrideInput{
		LoginMethod: "google_sso", LoginIdentifier: "override2@example.com", CredentialNotes: &empty,
	}); err != nil {
		t.Fatal(err)
	}
	revealed, err = svc.RevealSocialAccountCredentials(ctx, "ws", accountID)
	if err != nil {
		t.Fatal(err)
	}
	if revealed.CredentialNotes != "" {
		t.Fatalf("credential notes were not cleared explicitly: %+v", revealed)
	}
}
