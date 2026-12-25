package secure

import (
	"bytes"
	"testing"
)

func TestCipherRoundTripAndTamperRejection(t *testing.T) {
	c, err := NewCipher(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	sealed := c.Seal("+6281234567890", "ticket-1:phone")
	if bytes.Contains(sealed, []byte("81234567890")) {
		t.Fatal("ciphertext contains plaintext")
	}
	if again := c.Seal("+6281234567890", "ticket-1:phone"); bytes.Equal(sealed, again) {
		t.Fatal("nonce was reused")
	}
	if got, err := c.Open(sealed, "ticket-1:phone"); err != nil || got != "+6281234567890" {
		t.Fatalf("Open() = %q, %v", got, err)
	}
	if _, err := c.Open(sealed, "ticket-2:phone"); err == nil {
		t.Fatal("ciphertext opened under another context")
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := c.Open(sealed, "ticket-1:phone"); err == nil {
		t.Fatal("tampered ciphertext opened")
	}
	if _, err := c.Open(nil, "x"); err == nil {
		t.Fatal("empty ciphertext opened")
	}
}

func TestDigestSeparatesPartsAndVerifiesSignatures(t *testing.T) {
	d, err := NewDigest(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(d.Sum("ab", "c"), d.Sum("a", "bc")) {
		t.Fatal("part boundaries are ambiguous")
	}
	signed := d.Sign("payload")
	if value, ok := d.Verify(signed); !ok || value != "payload" {
		t.Fatalf("Verify() = %q, %v", value, ok)
	}
	for _, bad := range []string{"", "payload", "payload.", ".x", "payload2." + signed[len("payload."):]} {
		if _, ok := d.Verify(bad); ok {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestPasswordHash(t *testing.T) {
	encoded := HashPassword("kata-sandi-kuat-1")
	if !VerifyPassword(encoded, "kata-sandi-kuat-1") {
		t.Fatal("correct password rejected")
	}
	for _, candidate := range []string{"", "kata-sandi-kuat-2"} {
		if VerifyPassword(encoded, candidate) {
			t.Fatalf("accepted %q", candidate)
		}
	}
	for _, malformed := range []string{"", "plain", "$argon2id$v=19$m=1,t=0,p=0$a$b", "$argon2i$v=19$m=1,t=1,p=1$YQ$YQ"} {
		if VerifyPassword(malformed, "x") {
			t.Fatalf("accepted malformed hash %q", malformed)
		}
	}
}
