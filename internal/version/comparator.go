package version

import (
	"sort"
	"strings"
)

// Compare compares two Mver versions
// Returns:
//   -1 if v1 < v2
//    0 if v1 == v2
//    1 if v1 > v2
//
// Comparison order:
// 1. HUMAN (lexicographic, different HUMANs are incomparable - returns 0)
// 2. YYYY (numeric)
// 3. MM (numeric)
// 4. MAJOR (numeric)
// 5. MINOR (numeric)
// 6. PATCH (numeric)
// 7. PRERELEASE (alpha < beta < rc1 < rc2 < ... < rc127 < stable)
// 8. TRACK (main has highest precedence, then lexicographic)
// 9. HASH (not used for ordering - only for identification)
func Compare(v1, v2 *Mver) int {
	// 1. HUMAN - different HUMANs are incomparable (different product lines)
	humanCmp := strings.Compare(strings.ToLower(v1.Human), strings.ToLower(v2.Human))
	if humanCmp != 0 {
		// Different product lines - not truly comparable
		// Return the comparison for sorting purposes, but semantically they're incomparable
		return humanCmp
	}

	// 2. Year
	if v1.Year < v2.Year {
		return -1
	}
	if v1.Year > v2.Year {
		return 1
	}

	// 3. Month
	if v1.Month < v2.Month {
		return -1
	}
	if v1.Month > v2.Month {
		return 1
	}

	// 4. Major
	if v1.Major < v2.Major {
		return -1
	}
	if v1.Major > v2.Major {
		return 1
	}

	// 5. Minor
	if v1.Minor < v2.Minor {
		return -1
	}
	if v1.Minor > v2.Minor {
		return 1
	}

	// 6. Patch
	if v1.Patch < v2.Patch {
		return -1
	}
	if v1.Patch > v2.Patch {
		return 1
	}

	// 7. Prerelease (alpha < beta < rc1 < rc2 < ... < stable)
	preCmp := ComparePrerelease(v1.Prerelease, v2.Prerelease)
	if preCmp != 0 {
		return preCmp
	}

	// 8. Track (main > everything else, then lexicographic)
	trackCmp := CompareTrack(v1.Track, v2.Track)
	if trackCmp != 0 {
		return trackCmp
	}

	// 9. HASH is NOT used for ordering (only for identification)
	// If we get here, versions are equal for ordering purposes
	return 0
}

// ComparePrerelease compares two prerelease values
// alpha < beta < rc1 < rc2 < ... < rc127 < stable
func ComparePrerelease(p1, p2 Prerelease) int {
	// Convert to numeric order value
	order1 := prereleaseOrder(p1)
	order2 := prereleaseOrder(p2)

	if order1 < order2 {
		return -1
	}
	if order1 > order2 {
		return 1
	}
	return 0
}

// prereleaseOrder returns a numeric order value for prerelease types
// alpha=0, beta=1, rc1=2, rc2=3, ..., rc127=128, stable=129
func prereleaseOrder(p Prerelease) int {
	switch p.Type {
	case PrereleaseAlpha:
		return 0
	case PrereleaseBeta:
		return 1
	case PrereleaseRC:
		return 1 + p.RC // rc1=2, rc2=3, ..., rc127=128
	case PrereleaseStable:
		return 129
	default:
		return -1
	}
}

// CompareTrack compares two track values
// "main" has highest precedence, then lexicographic
func CompareTrack(t1, t2 string) int {
	// main has highest precedence
	if t1 == "main" && t2 != "main" {
		return 1
	}
	if t1 != "main" && t2 == "main" {
		return -1
	}

	// Otherwise lexicographic
	return strings.Compare(t1, t2)
}

// Less returns true if v1 < v2
func (m *Mver) Less(other *Mver) bool {
	return Compare(m, other) < 0
}

// Equal returns true if v1 == v2 (for ordering purposes)
// Note: Two versions can be Equal for ordering but have different HASHes
func (m *Mver) Equal(other *Mver) bool {
	return Compare(m, other) == 0
}

// Greater returns true if v1 > v2
func (m *Mver) Greater(other *Mver) bool {
	return Compare(m, other) > 0
}

// LessOrEqual returns true if v1 <= v2
func (m *Mver) LessOrEqual(other *Mver) bool {
	return Compare(m, other) <= 0
}

// GreaterOrEqual returns true if v1 >= v2
func (m *Mver) GreaterOrEqual(other *Mver) bool {
	return Compare(m, other) >= 0
}

// IsCompatibleWith checks if two versions are from the same HUMAN epoch
func (m *Mver) IsCompatibleWith(other *Mver) bool {
	return strings.EqualFold(m.Human, other.Human)
}

// Sort sorts a slice of Mver versions in ascending order
func Sort(versions []*Mver) {
	sort.Slice(versions, func(i, j int) bool {
		return Compare(versions[i], versions[j]) < 0
	})
}

// SortDescending sorts a slice of Mver versions in descending order
func SortDescending(versions []*Mver) {
	sort.Slice(versions, func(i, j int) bool {
		return Compare(versions[i], versions[j]) > 0
	})
}

// Latest returns the latest version from a slice
func Latest(versions []*Mver) *Mver {
	if len(versions) == 0 {
		return nil
	}

	latest := versions[0]
	for _, v := range versions[1:] {
		if Compare(v, latest) > 0 {
			latest = v
		}
	}
	return latest
}

// Filter returns versions matching the given predicate
func Filter(versions []*Mver, predicate func(*Mver) bool) []*Mver {
	result := make([]*Mver, 0)
	for _, v := range versions {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// FilterByHuman returns versions with the specified HUMAN value
func FilterByHuman(versions []*Mver, human string) []*Mver {
	return Filter(versions, func(v *Mver) bool {
		return strings.EqualFold(v.Human, human)
	})
}

// FilterByTrack returns versions with the specified TRACK value
func FilterByTrack(versions []*Mver, track string) []*Mver {
	return Filter(versions, func(v *Mver) bool {
		return v.Track == track
	})
}

// FilterStable returns only stable versions
func FilterStable(versions []*Mver) []*Mver {
	return Filter(versions, func(v *Mver) bool {
		return v.IsStable()
	})
}

// FilterPrerelease returns only pre-release versions
func FilterPrerelease(versions []*Mver) []*Mver {
	return Filter(versions, func(v *Mver) bool {
		return v.IsPrerelease()
	})
}
