package version

import (
	"fmt"
	"time"
)

// GeneratorOptions contains options for generating a new version
type GeneratorOptions struct {
	Human      string
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Track      string
	Hash       string
	Year       int // 0 means use current year
	Month      int // 0 means use current month
}

// Generate creates a new Mver version from options
func Generate(opts GeneratorOptions) (*Mver, error) {
	// Use current date if not specified
	now := time.Now()
	year := opts.Year
	month := opts.Month

	if year == 0 {
		year = now.Year()
	}
	if month == 0 {
		month = int(now.Month())
	}

	// Parse prerelease
	prerelease, err := ParsePrerelease(opts.Prerelease)
	if err != nil {
		return nil, fmt.Errorf("invalid prerelease: %w", err)
	}

	// Create Mver
	mver := &Mver{
		Year:       year,
		Month:      month,
		Human:      opts.Human,
		Major:      opts.Major,
		Minor:      opts.Minor,
		Patch:      opts.Patch,
		Prerelease: prerelease,
		Track:      opts.Track,
		Hash:       opts.Hash,
		CreatedAt:  now,
	}

	// Validate
	if err := ValidateMver(mver); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return mver, nil
}

// GenerateInitial creates an initial version (0.0.1-alpha)
func GenerateInitial(human, track, hash string) (*Mver, error) {
	return Generate(GeneratorOptions{
		Human:      human,
		Major:      0,
		Minor:      0,
		Patch:      1,
		Prerelease: "alpha",
		Track:      track,
		Hash:       hash,
	})
}

// GenerateFirstStable creates a first stable version (1.0.0-stable)
func GenerateFirstStable(human, track, hash string) (*Mver, error) {
	return Generate(GeneratorOptions{
		Human:      human,
		Major:      1,
		Minor:      0,
		Patch:      0,
		Prerelease: "stable",
		Track:      track,
		Hash:       hash,
	})
}

// GenerateFromPrevious creates a new version based on a previous version
// This is used for increment operations
func GenerateFromPrevious(prev *Mver, incrementType string, hash string) (*Mver, error) {
	now := time.Now()

	var newMver *Mver
	switch incrementType {
	case "patch":
		newMver = prev.IncrementPatch()
	case "minor":
		newMver = prev.IncrementMinor()
	case "major":
		newMver = prev.IncrementMajor()
	default:
		return nil, fmt.Errorf("invalid increment type: %s (must be patch, minor, or major)", incrementType)
	}

	// Update calendar to current date
	newMver.Year = now.Year()
	newMver.Month = int(now.Month())

	// Update hash
	newMver.Hash = hash

	// Update timestamp
	newMver.CreatedAt = now

	return newMver, nil
}

// GenerateRC creates a release candidate from a version
func GenerateRC(prev *Mver, rcNumber int, hash string) (*Mver, error) {
	if rcNumber < 1 || rcNumber > 127 {
		return nil, fmt.Errorf("RC number must be between 1 and 127")
	}

	now := time.Now()
	newMver := prev.Clone()

	// Update to RC
	newMver.Prerelease = Prerelease{
		Type: PrereleaseRC,
		RC:   rcNumber,
	}

	// Update calendar
	newMver.Year = now.Year()
	newMver.Month = int(now.Month())

	// Update hash
	newMver.Hash = hash

	// Update timestamp
	newMver.CreatedAt = now

	return newMver, nil
}

// PromoteToStable promotes a version to stable
func PromoteToStable(prev *Mver, hash string) (*Mver, error) {
	now := time.Now()
	newMver := prev.Clone()

	// Update to stable
	newMver.Prerelease = Prerelease{
		Type: PrereleaseStable,
	}

	// Update calendar
	newMver.Year = now.Year()
	newMver.Month = int(now.Month())

	// Update hash
	newMver.Hash = hash

	// Update timestamp
	newMver.CreatedAt = now

	return newMver, nil
}

// ChangeTrack creates a new version with a different track
func ChangeTrack(prev *Mver, newTrack, hash string) (*Mver, error) {
	if err := ValidateTrack(newTrack); err != nil {
		return nil, fmt.Errorf("invalid track: %w", err)
	}

	now := time.Now()
	newMver := prev.Clone()

	// Update track
	newMver.Track = newTrack

	// Update calendar
	newMver.Year = now.Year()
	newMver.Month = int(now.Month())

	// Update hash
	newMver.Hash = hash

	// Update timestamp
	newMver.CreatedAt = now

	return newMver, nil
}

// NewEpoch creates a new HUMAN epoch version (resets to 0.0.1)
func NewEpoch(newHuman, track, hash string) (*Mver, error) {
	if err := ValidateHuman(newHuman); err != nil {
		return nil, fmt.Errorf("invalid human: %w", err)
	}

	return GenerateInitial(newHuman, track, hash)
}
