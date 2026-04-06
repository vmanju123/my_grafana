package alerting

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestGenerateAckToken(t *testing.T) {
	// Test basic token generation
	hashedToken, plaintextToken, err := GenerateAckToken()

	// Should not return an error
	if err != nil {
		t.Fatalf("GenerateAckToken() returned error: %v", err)
	}

	// Plaintext token should not be empty
	if plaintextToken == "" {
		t.Error("Plaintext token is empty")
	}

	// Hashed token should not be empty
	if hashedToken == "" {
		t.Error("Hashed token is empty")
	}

	// Plaintext token should be at least 22 characters (128-bit base64 encoded)
	if len(plaintextToken) < 22 {
		t.Errorf("Plaintext token too short: got %d chars, want at least 22", len(plaintextToken))
	}

	// Hashed token should be 44 characters (SHA256 = 32 bytes -> base64 = 44 chars)
	if len(hashedToken) != 44 {
		t.Errorf("Hashed token wrong length: got %d chars, want 44", len(hashedToken))
	}

	// The two tokens should be different
	if plaintextToken == hashedToken {
		t.Error("Plaintext and hashed tokens should be different")
	}

	t.Logf("Plaintext token: %s (length: %d)", plaintextToken, len(plaintextToken))
	t.Logf("Hashed token: %s (length: %d)", hashedToken, len(hashedToken))
}

func TestGenerateAckTokenUniqueness(t *testing.T) {
	// Generate multiple tokens and ensure they're unique
	tokens := make(map[string]bool)

	for i := 0; i < 10; i++ {
		_, plaintextToken, err := GenerateAckToken()
		if err != nil {
			t.Fatalf("GenerateAckToken() returned error on iteration %d: %v", i, err)
		}

		// Check if we've seen this token before
		if tokens[plaintextToken] {
			t.Errorf("Generated duplicate token: %s", plaintextToken)
		}
		tokens[plaintextToken] = true
	}

	if len(tokens) != 10 {
		t.Errorf("Expected 10 unique tokens, got %d", len(tokens))
	}
}

func TestGenerateAckTokenHashVerification(t *testing.T) {
	// Verify that the hash can be used to validate the plaintext
	hashedToken, plaintextToken, err := GenerateAckToken()
	if err != nil {
		t.Fatalf("GenerateAckToken() returned error: %v", err)
	}

	// Decode the plaintext token back to bytes
	plaintextBytes, err := base64.URLEncoding.DecodeString(plaintextToken)
	if err != nil {
		t.Fatalf("Failed to decode plaintext token: %v", err)
	}

	// Hash those bytes
	computedHash := sha256.Sum256(plaintextBytes)
	computedHashB64 := base64.URLEncoding.EncodeToString(computedHash[:])

	// Should match the returned hash
	if computedHashB64 != hashedToken {
		t.Errorf("Hash verification failed:\nExpected: %s\nGot: %s", hashedToken, computedHashB64)
	}

	t.Logf("✓ Hash verification successful: plaintext can be validated against stored hash")
}
