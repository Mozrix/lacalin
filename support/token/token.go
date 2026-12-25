// Package token issues and verifies the stateless HS256 JSON Web Tokens the
// Larisa API uses to authenticate requests and carry the caller's tenant.
package token

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"
)

var (
	ErrMalformed = errors.New("token: malformed token")
	ErrSignature = errors.New("token: invalid signature")
	ErrExpired   = errors.New("token: token has expired")
)

// ScopeIngestOnly marks a token that may only push order notifications.
const ScopeIngestOnly = "INGEST_ONLY"

type Claims struct {
	Subject          uuid.UUID `json:"sub"`
	Tenant           uuid.UUID `json:"tid"`
	Role             string    `json:"role"`
	SubscriptionTier string    `json:"tier"`
	Scope            string    `json:"scp,omitempty"`
	// Session is the user_sessions row this token belongs to. Force Logout
	// revokes that row, so the token stops working on its next request.
	Session   uuid.UUID `json:"sid,omitempty"`
	IssuedAt  int64     `json:"iat"`
	ExpiresAt int64     `json:"exp"`
}

func (c Claims) Expired(now time.Time) bool {
	return now.Unix() >= c.ExpiresAt
}

func (c Claims) IngestOnly() bool {
	return c.Scope == ScopeIngestOnly
}

// Issue signs a token whose expiry is now+ttl.
func Issue(key []byte, claims Claims, now time.Time, ttl time.Duration) (string, error) {
	claims.IssuedAt = now.Unix()
	claims.ExpiresAt = now.Add(ttl).Unix()

	return Sign(key, claims)
}

func Sign(key []byte, claims Claims) (string, error) {
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	body := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) +
		"." + base64.RawURLEncoding.EncodeToString(payload)

	return body + "." + signature(key, body), nil
}

func Verify(key []byte, raw string) (Claims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return Claims{}, ErrMalformed
	}

	if !hmac.Equal([]byte(signature(key, parts[0]+"."+parts[1])), []byte(parts[2])) {
		return Claims{}, ErrSignature
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrMalformed
	}

	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, ErrMalformed
	}

	return claims, nil
}

func signature(key []byte, body string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(body))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// Hash returns the SHA-256 hex digest of a secret, so device tokens are stored
// hashed rather than in the clear.
func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))

	return hex.EncodeToString(sum[:])
}

// RandomHex returns a URL-safe hex string with n bytes of entropy, for secrets
// such as terminal tokens that are stored only as a hash.
func RandomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("token: generate random hex: %w", err)
	}

	return hex.EncodeToString(buf), nil
}

// Random returns a URL-safe random string with n bytes of entropy.
func Random(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}
