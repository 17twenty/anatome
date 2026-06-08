// Package auth provides password hashing, secure token generation, session
// helpers, and slug validation for the Anatome dynamic serving mode.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

// ReservedSlugs are slugs that may not be used for user profiles because they
// collide with application routes.
var ReservedSlugs = map[string]bool{
	"api": true, "admin": true, "assets": true, "albums": true,
	"popular": true, "login": true, "logout": true, "signup": true,
	"setup": true, "settings": true, "invite": true, "uploads": true,
	"healthz": true, "robots.txt": true, "favicon.ico": true,
	"a": true, "home": true, "activity": true,
}

var slugRe = regexp.MustCompile(`^[a-z0-9-]+$`)

// HashPassword returns a bcrypt hash of the given plaintext password.
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(b), nil
}

// CheckPassword reports whether plain matches the stored bcrypt hash.
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// NewToken returns a cryptographically random URL-safe token (hex-encoded).
func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// HashToken returns the SHA-256 hex digest of a token, for storage.
// Tokens are stored only as hashes so a database leak cannot expose live
// session or invite tokens.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// ValidateSlug checks that a slug is lowercase, 3-40 chars, only a-z 0-9 and
// hyphens, and not reserved. It returns a machine-readable reason code on
// failure (suitable for an API "fields" error), or "" if valid.
func ValidateSlug(slug string) string {
	if len(slug) < 3 || len(slug) > 40 {
		return "length"
	}
	if !slugRe.MatchString(slug) {
		return "characters"
	}
	if ReservedSlugs[slug] {
		return "reserved"
	}
	return ""
}
