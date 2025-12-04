package version

import (
	"fmt"
	"regexp"
	"strings"
)

// Mver validation regex
// Format: YYYY.MM-HUMAN-MAJOR.MINOR.PATCH-PRERELEASE-TRACK+HASH
var mverRegex = regexp.MustCompile(
	`^(\d{4})\.(\d{2})-([a-z][a-z0-9_]{2,15})-(\d+)\.(\d+)\.(\d+)-(stable|alpha|beta|rc(?:[1-9]|[1-9][0-9]|1[0-1][0-9]|12[0-7]))-([a-z][a-z0-9_]{2,31})\+([a-f0-9]{7})$`,
)

// Reserved words that cannot be used as HUMAN or TRACK
var reservedWords = map[string]bool{
	// Prerelease values
	"stable": true,
	"alpha":  true,
	"beta":   true,
	"rc":     true,

	// Common track/environment names
	"main":        true,
	"dev":         true,
	"develop":     true,
	"development": true,
	"prod":        true,
	"production":  true,
	"test":        true,
	"testing":     true,
	"release":     true,
	"master":      true,
	"default":     true,
	"trunk":       true,
	"staging":     true,
	"canary":      true,
}

// Forbidden patterns for HUMAN names
var forbiddenPatterns = []*regexp.Regexp{
	regexp.MustCompile(`^v\d+$`),          // v1, v2, etc.
	regexp.MustCompile(`^ver\d+$`),        // ver1, ver2, etc.
	regexp.MustCompile(`^version`),        // version, version1, etc.
	regexp.MustCompile(`^update\d+$`),     // update1, update2, etc.
	regexp.MustCompile(`^patch\d+$`),      // patch1, patch2, etc.
	regexp.MustCompile(`^build\d+$`),      // build1, build2, etc.
	regexp.MustCompile(`^release_\d+$`),   // release_1, release_2, etc.
	regexp.MustCompile(`^\d{4}$`),         // 2025, 2024, etc. (year-like)
	regexp.MustCompile(`^(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)$`), // month names only
	regexp.MustCompile(`^q[1-4]$`),        // q1, q2, q3, q4 (quarters)
	regexp.MustCompile(`^(spring|summer|fall|winter|autumn)$`), // season names only
}

// ValidationError represents a validation error with details
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("%s: %s", e.Field, e.Message)
	}
	return e.Message
}

// ValidationResult contains validation results
type ValidationResult struct {
	Valid  bool
	Errors []ValidationError
}

// AddError adds a validation error
func (vr *ValidationResult) AddError(field, message string) {
	vr.Valid = false
	vr.Errors = append(vr.Errors, ValidationError{Field: field, Message: message})
}

// Validate performs comprehensive validation on a version string
func Validate(versionStr string) (*ValidationResult, error) {
	result := &ValidationResult{Valid: true}

	// First, check regex match
	if !mverRegex.MatchString(versionStr) {
		result.AddError("format", "version string does not match Mver format: YYYY.MM-HUMAN-MAJOR.MINOR.PATCH-PRERELEASE-TRACK+HASH")
		return result, nil
	}

	// Parse using regex to extract components
	matches := mverRegex.FindStringSubmatch(versionStr)
	if len(matches) != 10 {
		result.AddError("format", "failed to extract version components")
		return result, nil
	}

	year := matches[1]
	month := matches[2]
	human := matches[3]
	prerelease := matches[7]
	track := matches[8]
	hash := matches[9]

	// Validate month range (01-12)
	var monthInt int
	fmt.Sscanf(month, "%d", &monthInt)
	if monthInt < 1 || monthInt > 12 {
		result.AddError("month", fmt.Sprintf("month must be between 01 and 12, got %s", month))
	}

	// Validate year is reasonable (not before 2000, not too far in future)
	var yearInt int
	fmt.Sscanf(year, "%d", &yearInt)
	if yearInt < 2000 {
		result.AddError("year", fmt.Sprintf("year must be 2000 or later, got %d", yearInt))
	}
	if yearInt > 2100 {
		result.AddError("year", fmt.Sprintf("year seems unreasonably far in future: %d", yearInt))
	}

	// Validate HUMAN
	if err := ValidateHuman(human); err != nil {
		result.AddError("human", err.Error())
	}

	// Validate TRACK
	if err := ValidateTrack(track); err != nil {
		result.AddError("track", err.Error())
	}

	// Validate HUMAN and TRACK are not the same
	if human == track {
		result.AddError("human/track", "HUMAN and TRACK cannot be the same value")
	}

	// Validate PRERELEASE and TRACK are not the same
	if prerelease == track {
		result.AddError("prerelease/track", "PRERELEASE and TRACK cannot be the same value")
	}

	// Validate PRERELEASE and HUMAN are not the same
	if prerelease == human {
		result.AddError("prerelease/human", "PRERELEASE and HUMAN cannot be the same value")
	}

	// Validate hash format (7 lowercase hex)
	if !regexp.MustCompile(`^[a-f0-9]{7}$`).MatchString(hash) {
		result.AddError("hash", "hash must be exactly 7 lowercase hexadecimal characters")
	}

	return result, nil
}

