package version

import (
	"fmt"
	"time"
)

// Mver represents a complete Mver version string
// Format: YYYY.MM-HUMAN-MAJOR.MINOR.PATCH-PRERELEASE-TRACK+HASH
type Mver struct {
	Year        int         `json:"year"`
	Month       int         `json:"month"`
	Human       string      `json:"human"`
	Major       int         `json:"major"`
	Minor       int         `json:"minor"`
	Patch       int         `json:"patch"`
	Prerelease  Prerelease  `json:"prerelease"`
	Track       string      `json:"track"`
	Hash        string      `json:"hash"`
	CreatedAt   time.Time   `json:"created_at,omitempty"`
	CreatedBy   string      `json:"created_by,omitempty"`
	Notes       string      `json:"notes,omitempty"`
}

// Prerelease represents the stability indicator
type Prerelease struct {
	Type  PrereleaseType `json:"type"`
	RC    int            `json:"rc,omitempty"` // Only used when Type == PrereleaseRC
}

// PrereleaseType enum for stability levels
type PrereleaseType int

const (
	PrereleaseAlpha PrereleaseType = iota
	PrereleaseBeta
	PrereleaseRC
	PrereleaseStable
)

// String returns the string representation of a prerelease
func (p Prerelease) String() string {
	switch p.Type {
	case PrereleaseAlpha:
		return "alpha"
	case PrereleaseBeta:
		return "beta"
	case PrereleaseRC:
		return fmt.Sprintf("rc%d", p.RC)
	case PrereleaseStable:
		return "stable"
	default:
		return "unknown"
	}
}

// ParsePrerelease parses a prerelease string into a Prerelease struct
func ParsePrerelease(s string) (Prerelease, error) {
	switch s {
	case "alpha":
		return Prerelease{Type: PrereleaseAlpha}, nil
	case "beta":
		return Prerelease{Type: PrereleaseBeta}, nil
	case "stable":
		return Prerelease{Type: PrereleaseStable}, nil
	default:
		// Try to parse RC
		var rcNum int
		if _, err := fmt.Sscanf(s, "rc%d", &rcNum); err == nil {
			if rcNum < 1 || rcNum > 127 {
				return Prerelease{}, fmt.Errorf("RC number must be between 1 and 127, got %d", rcNum)
			}
			return Prerelease{Type: PrereleaseRC, RC: rcNum}, nil
		}
		return Prerelease{}, fmt.Errorf("invalid prerelease: %s", s)
	}
}

// String returns the complete Mver version string
func (m *Mver) String() string {
	return fmt.Sprintf(
		"%04d.%02d-%s-%d.%d.%d-%s-%s+%s",
		m.Year,
		m.Month,
		m.Human,
		m.Major,
		m.Minor,
		m.Patch,
		m.Prerelease.String(),
		m.Track,
		m.Hash,
	)
}

// Storefront returns the "Storefront" presentation (ZenVer)
// Format: HUMAN (Month 'YY)
func (m *Mver) Storefront() string {
	monthNames := []string{
		"", "Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
	}
	return fmt.Sprintf("%s (%s '%02d)", m.Human, monthNames[m.Month], m.Year%100)
}

// StorefrontAlt returns the alternative "Storefront" presentation
// Format: HUMAN vMAJOR
func (m *Mver) StorefrontAlt() string {
	return fmt.Sprintf("%s v%d", m.Human, m.Major)
}

// Launcher returns the "Launcher" presentation (EffVer)
// Format: HUMAN MAJOR.MINOR
func (m *Mver) Launcher() string {
	return fmt.Sprintf("%s %d.%d", m.Human, m.Major, m.Minor)
}

// Library returns the "Library Import" presentation
// Format: HUMAN:MAJOR.MINOR.PATCH
func (m *Mver) Library() string {
	return fmt.Sprintf("%s:%d.%d.%d", m.Human, m.Major, m.Minor, m.Patch)
}

// About returns the "About Screen" presentation (full version)
func (m *Mver) About() string {
	return m.String()
}

// CalendarDate returns YYYY.MM portion
func (m *Mver) CalendarDate() string {
	return fmt.Sprintf("%04d.%02d", m.Year, m.Month)
}

// Semver returns MAJOR.MINOR.PATCH portion
func (m *Mver) Semver() string {
	return fmt.Sprintf("%d.%d.%d", m.Major, m.Minor, m.Patch)
}

// IsStable returns true if this is a stable release
func (m *Mver) IsStable() bool {
	return m.Prerelease.Type == PrereleaseStable
}

// IsPrerelease returns true if this is a pre-release version
func (m *Mver) IsPrerelease() bool {
	return m.Prerelease.Type != PrereleaseStable
}

// IncrementPatch returns a new Mver with patch incremented
func (m *Mver) IncrementPatch() *Mver {
	newMver := *m
	newMver.Patch++
	return &newMver
}

// IncrementMinor returns a new Mver with minor incremented and patch reset
func (m *Mver) IncrementMinor() *Mver {
	newMver := *m
	newMver.Minor++
	newMver.Patch = 0
	return &newMver
}

// IncrementMajor returns a new Mver with major incremented and minor/patch reset
func (m *Mver) IncrementMajor() *Mver {
	newMver := *m
	newMver.Major++
	newMver.Minor = 0
	newMver.Patch = 0
	return &newMver
}

// Clone returns a deep copy of the Mver
func (m *Mver) Clone() *Mver {
	clone := *m
	return &clone
}
