package model

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxEndpointNameLen = 100
	secretNumBytes     = 32
)

var (
	// ErrInvalidEndpointName is returned when an endpoint name is empty or too long.
	ErrInvalidEndpointName = errors.New("endpoint name must be between 1 and 100 characters")
	// ErrInvalidExpiration is returned when expires_at is not in the future.
	ErrInvalidExpiration = errors.New("expires_at must be in the future")
)

// Endpoint represents a persisted webhook capture endpoint.
// SecretHash is exported for repository storage but excluded from JSON via json:"-".
// ExpiresAt uses a pointer so nil cleanly represents "never expires".
type Endpoint struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	SecretHash string     `json:"-"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// CreateEndpointRequest defines the fields callers are allowed to provide when
// creating an endpoint. Internal fields (ID, SecretHash, CreatedAt) are server-controlled.
type CreateEndpointRequest struct {
	Name      string     `json:"name"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// CreateEndpointResponse returns the created endpoint along with its plaintext
// signing secret exactly once. Only SecretHash is stored afterward.
type CreateEndpointResponse struct {
	Endpoint
	Secret string `json:"secret"`
}

// Validate normalizes Name and verifies business constraints against now.
func (r *CreateEndpointRequest) Validate(now time.Time) error {
	r.Name = strings.TrimSpace(r.Name)
	nameLen := utf8.RuneCountInString(r.Name)
	if nameLen == 0 || nameLen > maxEndpointNameLen {
		return ErrInvalidEndpointName
	}

	if r.ExpiresAt != nil && !r.ExpiresAt.After(now) {
		return ErrInvalidExpiration
	}

	return nil
}

// NewEndpoint validates the input, generates an unpredictable UUIDv4 ID and a
// random signing secret, hashes the secret with SHA-256, and returns the
// ready-to-store Endpoint alongside the one-time plaintext secret.
func NewEndpoint(name string, expiresAt *time.Time) (Endpoint, string, error) {
	now := time.Now().UTC()

	var normalizedExpiry *time.Time
	if expiresAt != nil {
		utc := expiresAt.UTC()
		normalizedExpiry = &utc
	}

	req := CreateEndpointRequest{
		Name:      name,
		ExpiresAt: normalizedExpiry,
	}
	if err := req.Validate(now); err != nil {
		return Endpoint{}, "", err
	}

	id, err := NewUUID()
	if err != nil {
		return Endpoint{}, "", fmt.Errorf("generate endpoint id: %w", err)
	}

	secret, err := newSecret()
	if err != nil {
		return Endpoint{}, "", fmt.Errorf("generate endpoint secret: %w", err)
	}

	ep := Endpoint{
		ID:         id,
		Name:       req.Name,
		SecretHash: HashSecret(secret),
		CreatedAt:  now,
		ExpiresAt:  req.ExpiresAt,
	}
	return ep, secret, nil
}

// NewUUID generates an RFC 4122 version 4 UUID using cryptographically secure randomness.
func NewUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}

	// Set version (4) and variant (RFC 4122) bits.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// IsValidUUID reports whether id matches the canonical 36-character UUID format.
func IsValidUUID(id string) bool {
	if len(id) != 36 {
		return false
	}

	for i := 0; i < len(id); i++ {
		c := id[i]
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

// HashSecret returns the lowercase hex-encoded SHA-256 digest of secret.
func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func newSecret() (string, error) {
	buf := make([]byte, secretNumBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
