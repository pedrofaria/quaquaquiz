// Package admin holds the panel identity: one random token per boot.
//
// There is no user, password or session (specs/17 §1). The token is the only
// credential; it dies when the process dies.
package admin

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
)

// TokenBytes is the secret size in bytes (32 -> 43 base64url chars).
const TokenBytes = 32

// MinTokenChars is the minimum accepted length when validating a token.
const MinTokenChars = 32

// NewToken generates a fresh CSPRNG token. Never use math/rand here (D-12).
func NewToken() (string, error) {
	buf := make([]byte, TokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("gerar token de admin: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// Equal compares tokens in constant time (D-02).
func Equal(got, want string) bool {
	if len(got) < MinTokenChars || len(want) < MinTokenChars {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
