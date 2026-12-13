// Package auth handles OAuth flows and the encryption of tokens at rest.
package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// Cipher encrypts and decrypts small blobs (OAuth tokens) with AES-256-GCM.
// The output layout is nonce || ciphertext || tag.
type Cipher struct {
	aead cipher.AEAD
}

// NewCipher builds a Cipher from a 32-byte key.
func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("auth: key must be 32 bytes, got %d", len(key))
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

// Encrypt seals plaintext. additionalData is authenticated but not encrypted:
// pass the account identifier so a blob cannot be swapped between accounts.
func (c *Cipher) Encrypt(plaintext, additionalData []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return c.aead.Seal(nonce, nonce, plaintext, additionalData), nil
}

// ErrDecrypt is returned when a blob cannot be decrypted (wrong key, tampering, wrong additionalData).
var ErrDecrypt = errors.New("auth: cannot decrypt token")

// Decrypt opens a blob produced by Encrypt.
func (c *Cipher) Decrypt(blob, additionalData []byte) ([]byte, error) {
	ns := c.aead.NonceSize()
	if len(blob) < ns+c.aead.Overhead() {
		return nil, ErrDecrypt
	}
	out, err := c.aead.Open(nil, blob[:ns], blob[ns:], additionalData)
	if err != nil {
		return nil, ErrDecrypt
	}
	return out, nil
}
