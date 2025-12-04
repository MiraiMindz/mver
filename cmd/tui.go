package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mver/internal/storage"
	"mver/internal/tui"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch interactive TUI mode",
	Long: `Launch the interactive Terminal User Interface (TUI) for browsing
and managing Mver versions.

The TUI provides:
  - Browse version history
  - View version details and breakdowns
  - Color-coded prerelease indicators
  - Presentation layer previews

Navigation:
  ↑/↓  - Navigate through versions
  Enter - View version details
  ESC   - Go back
  q     - Quit`,
	RunE: runTUI,
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}

func runTUI(cmd *cobra.Command, args []string) error {
	// Check if .mver directory exists
	exists, err := storage.MverDirExists()
	if err != nil {
		return fmt.Errorf("failed to check .mver directory: %w", err)
	}

	if !exists {
		return fmt.Errorf(".mver directory not found\nHint: run 'mver init <human>' first")
	}

	// Run TUI
	if err := tui.Run(); err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	return nil
}
