package media

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/felrfn/hanabi/pkg/sqlite"
)

func TestExtensionForMIME(t *testing.T) {
	cases := map[string]string{
		"image/jpeg":   ".jpg",
		"image/png":    ".png",
		"image/bmp":    ".bmp",
		"image/x-icon": ".ico",
		"video/mp4":    ".mp4",
		"audio/mpeg":   ".mp3",
		"text/plain":   ".txt",
	}
	for mimeType, want := range cases {
		got, ok := extensionForMIME(mimeType)
		if !ok || got != want {
			t.Fatalf("extensionForMIME(%q) = %q, %v; want %q, true", mimeType, got, ok, want)
		}
	}
	if _, ok := extensionForMIME("application/x-unknown-type"); ok {
		t.Fatal("unknown MIME type should not resolve to an extension")
	}
}

func TestSafeExtension(t *testing.T) {
	if safeExtension("../png") || safeExtension(".p/ng") || safeExtension("") {
		t.Fatal("unsafe extension accepted")
	}
	if !safeExtension(".jpg") || !safeExtension(".woff2") {
		t.Fatal("safe extension rejected")
	}
}

func TestMediaPathLayout(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	if got := mediaRelativePath("content", "ws", "id", ".png", now); got != "content/ws/2026/12/id.png" {
		t.Fatalf("content path = %q", got)
	}
	if got := mediaRelativePath("comment", "ws", "id", ".png", now); got != "comment/ws/2026/12/id.png" {
		t.Fatalf("comment path = %q", got)
	}
	if got := mediaRelativePath("avatar", "ws", "id", ".png", now); got != ".avatars/ws/id.png" {
		t.Fatalf("avatar path = %q", got)
	}
	if got := mediaThumbnailPath("content", "ws", "id"); got != "content/.thumbnails/ws/id.jpg" {
		t.Fatalf("content thumbnail = %q", got)
	}
	if got := mediaThumbnailPath("comment", "ws", "id"); got != "comment/.thumbnails/ws/id.jpg" {
		t.Fatalf("comment thumbnail = %q", got)
	}
	if got := mediaThumbnailPath("avatar", "ws", "id"); got != "" {
		t.Fatalf("avatar thumbnail = %q", got)
	}
	if _, ok := normalizeKind("unknown"); ok {
		t.Fatal("unknown kind accepted")
	}
}

func TestUploadUsesKindFolders(t *testing.T) {
	dir := t.TempDir()
	store, err := sqlite.Open(filepath.Join(dir, "hanabi.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Now()
	if err := store.CreateInitial(context.Background(), sqlite.SetupRecord{
		WorkspaceID: "ws", Workspace: "WS", AdminID: "admin", Username: "admin",
		PasswordHash: "hash", MediaRoot: filepath.Join(dir, "media"),
		CredentialKeyFile: filepath.Join(dir, "credential.key"),
	}, now); err != nil {
		t.Fatal(err)
	}
	svc := NewService(store)
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
	root := filepath.Join(dir, "media")
	for kind, prefix := range map[string]string{
		"content": "content/ws/",
		"comment": "comment/ws/",
		"avatar":  ".avatars/ws/",
	} {
		asset, err := svc.Upload(context.Background(), "ws", "admin", root, kind, "pixel.png", bytes.NewReader(png), 0, "image/png")
		if err != nil {
			t.Fatalf("upload %s: %v", kind, err)
		}
		rec, err := store.GetMediaRecord(context.Background(), "ws", asset.ID)
		if err != nil {
			t.Fatal(err)
		}
		if rec.Kind != kind || !strings.HasPrefix(rec.RelativePath, prefix) {
			t.Fatalf("%s record = kind %q path %q", kind, rec.Kind, rec.RelativePath)
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rec.RelativePath))); err != nil {
			t.Fatalf("%s file missing: %v", kind, err)
		}
	}
	if _, err := svc.Upload(context.Background(), "ws", "admin", root, "avatar", "note.txt", strings.NewReader("hello"), 0, "text/plain"); err == nil {
		t.Fatal("non-image avatar accepted")
	}
	if _, err := svc.Upload(context.Background(), "ws", "admin", root, "bogus", "pixel.png", bytes.NewReader(png), 0, "image/png"); err == nil {
		t.Fatal("invalid kind accepted")
	}
}

func TestMoveRootCopiesAndVerifies(t *testing.T) {
	oldRoot := t.TempDir()
	newRoot := filepath.Join(t.TempDir(), "moved")
	files := map[string]string{
		"content/ws/2026/12/a.png":     "content-a",
		"comment/ws/2026/12/b.png":     "comment-b",
		".avatars/ws/c.png":            "avatar-c",
		"content/.thumbnails/ws/a.jpg": "thumb-a",
	}
	for rel, content := range files {
		full := filepath.Join(oldRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	svc := &Service{}
	if err := svc.MoveRoot(context.Background(), oldRoot, newRoot); err != nil {
		t.Fatal(err)
	}
	for rel, content := range files {
		data, err := os.ReadFile(filepath.Join(newRoot, filepath.FromSlash(rel)))
		if err != nil || string(data) != content {
			t.Fatalf("moved %s = %q err=%v", rel, data, err)
		}
	}
	if err := svc.MoveRoot(context.Background(), oldRoot, oldRoot); err == nil {
		t.Fatal("same root accepted")
	}
	if err := svc.MoveRoot(context.Background(), oldRoot, filepath.Join(oldRoot, "nested")); err == nil {
		t.Fatal("overlapping new root accepted")
	}
	if err := svc.MoveRoot(context.Background(), oldRoot, filepath.Dir(oldRoot)); err == nil {
		t.Fatal("overlapping parent root accepted")
	}
	if err := svc.MoveRoot(context.Background(), oldRoot, "/"); err == nil {
		t.Fatal("filesystem root accepted")
	}

	conflictRoot := filepath.Join(t.TempDir(), "conflict")
	full := filepath.Join(conflictRoot, filepath.FromSlash("content/ws/2026/12/a.png"))
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("different"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := svc.MoveRoot(context.Background(), oldRoot, conflictRoot); err == nil {
		t.Fatal("conflicting destination accepted")
	}
}
