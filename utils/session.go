package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

func HashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

// GenerateSessionToken creates a cryptographically
// secure random token for an authenticated session.
func GenerateSessionToken() (string, error) {

	// Create 32 random bytes.
	//
	// 32 bytes = 256 bits of randomness, which is far
	// more than enough to stop a token from being guessed.
	bytes := make([]byte, 32)

	_, err := rand.Read(bytes)

	if err != nil {
		return "", err
	}

	// Convert the random bytes into a hexadecimal
	// string that can safely be used as a cookie value.
	return hex.EncodeToString(bytes), nil
}
