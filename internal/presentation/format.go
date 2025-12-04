package presentation

import (
	"fmt"
	"strings"

	"mver/internal/version"
)

// Format represents different presentation formats
type Format string

const (
	FormatFull       Format = "full"       // Complete Mver string
	FormatStorefront Format = "storefront" // Marketing view
	FormatLauncher   Format = "launcher"   // Update notification view
	FormatLibrary    Format = "library"    // Dependency manager view
	FormatAbout      Format = "about"      // About screen view (same as full)
)

// FormatVersion formats an Mver version according to the specified format
func FormatVersion(v *version.Mver, format Format) string {
	switch format {
	case FormatStorefront:
		return v.Storefront()
	case FormatLauncher:
		return v.Launcher()
	case FormatLibrary:
		return v.Library()
	case FormatAbout, FormatFull:
		return v.About()
	default:
		return v.String()
	}
}

// FormatBreakdown returns a detailed breakdown of version components
func FormatBreakdown(v *version.Mver) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Full Version:    %s\n", v.String()))
	sb.WriteString(fmt.Sprintf("\n"))
	sb.WriteString(fmt.Sprintf("Components:\n"))
	sb.WriteString(fmt.Sprintf("  Calendar:      %s\n", v.CalendarDate()))
	sb.WriteString(fmt.Sprintf("    Year:        %d\n", v.Year))
	sb.WriteString(fmt.Sprintf("    Month:       %02d\n", v.Month))
	sb.WriteString(fmt.Sprintf("  Human:         %s\n", v.Human))
	sb.WriteString(fmt.Sprintf("  Semantic:      %s\n", v.Semver()))
	sb.WriteString(fmt.Sprintf("    Major:       %d\n", v.Major))
	sb.WriteString(fmt.Sprintf("    Minor:       %d\n", v.Minor))
	sb.WriteString(fmt.Sprintf("    Patch:       %d\n", v.Patch))
	sb.WriteString(fmt.Sprintf("  Prerelease:    %s\n", v.Prerelease.String()))
	sb.WriteString(fmt.Sprintf("  Track:         %s\n", v.Track))
	sb.WriteString(fmt.Sprintf("  Hash:          %s\n", v.Hash))
	sb.WriteString(fmt.Sprintf("\n"))
	sb.WriteString(fmt.Sprintf("Presentation Layers:\n"))
	sb.WriteString(fmt.Sprintf("  Storefront:    %s\n", v.Storefront()))
	sb.WriteString(fmt.Sprintf("  Launcher:      %s\n", v.Launcher()))
	sb.WriteString(fmt.Sprintf("  Library:       %s\n", v.Library()))

	return sb.String()
}

// GetPrereleaseColor returns the appropriate color for a prerelease type
func GetPrereleaseColor(prerelease version.Prerelease) string {
	switch prerelease.Type {
	case version.PrereleaseStable:
		return "green"
	case version.PrereleaseRC:
		return "orange"
	case version.PrereleaseBeta:
		return "yellow"
	case version.PrereleaseAlpha:
		return "red"
	default:
		return "white"
	}
}

// GetPrereleaseEmoji returns an emoji for a prerelease type
func GetPrereleaseEmoji(prerelease version.Prerelease) string {
	switch prerelease.Type {
	case version.PrereleaseStable:
		return "✅"
	case version.PrereleaseRC:
		return "🟧"
	case version.PrereleaseBeta:
		return "🟨"
	case version.PrereleaseAlpha:
		return "🟥"
	default:
		return "⚪"
	}
}

// FormatUpdateMessage formats an update message for launcher view
func FormatUpdateMessage(oldVer, newVer *version.Mver) string {
	var message string
	var icon string

	// Check for MAJOR change
	if newVer.Major > oldVer.Major {
		icon = "⚠️"
		message = "Major Update - Settings May Reset"
	} else if newVer.Minor > oldVer.Minor {
		icon = "ℹ️"
		message = "New Features Available"
	} else if newVer.Patch > oldVer.Patch {
		icon = "✅"
		message = "Bug Fixes and Improvements"
	} else {
		icon = "📦"
		message = "Update Available"
	}

	return fmt.Sprintf("%s %s\n%s %d.%d → %d.%d",
		icon, message,
		oldVer.Human,
		oldVer.Major, oldVer.Minor,
		newVer.Major, newVer.Minor,
	)
}

// FormatTable returns a table representation of a version
func FormatTable(v *version.Mver) string {
	var sb strings.Builder

	sb.WriteString("┌─────────────────────────────────────────────────────────┐\n")
	sb.WriteString("│ Version Information                                     │\n")
	sb.WriteString("├─────────────────────────────────────────────────────────┤\n")
	sb.WriteString(fmt.Sprintf("│ %-55s │\n", v.String()))
	sb.WriteString("│                                                         │\n")
	sb.WriteString(fmt.Sprintf("│ Released: %-45s │\n", formatMonth(v.Month)+" "+fmt.Sprint(v.Year)))
	sb.WriteString(fmt.Sprintf("│ Epoch:    %-45s │\n", v.Human))
	sb.WriteString(fmt.Sprintf("│ Version:  %-45s │\n", fmt.Sprintf("%d.%d.%d (%s)", v.Major, v.Minor, v.Patch, v.Prerelease.String())))
	sb.WriteString(fmt.Sprintf("│ Track:    %-45s │\n", v.Track))
	sb.WriteString(fmt.Sprintf("│ Commit:   %-45s │\n", v.Hash))
	sb.WriteString("└─────────────────────────────────────────────────────────┘\n")

	return sb.String()
}

// formatMonth returns the month name
func formatMonth(month int) string {
	months := []string{
		"", "January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	}
	if month < 1 || month > 12 {
		return "Unknown"
	}
	return months[month]
}

// FormatList returns a compact list representation of versions
func FormatList(versions []*version.Mver) string {
	var sb strings.Builder

	for i, v := range versions {
		emoji := GetPrereleaseEmoji(v.Prerelease)
		sb.WriteString(fmt.Sprintf("%d. %s %s\n", i+1, emoji, v.String()))
	}

	return sb.String()
}

// FormatCompact returns a compact version representation
func FormatCompact(v *version.Mver) string {
	emoji := GetPrereleaseEmoji(v.Prerelease)
	return fmt.Sprintf("%s %s", emoji, v.String())
}