// ValidateHuman validates a HUMAN identifier
func ValidateHuman(human string) error {
	// Check length
	if len(human) < 3 || len(human) > 16 {
		return fmt.Errorf("length must be between 3 and 16 characters, got %d", len(human))
	}

	// Check format: [a-z][a-z0-9_]*[a-z0-9]
	if !regexp.MustCompile(`^[a-z][a-z0-9_]*[a-z0-9]$`).MatchString(human) {
		return fmt.Errorf("must start with letter, end with letter or digit, and contain only lowercase letters, digits, and underscores")
	}

	// Check for consecutive underscores
	if strings.Contains(human, "__") {
		return fmt.Errorf("cannot contain consecutive underscores")
	}

	// Check reserved words
	if reservedWords[human] {
		return fmt.Errorf("'%s' is a reserved word and cannot be used", human)
	}

	// Check for RC pattern (rc1-rc127)
	if regexp.MustCompile(`^rc\d+$`).MatchString(human) {
		return fmt.Errorf("cannot use RC pattern (rc1-rc127) as HUMAN name")
	}

	// Check forbidden patterns
	for _, pattern := range forbiddenPatterns {
		if pattern.MatchString(human) {
			return fmt.Errorf("'%s' matches forbidden pattern (version-like, date-like, or release-like names not allowed)", human)
		}
	}

	return nil
}

// ValidateTrack validates a TRACK identifier
func ValidateTrack(track string) error {
	// Check length
	if len(track) < 3 || len(track) > 32 {
		return fmt.Errorf("length must be between 3 and 32 characters, got %d", len(track))
	}

	// Check format: [a-z][a-z0-9_]*[a-z0-9]
	if !regexp.MustCompile(`^[a-z][a-z0-9_]*[a-z0-9]$`).MatchString(track) {
		return fmt.Errorf("must start with letter, end with letter or digit, and contain only lowercase letters, digits, and underscores")
	}

	// Check for consecutive underscores
	if strings.Contains(track, "__") {
		return fmt.Errorf("cannot contain consecutive underscores")
	}

	// Check for generic names (test1, test2, etc.)
	if regexp.MustCompile(`^test\d+$`).MatchString(track) {
		return fmt.Errorf("'%s' is too generic, use descriptive track names", track)
	}

	return nil
}

// ValidateHash validates a git hash
func ValidateHash(hash string) error {
	if len(hash) != 7 {
		return fmt.Errorf("hash must be exactly 7 characters, got %d", len(hash))
	}

	if !regexp.MustCompile(`^[a-f0-9]{7}$`).MatchString(hash) {
		return fmt.Errorf("hash must contain only lowercase hexadecimal characters (a-f, 0-9)")
	}

	return nil
}

// ValidatePrerelease validates a prerelease string
func ValidatePrerelease(prerelease string) error {
	switch prerelease {
	case "alpha", "beta", "stable":
		return nil
	default:
		// Check if it's an RC
		var rcNum int
		if _, err := fmt.Sscanf(prerelease, "rc%d", &rcNum); err == nil {
			if rcNum < 1 || rcNum > 127 {
				return fmt.Errorf("RC number must be between 1 and 127, got %d", rcNum)
			}
			return nil
		}
		return fmt.Errorf("must be 'alpha', 'beta', 'stable', or 'rc1'-'rc127'")
	}
}

// ValidateMver validates an Mver struct
func ValidateMver(m *Mver) error {
	// Validate calendar
	if m.Year < 2000 {
		return fmt.Errorf("year must be 2000 or later")
	}
	if m.Month < 1 || m.Month > 12 {
		return fmt.Errorf("month must be between 1 and 12")
	}

	// Validate HUMAN
	if err := ValidateHuman(m.Human); err != nil {
		return fmt.Errorf("human: %w", err)
	}

	// Validate semver
	if m.Major < 0 {
		return fmt.Errorf("major version cannot be negative")
	}
	if m.Minor < 0 {
		return fmt.Errorf("minor version cannot be negative")
	}
	if m.Patch < 0 {
		return fmt.Errorf("patch version cannot be negative")
	}

	// Validate prerelease
	if err := ValidatePrerelease(m.Prerelease.String()); err != nil {
		return fmt.Errorf("prerelease: %w", err)
	}

	// Validate track
	if err := ValidateTrack(m.Track); err != nil {
		return fmt.Errorf("track: %w", err)
	}

	// Validate hash
	if err := ValidateHash(m.Hash); err != nil {
		return fmt.Errorf("hash: %w", err)
	}

	// Cross-field validation
	if m.Human == m.Track {
		return fmt.Errorf("HUMAN and TRACK cannot be the same")
	}

	prereleaseStr := m.Prerelease.String()
	if prereleaseStr == m.Human {
		return fmt.Errorf("PRERELEASE and HUMAN cannot be the same")
	}
	if prereleaseStr == m.Track {
		return fmt.Errorf("PRERELEASE and TRACK cannot be the same")
	}

	return nil
}

// IsReservedWord checks if a word is reserved
func IsReservedWord(word string) bool {
	return reservedWords[word]
}

// GetAllReservedWords returns all reserved words
func GetAllReservedWords() []string {
	words := make([]string, 0, len(reservedWords))
	for word := range reservedWords {
		words = append(words, word)
	}
	return words
}
