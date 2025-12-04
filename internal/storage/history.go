package storage

import (
	"encoding/json"
	"fmt"

	"mver/internal/version"
)

// History represents the version history
type History struct {
	Versions []*version.Mver `json:"versions"`
}

// NewHistory creates a new empty history
func NewHistory() *History {
	return &History{
		Versions: make([]*version.Mver, 0),
	}
}

// LoadHistory loads the version history from .mver/history.json
func LoadHistory() (*History, error) {
	historyPath, err := GetHistoryPath()
	if err != nil {
		return nil, err
	}

	exists, err := FileExists(historyPath)
	if err != nil {
		return nil, err
	}

	// If history file doesn't exist, return empty history
	if !exists {
		return NewHistory(), nil
	}

	data, err := ReadFile(historyPath)
	if err != nil {
		return nil, err
	}

	// Handle empty file
	if len(data) == 0 {
		return NewHistory(), nil
	}

	var history History
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, fmt.Errorf("failed to parse history file: %w", err)
	}

	return &history, nil
}

// SaveHistory saves the version history to .mver/history.json
func SaveHistory(history *History) error {
	historyPath, err := GetHistoryPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal history: %w", err)
	}

	if err := WriteFile(historyPath, data); err != nil {
		return err
	}

	return nil
}

// AddVersion adds a version to the history
func AddVersion(v *version.Mver) error {
	history, err := LoadHistory()
	if err != nil {
		return err
	}

	history.Versions = append(history.Versions, v)

	return SaveHistory(history)
}

// GetCurrent returns the most recent version from history
func GetCurrent() (*version.Mver, error) {
	history, err := LoadHistory()
	if err != nil {
		return nil, err
	}

	if len(history.Versions) == 0 {
		return nil, fmt.Errorf("no versions in history")
	}

	// Return the latest version (assuming versions are added chronologically)
	return version.Latest(history.Versions), nil
}

// GetCurrentForHuman returns the most recent version for a specific HUMAN value
func GetCurrentForHuman(human string) (*version.Mver, error) {
	history, err := LoadHistory()
	if err != nil {
		return nil, err
	}

	// Filter by HUMAN
	filtered := version.FilterByHuman(history.Versions, human)

	if len(filtered) == 0 {
		return nil, fmt.Errorf("no versions found for HUMAN '%s'", human)
	}

	return version.Latest(filtered), nil
}

// GetAll returns all versions in history
func GetAll() ([]*version.Mver, error) {
	history, err := LoadHistory()
	if err != nil {
		return nil, err
	}

	return history.Versions, nil
}

// GetAllSorted returns all versions sorted in ascending order
func GetAllSorted() ([]*version.Mver, error) {
	versions, err := GetAll()
	if err != nil {
		return nil, err
	}

	version.Sort(versions)
	return versions, nil
}

// GetAllSortedDescending returns all versions sorted in descending order
func GetAllSortedDescending() ([]*version.Mver, error) {
	versions, err := GetAll()
	if err != nil {
		return nil, err
	}

	version.SortDescending(versions)
	return versions, nil
}

// FindByVersion finds a version by its version string
func FindByVersion(versionStr string) (*version.Mver, error) {
	history, err := LoadHistory()
	if err != nil {
		return nil, err
	}

	for _, v := range history.Versions {
		if v.String() == versionStr {
			return v, nil
		}
	}

	return nil, fmt.Errorf("version not found: %s", versionStr)
}

// FindByHash finds versions by hash
func FindByHash(hash string) ([]*version.Mver, error) {
	history, err := LoadHistory()
	if err != nil {
		return nil, err
	}

	matches := make([]*version.Mver, 0)
	for _, v := range history.Versions {
		if v.Hash == hash {
			matches = append(matches, v)
		}
	}

	if len(matches) == 0 {
		return nil, fmt.Errorf("no versions found with hash: %s", hash)
	}

	return matches, nil
}

// ValidateNewVersion validates that a new version follows increment rules
func ValidateNewVersion(newVersion *version.Mver) error {
	history, err := LoadHistory()
	if err != nil {
		return err
	}

	// If no history, this is the first version
	if len(history.Versions) == 0 {
		// First version should be 0.0.1 or 1.0.0
		if newVersion.Major == 0 && newVersion.Minor == 0 && newVersion.Patch == 1 {
			return nil
		}
		if newVersion.Major == 1 && newVersion.Minor == 0 && newVersion.Patch == 0 {
			return nil
		}
		return fmt.Errorf("first version should be 0.0.1 (development) or 1.0.0 (stable)")
	}

	// Get current version for the same HUMAN
	current, err := GetCurrentForHuman(newVersion.Human)
	if err != nil {
		// No version exists for this HUMAN, should start at 0.0.1
		if newVersion.Major == 0 && newVersion.Minor == 0 && newVersion.Patch == 1 {
			return nil
		}
		return fmt.Errorf("first version for new HUMAN '%s' should be 0.0.1", newVersion.Human)
	}

	// Check that new version is greater than current
	if !newVersion.Greater(current) {
		return fmt.Errorf("new version must be greater than current version %s", current.String())
	}

	return nil
}

// Count returns the total number of versions in history
func (h *History) Count() int {
	return len(h.Versions)
}

// FilterByHuman returns versions for a specific HUMAN
func (h *History) FilterByHuman(human string) []*version.Mver {
	return version.FilterByHuman(h.Versions, human)
}

// FilterByTrack returns versions for a specific TRACK
func (h *History) FilterByTrack(track string) []*version.Mver {
	return version.FilterByTrack(h.Versions, track)
}

// FilterStable returns only stable versions
func (h *History) FilterStable() []*version.Mver {
	return version.FilterStable(h.Versions)
}

// FilterPrerelease returns only pre-release versions
func (h *History) FilterPrerelease() []*version.Mver {
	return version.FilterPrerelease(h.Versions)
}
