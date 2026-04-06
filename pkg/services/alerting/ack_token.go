package alerting

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	"github.com/grafana/grafana/pkg/models"
)

func AckAlert(alert *models.Alert) error {
	return nil
}

// GenerateAckToken generates a cryptographically secure random token for alert acknowledgment.
// It creates a 128-bit (16-byte) random token using crypto/rand.
// Returns:
//   - hashed token (SHA256 hash, base64 encoded) - to be stored in database
//   - plaintext token (base64 URL-safe encoded) - to be sent in URLs/emails
//   - error if random generation fails
func GenerateAckToken() (string, string, error) {
	// Generate 128-bit (16-byte) cryptographically secure random bytes
	randomBytes := make([]byte, 16)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", "", err
	}
	// Encode random bytes to URL-safe base64 (plaintext token for URLs)
	plainTextToken := base64.URLEncoding.EncodeToString(randomBytes)

	// Hash the random bytes with SHA256 for secure storage
	hash := sha256.Sum256(randomBytes)

	// Encode the hash to base64 for database storage
	hashedToken := base64.URLEncoding.EncodeToString(hash[:])

	return hashedToken, plainTextToken, nil
}

// HashAckToken takes a plaintext acknowledgment token and returns its SHA256 hash.
// This is used to validate incoming tokens by comparing the hash with stored hashes in DB.
// Returns the base64-encoded hash that can be compared with database records.
func HashAckToken(plaintextToken string) (string, error) {
	// Decode the base64 token back to bytes
	tokenBytes, err := base64.URLEncoding.DecodeString(plaintextToken)
	if err != nil {
		return "", err
	}

	// Hash the token bytes with SHA256
	hash := sha256.Sum256(tokenBytes)

	// Encode the hash to base64 for database comparison
	hashedToken := base64.URLEncoding.EncodeToString(hash[:])

	return hashedToken, nil
}
