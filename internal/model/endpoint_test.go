package model

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewEndpoint(t *testing.T) {
	future := time.Now().Add(24 * time.Hour)

	ep1, secret1, err := NewEndpoint("  Stripe Billing  ", &future)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !IsValidUUID(ep1.ID) {
		t.Fatalf("expected valid UUIDv4, got %q", ep1.ID)
	}
	if ep1.ID[14] != '4' {
		t.Errorf("expected UUID version digit '4', got %q in %q", ep1.ID[14], ep1.ID)
	}
	if ep1.Name != "Stripe Billing" {
		t.Errorf("expected trimmed name %q, got %q", "Stripe Billing", ep1.Name)
	}
	if len(secret1) != secretNumBytes*2 {
		t.Errorf("expected secret hex length %d, got %d", secretNumBytes*2, len(secret1))
	}
	if ep1.SecretHash != HashSecret(secret1) {
		t.Error("expected SecretHash to equal SHA-256 digest of returned secret")
	}
	if ep1.CreatedAt.Location() != time.UTC {
		t.Errorf("expected CreatedAt in UTC, got %v", ep1.CreatedAt.Location())
	}
	if ep1.ExpiresAt == nil || ep1.ExpiresAt.Location() != time.UTC {
		t.Error("expected non-nil ExpiresAt in UTC")
	}

	ep2, secret2, err := NewEndpoint("GitHub Hooks", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ep1.ID == ep2.ID {
		t.Error("expected unique endpoint IDs")
	}
	if secret1 == secret2 {
		t.Error("expected unique endpoint secrets")
	}
}

func TestEndpointJSONHidesSecretHashAndOmitsNilExpiry(t *testing.T) {
	ep, _, err := NewEndpoint("Razorpay", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	raw, err := json.Marshal(ep)
	if err != nil {
		t.Fatalf("failed to marshal endpoint: %v", err)
	}

	jsonStr := string(raw)
	if strings.Contains(jsonStr, "secret_hash") || strings.Contains(jsonStr, ep.SecretHash) {
		t.Errorf("expected JSON not to expose secret hash, got %s", jsonStr)
	}
	if strings.Contains(jsonStr, "expires_at") {
		t.Errorf("expected nil expires_at to be omitted, got %s", jsonStr)
	}
}

func TestNewEndpointValidation(t *testing.T) {
	past := time.Now().Add(-1 * time.Minute)
	future := time.Now().Add(1 * time.Hour)
	tooLong := strings.Repeat("a", maxEndpointNameLen+1)

	tests := []struct {
		name      string
		inputName string
		expiresAt *time.Time
		wantErr   error
	}{
		{name: "empty name", inputName: "", expiresAt: nil, wantErr: ErrInvalidEndpointName},
		{name: "whitespace name", inputName: "   \t\n ", expiresAt: nil, wantErr: ErrInvalidEndpointName},
		{name: "name too long", inputName: tooLong, expiresAt: nil, wantErr: ErrInvalidEndpointName},
		{name: "past expiration", inputName: "Valid", expiresAt: &past, wantErr: ErrInvalidExpiration},
		{name: "future expiration", inputName: "Valid", expiresAt: &future, wantErr: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := NewEndpoint(tc.inputName, tc.expiresAt)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestIsValidUUID(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{id: "550e8400-e29b-41d4-a716-446655440000", want: true},
		{id: "550E8400-E29B-41D4-A716-446655440000", want: true},
		{id: "", want: false},
		{id: "not-a-uuid", want: false},
		{id: "550e8400-e29b-41d4-a716-44665544000z", want: false},
		{id: "550e8400e29b41d4a716446655440000", want: false},
	}

	for _, tc := range tests {
		if got := IsValidUUID(tc.id); got != tc.want {
			t.Errorf("IsValidUUID(%q) = %v, want %v", tc.id, got, tc.want)
		}
	}
}
