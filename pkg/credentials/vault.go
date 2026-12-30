package credentials

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
)

var ErrLocked = errors.New("credential vault is locked")

type Vault struct {
	mu      sync.Mutex
	keyPath string
	key     []byte
}

func NewVault(keyPath string) *Vault {
	return &Vault{keyPath: keyPath}
}

func (v *Vault) Load() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.loadLocked()
}

func (v *Vault) Available() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.loadLocked() == nil
}

func (v *Vault) Clear() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.key = nil
}

func (v *Vault) SetKeyPath(path string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.keyPath = path
	v.key = nil
}

func (v *Vault) Encrypt(plaintext string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.loadLocked(); err != nil {
		return "", err
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return "v1." + base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (v *Vault) Decrypt(value string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.loadLocked(); err != nil {
		return "", err
	}
	if !strings.HasPrefix(value, "v1.") {
		return "", errors.New("unsupported credential ciphertext version")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, "v1."))
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext is too short")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", errors.New("cannot decrypt credential")
	}
	return string(plaintext), nil
}

func (v *Vault) loadLocked() error {
	if v.key != nil {
		return nil
	}
	data, err := os.ReadFile(v.keyPath)
	if err != nil {
		return ErrLocked
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
	if err != nil || len(decoded) != 32 {
		return ErrLocked
	}
	v.key = decoded
	return nil
}
