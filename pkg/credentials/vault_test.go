package credentials

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptDecryptAndMissingKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credential.key")
	vault := NewVault(path)
	if vault.Available() {
		t.Fatal("missing key should make vault unavailable")
	}
	if _, err := vault.Encrypt("secret"); err == nil {
		t.Fatal("encrypt should fail without key")
	}
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	if err := os.WriteFile(path, []byte(base64.StdEncoding.EncodeToString(key)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := vault.Load(); err != nil {
		t.Fatal(err)
	}
	ciphertext, err := vault.Encrypt("secret")
	if err != nil {
		t.Fatal(err)
	}
	if ciphertext == "secret" {
		t.Fatal("ciphertext must not equal plaintext")
	}
	plaintext, err := vault.Decrypt(ciphertext)
	if err != nil || plaintext != "secret" {
		t.Fatalf("decrypt = %q, %v", plaintext, err)
	}
}
