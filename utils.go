package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
)

// This function creates a six-character alphanumeric code using secure randomness.
func generateShortCode() (string, error) {
	const codeLength = 6
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	// Used to incrementally build the short code string.
	var builder strings.Builder
	// Byte allocation does initially
	// Ensuring enough capacity to append {codeLength} additional bytes.
	// Also avoiding unnecessary buffer growth.
	builder.Grow(codeLength)
	alphabetSize := big.NewInt(int64(len(alphabet)))
	// Loop does 6 iterations.
	for i := 0; i < codeLength; i++ {
		// Generates uniformly random index.
		// Output is a pointer to a bigInt.
		n, err := rand.Int(
			rand.Reader,
			// Upper bound
			alphabetSize,
		)
		if err != nil {
			// Have to return string so returning empty string on error.
			return "", err
		}
		// Retrieving interger value.
		index := n.Int64()
		// Selecting character.
		char := alphabet[index]
		// Adding character to string.
		builder.WriteByte(char)
	}
	// Final string.
	result := builder.String()
	return result, nil
}

func generateRevocationToken() (string, []byte, error) {
	// making slice of 32 bytes, all 0 initially
	tokenBytes := make([]byte, 32)
	// Creating 32 bytes
	_, err := rand.Read(tokenBytes)
	if err != nil {
		return "", nil, err
	}
	// Bytes to String Token
	tokenString := base64.RawURLEncoding.EncodeToString(tokenBytes)
	// Hashed Token
	hash := sha256.Sum256(tokenBytes)
	//hash is array of bytes
	// [32]byte -> array, []byte -> slice, hash[:] -> slice of hash array
	return tokenString, hash[:], nil
}

// hashRevocationToken accepts a base64-encoded revocation token, decodes it,
// checks its length, and returns its SHA-256 hash. It returns an error if the token is invalid.
func hashRevocationToken(token string) ([]byte, error) {
	//Decoding to get original 32 bytes
	decodedBytes, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, err
	}
	//Checking if exactly 32 bytes
	if len(decodedBytes) != 32 {
		return nil, fmt.Errorf("decoded token length is %d, expected 32", len(decodedBytes))
	}
	//Rehashing
	computedHash := sha256.Sum256(decodedBytes)
	return computedHash[:], nil
}
