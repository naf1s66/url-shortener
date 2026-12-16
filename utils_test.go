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
