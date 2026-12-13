package auth

import (
	"bytes"
	"crypto/rand"
	"errors"
	"testing"
)

func newTestCipher(t *testing.T) *Cipher {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	c, err := NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCipherRoundTrip(t *testing.T) {
	c := newTestCipher(t)
	plain := []byte(`{"access_token":"abc","refresh_token":"def"}`)
	ad := []byte("gmail:me@example.com")

	blob, err := c.Encrypt(plain, ad)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(blob, plain) {
		t.Fatal("ciphertext contains plaintext")
	}

	got, err := c.Decrypt(blob, ad)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("got %q, want %q", got, plain)
	}
}

func TestCipherNonceIsRandom(t *testing.T) {
	c := newTestCipher(t)
	a, _ := c.Encrypt([]byte("x"), nil)
	b, _ := c.Encrypt([]byte("x"), nil)
	if bytes.Equal(a, b) {
		t.Fatal("two encryptions of the same plaintext are identical")
	}
}

func TestCipherRejects(t *testing.T) {
	c := newTestCipher(t)
	blob, err := c.Encrypt([]byte("secret"), []byte("account-1"))
	if err != nil {
		t.Fatal(err)
	}

	tampered := bytes.Clone(blob)
	tampered[len(tampered)-1] ^= 0xff

	cases := map[string]struct {
		cipher *Cipher
		blob   []byte
		ad     []byte
	}{
		"wrong additional data": {c, blob, []byte("account-2")},
		"tampered blob":         {c, tampered, []byte("account-1")},
		"truncated blob":        {c, blob[:5], []byte("account-1")},
		"wrong key":             {newTestCipher(t), blob, []byte("account-1")},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := tc.cipher.Decrypt(tc.blob, tc.ad); !errors.Is(err, ErrDecrypt) {
				t.Fatalf("got err %v, want ErrDecrypt", err)
			}
		})
	}
}

func TestNewCipherKeyLength(t *testing.T) {
	if _, err := NewCipher(make([]byte, 16)); err == nil {
		t.Fatal("expected error for 16-byte key")
	}
}
