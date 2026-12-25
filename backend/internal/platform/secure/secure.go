// Package secure contains the reviewed cryptographic primitives used for
// customer PII, public capabilities, and session credentials.
package secure

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// keyVersion prefixes every ciphertext so keys can rotate without guessing.
const keyVersion byte = 1

var ErrDecrypt = errors.New("ciphertext cannot be authenticated")

// Cipher encrypts individual fields with AES-256-GCM.
type Cipher struct{ aead cipher.AEAD }

func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, errors.New("field encryption key must be 32 bytes")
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

// Seal encrypts plaintext. The context string is authenticated, so a value
// copied into another column or row cannot be decrypted there.
func (c *Cipher) Seal(plaintext, context string) []byte {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		panic(fmt.Sprintf("read nonce: %v", err))
	}
	output := append([]byte{keyVersion}, nonce...)
	return c.aead.Seal(output, nonce, []byte(plaintext), []byte(context))
}

func (c *Cipher) Open(ciphertext []byte, context string) (string, error) {
	size := c.aead.NonceSize()
	if len(ciphertext) < 1+size || ciphertext[0] != keyVersion {
		return "", ErrDecrypt
	}
	plaintext, err := c.aead.Open(nil, ciphertext[1:1+size], ciphertext[1+size:], []byte(context))
	if err != nil {
		return "", ErrDecrypt
	}
	return string(plaintext), nil
}

// Digest is a keyed one-way index for secrets and searchable PII.
type Digest struct{ key []byte }

func NewDigest(key []byte) (*Digest, error) {
	if len(key) < 32 {
		return nil, errors.New("digest key must be at least 32 bytes")
	}
	return &Digest{key: append([]byte(nil), key...)}, nil
}

func (d *Digest) Sum(parts ...string) []byte {
	mac := hmac.New(sha256.New, d.key)
	for _, part := range parts {
		_, _ = fmt.Fprintf(mac, "%d:%s", len(part), part)
	}
	return mac.Sum(nil)
}

// Sign returns value with an appended base64url signature.
func (d *Digest) Sign(value string) string {
	return value + "." + base64.RawURLEncoding.EncodeToString(d.Sum(value))
}

// Verify returns the signed value when the signature matches.
func (d *Digest) Verify(signed string) (string, bool) {
	index := strings.LastIndexByte(signed, '.')
	if index <= 0 {
		return "", false
	}
	signature, err := base64.RawURLEncoding.DecodeString(signed[index+1:])
	if err != nil {
		return "", false
	}
	value := signed[:index]
	return value, hmac.Equal(signature, d.Sum(value))
}

// Argon2id parameters follow the OWASP password storage baseline.
const (
	argonMemory  = 19 * 1024
	argonTime    = 2
	argonThreads = 1
	argonKeyLen  = 32
	argonSaltLen = 16
)

func HashPassword(password string) string {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		panic(fmt.Sprintf("read salt: %v", err))
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash))
}

func VerifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v="+strconv.Itoa(argon2.Version) {
		return false
	}
	var memory, iterations uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil || memory > 1<<20 || iterations == 0 || iterations > 16 || threads == 0 {
		return false
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	want, hashErr := base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || hashErr != nil || len(want) == 0 || len(want) > 128 {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}
