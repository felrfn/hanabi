package media

import "testing"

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
