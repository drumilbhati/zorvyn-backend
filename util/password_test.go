package util

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "securePassword123!"
	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	if hash == "" {
		t.Fatal("hash cannot be empty")
	}

	if hash == password {
		t.Fatal("hash should not equal plain password")
	}

	// Ensure hash is bcrypt format (starts with $2a$, $2b$, or $2y$)
	if len(hash) < 10 || (hash[0:4] != "$2a$" && hash[0:4] != "$2b$" && hash[0:4] != "$2y$") {
		t.Fatalf("invalid bcrypt hash format: %s", hash)
	}
}

func TestHashPasswordEmpty(t *testing.T) {
	password := ""
	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("HashPassword failed for empty string: %v", err)
	}

	if hash == "" {
		t.Fatal("hash cannot be empty even for empty password")
	}
}

func TestVerifyPassword_Success(t *testing.T) {
	password := "myPassword123"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	result := VerifyPassword(hash, password)
	if !result {
		t.Fatalf("VerifyPassword failed for correct password")
	}
}

func TestVerifyPassword_Failure(t *testing.T) {
	password := "correctPassword"
	wrongPassword := "wrongPassword"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	result := VerifyPassword(hash, wrongPassword)
	if result {
		t.Fatal("VerifyPassword should fail for incorrect password")
	}
}

func TestVerifyPassword_InvalidHash(t *testing.T) {
	invalidHash := "not a valid hash"
	password := "anyPassword"

	result := VerifyPassword(invalidHash, password)
	if result {
		t.Fatal("VerifyPassword should fail for invalid hash")
	}
}

func TestPasswordConsistency(t *testing.T) {
	password := "consistencyTest"

	// Hash same password multiple times
	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatalf("First hash failed: %v", err)
	}

	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Second hash failed: %v", err)
	}

	// Hashes should be different (bcrypt adds salt)
	if hash1 == hash2 {
		t.Fatal("bcrypt hashes should be different due to salt")
	}

	// But both should verify the same password
	if !VerifyPassword(hash1, password) || !VerifyPassword(hash2, password) {
		t.Fatal("both hashes should verify the same password")
	}
}
