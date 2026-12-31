package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

const versionPrefix = "v1:"

// Cipher encrypts and decrypts sensitive digital voucher PINs using AES-256-GCM.
type Cipher struct {
	aead cipher.AEAD
}

// ParseKey decodes a 32-byte AES-256 key from either hex (64 chars) or standard/URL base64.
func ParseKey(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, errors.New("VOUCHER_ENCRYPTION_KEY is required")
	}
	if len(s) == 64 {
		b, err := hex.DecodeString(s)
		if err == nil && len(b) == 32 {
			return b, nil
		}
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(s); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	return nil, errors.New("VOUCHER_ENCRYPTION_KEY must decode to exactly 32 bytes (64 hex chars or base64)")
}

// New constructs an AES-256-GCM Cipher from an encoded 32-byte key.
func New(encodedKey string) (*Cipher, error) {
	key, err := ParseKey(encodedKey)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Encrypt encrypts plaintext into `v1:<base64(nonce || ciphertext || tag)>`.
func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if c == nil || c.aead == nil {
		return "", errors.New("vault cipher not initialized")
	}
	if plaintext == "" {
		return "", errors.New("cannot encrypt empty voucher PIN")
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("nonce generation failed: %w", err)
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return versionPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt decrypts a value produced by Encrypt.
func (c *Cipher) Decrypt(encoded string) (string, error) {
	if c == nil || c.aead == nil {
		return "", errors.New("vault cipher not initialized")
	}
	if !strings.HasPrefix(encoded, versionPrefix) {
		return "", errors.New("invalid encrypted voucher format")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, versionPrefix))
	if err != nil {
		return "", fmt.Errorf("voucher base64 decode failed: %w", err)
	}
	ns := c.aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("encrypted voucher payload truncated")
	}
	nonce, ct := raw[:ns], raw[ns:]
	plain, err := c.aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", errors.New("voucher decryption failed")
	}
	return string(plain), nil
}

// GenerateTestKeyHex returns a random 32-byte hex key strictly for automated tests.
func GenerateTestKeyHex() string {
	b := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
