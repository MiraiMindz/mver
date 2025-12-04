package version

import (
	"fmt"
	"strconv"
	"time"
)

// Parse parses an Mver version string into an Mver struct
func Parse(versionStr string) (*Mver, error) {
	// First validate
	result, err := Validate(versionStr)
	if err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	if !result.Valid {
		return nil, fmt.Errorf("invalid version string: %v", result.Errors)
	}

	// Extract components using regex
	matches := mverRegex.FindStringSubmatch(versionStr)
	if len(matches) != 10 {
		return nil, fmt.Errorf("failed to parse version string")
	}

	// Parse year
	year, err := strconv.Atoi(matches[1])
	if err != nil {
		return nil, fmt.Errorf("invalid year: %w", err)
	}

	// Parse month
	month, err := strconv.Atoi(matches[2])
	if err != nil {
		return nil, fmt.Errorf("invalid month: %w", err)
	}

	// Parse major
	major, err := strconv.Atoi(matches[4])
	if err != nil {
		return nil, fmt.Errorf("invalid major version: %w", err)
	}

	// Parse minor
	minor, err := strconv.Atoi(matches[5])
	if err != nil {
		return nil, fmt.Errorf("invalid minor version: %w", err)
	}

	// Parse patch
	patch, err := strconv.Atoi(matches[6])
	if err != nil {
		return nil, fmt.Errorf("invalid patch version: %w", err)
	}

	// Parse prerelease
	prerelease, err := ParsePrerelease(matches[7])
	if err != nil {
		return nil, fmt.Errorf("invalid prerelease: %w", err)
	}

	// Create Mver struct
	mver := &Mver{
		Year:       year,
		Month:      month,
		Human:      matches[3],
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: prerelease,
		Track:      matches[8],
		Hash:       matches[9],
		CreatedAt:  time.Now(),
	}

	return mver, nil
}

// MustParse parses a version string and panics if it fails
// Useful for testing and initialization
func MustParse(versionStr string) *Mver {
	mver, err := Parse(versionStr)
	if err != nil {
		panic(fmt.Sprintf("failed to parse version: %v", err))
	}
	return mver
}

// ParseComponents parses individual components into an Mver struct
func ParseComponents(year, month int, human string, major, minor, patch int, prerelease, track, hash string) (*Mver, error) {
	// Parse prerelease
	pre, err := ParsePrerelease(prerelease)
	if err != nil {
		return nil, fmt.Errorf("invalid prerelease: %w", err)
	}

	mver := &Mver{
		Year:       year,
		Month:      month,
		Human:      human,
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: pre,
		Track:      track,
		Hash:       hash,
		CreatedAt:  time.Now(),
	}

	// Validate the constructed Mver
	if err := ValidateMver(mver); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return mver, nil
}
