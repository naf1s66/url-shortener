package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
)

func TestGenerateShortCodeLength(t *testing.T) {
	shortCode, err := generateShortCode()
	if err != nil {
		t.Fatalf("generateShortCode returned an error: %v", err)
	}
	if len(shortCode) != 6 {
		t.Errorf("Expected short code length of 6, got %d", len(shortCode))
	}
}

func TestGenerateShortCodeCharacters(t *testing.T) {
	shortCode, err := generateShortCode()
	if err != nil {
		t.Fatalf("generateShortCode returned an error: %v", err)
	}
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for _, char := range shortCode {
		if !strings.ContainsRune(alphabet, char) {
			t.Errorf("Character %c in short code is not in the allowed alphabet", char)
		}
	}
}

func TestGenerateRevocationTokenFormat(t *testing.T) {
	revocationToken, _, err := generateRevocationToken()
	if err != nil {
		t.Fatalf("generateRevocationToken returned an error: %v", err)
	}
	decoded, err := base64.RawURLEncoding.DecodeString(revocationToken)
	if err != nil {
		t.Fatalf("Failed to decode revocation token: %v", err)
	}
	if len(decoded) != 32 {
		t.Errorf("Expected decoded revocation token length of 32, got %d", len(decoded))
	}
}

func TestGenerateRevocationTokenHash(t *testing.T) {
	token, hash, err := generateRevocationToken()
	if err != nil {
		t.Fatalf("generateRevocationToken returned an error: %v", err)
	}
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatalf("Failed to decode revocation token: %v", err)
	}
	calculatedHash := sha256.Sum256(decoded)
	if !bytes.Equal(calculatedHash[:], hash) {
		t.Errorf("Hash of the decoded token does not match the returned hash")
	}
}

func TestGenerateRevocationTokenRandomness(t *testing.T) {
	revocationToken1, _, err := generateRevocationToken()
	if err != nil {
		t.Fatalf("generateRevocationToken returned an error: %v", err)
	}
	revocationToken2, _, err := generateRevocationToken()
	if err != nil {
		t.Fatalf("generateRevocationToken returned an error: %v", err)
	}
	if revocationToken1 == revocationToken2 {
		t.Errorf("Tokens are same but we expected random tokens.")
	}
}

// TestHashRevocationToken verifies the behavior of the hashRevocationToken function
// using table-driven tests.
// Checks include happy path, malformed Base64 token, and tokens of incorrect lengths.
func TestHashRevocationToken(t *testing.T) {
	// Computed hash for a valid 32-byte token
	validBytes := []byte("0123456789abcdef0123456789abcdef")
	expectedHash := sha256.Sum256(validBytes)
	tests := []struct {
		name     string
		token    string
		wantErr  bool
		wantHash []byte
	}{
		{
			name:    "malformed Base64",
			token:   "not@base64",
			wantErr: true,
		},
		{
			name:    "token too short",
			token:   base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
			wantErr: true,
		},
		{
			name:    "token too long",
			token:   base64.RawURLEncoding.EncodeToString(make([]byte, 33)),
			wantErr: true,
		},
		{
			name:     "valid token",
			token:    base64.RawURLEncoding.EncodeToString(validBytes),
			wantErr:  false,
			wantHash: expectedHash[:],
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotHash, err := hashRevocationToken(tc.token)
			if tc.wantErr && err == nil {
				t.Fatalf("Expected an error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			// We do not care about hash comparison if we expected an error
			if tc.wantErr {
				return
			}
			// Compare computed hash with expected hash
			if !bytes.Equal(gotHash, tc.wantHash) {
				t.Errorf("Expected hash %x, got %x", tc.wantHash, gotHash)
			}
		})
	}
}
