package git

import (
	"crypto/rand"
	"fmt"
	"os/exec"
	"strings"
)

// GetHash attempts to get a git commit hash
// Priority:
// 1. If in git repo, return current commit hash
// 2. If not in git repo, return generated hash
func GetHash() (string, error) {
	// Try to get git hash
	hash, err := GetGitHash()
	if err == nil {
		return hash, nil
	}

	// Not in git repo, generate a hash
	return GenerateHash()
}

// GetGitHash gets the current git commit hash (short 7 chars)
func GetGitHash() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--short=7", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("not in a git repository or git not available: %w", err)
	}

	hash := strings.TrimSpace(string(output))

	// Validate hash format
	if len(hash) != 7 {
		return "", fmt.Errorf("unexpected hash length: %d", len(hash))
	}

	// Convert to lowercase
	hash = strings.ToLower(hash)

	return hash, nil
}

// GenerateHash generates a random 7-character hexadecimal hash
func GenerateHash() (string, error) {
	// Generate 4 random bytes (which will give us 8 hex chars, we'll use 7)
	bytes := make([]byte, 4)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random hash: %w", err)
	}

	// Convert to hex and take first 7 characters
	hash := fmt.Sprintf("%08x", bytes)[:7]

	return hash, nil
}

// IsGitRepo checks if the current directory is in a git repository
func IsGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	err := cmd.Run()
	return err == nil
}

// ValidateHash validates a hash string
func ValidateHash(hash string) error {
	if len(hash) != 7 {
		return fmt.Errorf("hash must be exactly 7 characters, got %d", len(hash))
	}

	for _, c := range hash {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return fmt.Errorf("hash must contain only lowercase hexadecimal characters (0-9, a-f)")
		}
	}

	return nil
}

// GetHashWithFallback gets a hash with multiple fallback options
// 1. Try git
// 2. Try manual input (if provided)
// 3. Generate random
func GetHashWithFallback(manualHash string) (string, error) {
	// If manual hash is provided, validate and use it
	if manualHash != "" {
		if err := ValidateHash(manualHash); err != nil {
			return "", fmt.Errorf("invalid manual hash: %w", err)
		}
		return manualHash, nil
	}

	// Try git first
	hash, err := GetGitHash()
	if err == nil {
		return hash, nil
	}

	// Generate random hash
	return GenerateHash()
}
