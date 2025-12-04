package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mver/internal/presentation"
	"mver/internal/storage"
	"mver/internal/version"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all versions from history",
	Long: `Display all versions from the version history.

You can filter by HUMAN, TRACK, or stability (stable/prerelease).

Examples:
  mver list
  mver list --human frostbite
  mver list --track main
  mver list --stable-only
  mver list --reverse`,
	RunE: runList,
}

var (
	listHuman       string
	listTrack       string
	listStableOnly  bool
	listPrereleaseOnly bool
	listReverse     bool
	listLimit       int
)

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().StringVar(&listHuman, "human", "", "filter by HUMAN value")
	listCmd.Flags().StringVarP(&listTrack, "track", "t", "", "filter by TRACK")
	listCmd.Flags().BoolVarP(&listStableOnly, "stable-only", "s", false, "show only stable versions")
	listCmd.Flags().BoolVarP(&listPrereleaseOnly, "prerelease-only", "p", false, "show only pre-release versions")
	listCmd.Flags().BoolVarP(&listReverse, "reverse", "r", false, "reverse order (oldest first)")
	listCmd.Flags().IntVarP(&listLimit, "limit", "l", 0, "limit number of results (0 = no limit)")
}

func runList(cmd *cobra.Command, args []string) error {
	// Get all versions
	var versions []*version.Mver
	var err error

	if listReverse {
		versions, err = storage.GetAllSorted()
	} else {
		versions, err = storage.GetAllSortedDescending()
	}

	if err != nil {
		return fmt.Errorf("failed to get versions: %w", err)
	}

	// Apply filters
	if listHuman != "" {
		versions = version.FilterByHuman(versions, listHuman)
	}

	if listTrack != "" {
		versions = version.FilterByTrack(versions, listTrack)
	}

	if listStableOnly {
		versions = version.FilterStable(versions)
	}

	if listPrereleaseOnly {
		versions = version.FilterPrerelease(versions)
	}

	// Apply limit
	if listLimit > 0 && len(versions) > listLimit {
		versions = versions[:listLimit]
	}

	// Display results
	if len(versions) == 0 {
		fmt.Println("No versions found")
		return nil
	}

	fmt.Printf("Found %d version(s):\n\n", len(versions))
	fmt.Print(presentation.FormatList(versions))

	return nil
}
