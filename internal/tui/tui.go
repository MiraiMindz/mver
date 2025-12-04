package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"mver/internal/presentation"
	"mver/internal/storage"
	"mver/internal/version"
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("170")).
			Bold(true).
			Padding(0, 1)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Background(lipgloss.Color("235"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	stableStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("46"))

	rcStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("214"))

	betaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("226"))

	alphaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))
)

// versionItem implements list.Item for version display
type versionItem struct {
	version *version.Mver
}

func (i versionItem) FilterValue() string {
	return i.version.String()
}

func (i versionItem) Title() string {
	return i.version.String()
}

func (i versionItem) Description() string {
	return fmt.Sprintf("Created: %s", i.version.CreatedAt.Format("2006-01-02 15:04"))
}

// Model represents the TUI state
type Model struct {
	list     list.Model
	versions []*version.Mver
	selected *version.Mver
	err      error
	quitting bool
	width    int
	height   int
}

// New creates a new TUI model
func New() (*Model, error) {
	// Load versions
	versions, err := storage.GetAllSortedDescending()
	if err != nil {
		return nil, fmt.Errorf("failed to load versions: %w", err)
	}

	// Create list items
	items := make([]list.Item, len(versions))
	for i, v := range versions {
		items[i] = versionItem{version: v}
	}

	// Create list
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Mver Version History"
	l.SetShowHelp(true)

	m := &Model{
		list:     l,
		versions: versions,
		width:    80,
		height:   24,
	}

	return m, nil
}

// Init initializes the model
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit

		case "enter":
			// Select current item
			if i, ok := m.list.SelectedItem().(versionItem); ok {
				m.selected = i.version
			}
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height-4)
		return m, nil
	}

	// Update list
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// View renders the TUI
func (m *Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("Mver - Version Manager") + "\n\n")

	// If a version is selected, show details
	if m.selected != nil {
		b.WriteString(m.renderVersionDetail(m.selected))
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("Press ESC to go back, q to quit"))
	} else {
		// Show list
		b.WriteString(m.list.View())
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("↑/↓: navigate • enter: view details • q: quit"))
	}

	// Error message
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render(fmt.Sprintf("Error: %v", m.err)))
	}

	return b.String()
}

// renderVersionDetail renders detailed view of a version
func (m *Model) renderVersionDetail(v *version.Mver) string {
	var b strings.Builder

	// Version string with color coding
	versionStr := m.colorizeVersion(v)
	b.WriteString(versionStr + "\n\n")

	// Component breakdown
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Components:") + "\n")
	b.WriteString(fmt.Sprintf("  Calendar:    %s\n", v.CalendarDate()))
	b.WriteString(fmt.Sprintf("  Human:       %s\n", v.Human))
	b.WriteString(fmt.Sprintf("  Semantic:    %s\n", v.Semver()))
	b.WriteString(fmt.Sprintf("  Prerelease:  %s\n", m.colorizePrerelease(v.Prerelease)))
	b.WriteString(fmt.Sprintf("  Track:       %s\n", v.Track))
	b.WriteString(fmt.Sprintf("  Hash:        %s\n", v.Hash))
	b.WriteString("\n")

	// Presentation layers
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Presentation Layers:") + "\n")
	b.WriteString(fmt.Sprintf("  Storefront:  %s\n", v.Storefront()))
	b.WriteString(fmt.Sprintf("  Launcher:    %s\n", v.Launcher()))
	b.WriteString(fmt.Sprintf("  Library:     %s\n", v.Library()))
	b.WriteString("\n")

	// Notes if present
	if v.Notes != "" {
		b.WriteString(lipgloss.NewStyle().Bold(true).Render("Notes:") + "\n")
		b.WriteString(fmt.Sprintf("  %s\n", v.Notes))
	}

	return b.String()
}

// colorizeVersion applies color to version string based on prerelease
func (m *Model) colorizeVersion(v *version.Mver) string {
	emoji := presentation.GetPrereleaseEmoji(v.Prerelease)
	versionStr := v.String()

	switch v.Prerelease.Type {
	case version.PrereleaseStable:
		return emoji + " " + stableStyle.Render(versionStr)
	case version.PrereleaseRC:
		return emoji + " " + rcStyle.Render(versionStr)
	case version.PrereleaseBeta:
		return emoji + " " + betaStyle.Render(versionStr)
	case version.PrereleaseAlpha:
		return emoji + " " + alphaStyle.Render(versionStr)
	default:
		return emoji + " " + versionStr
	}
}

// colorizePrerelease applies color to prerelease type
func (m *Model) colorizePrerelease(p version.Prerelease) string {
	prereleaseStr := p.String()

	switch p.Type {
	case version.PrereleaseStable:
		return stableStyle.Render(prereleaseStr)
	case version.PrereleaseRC:
		return rcStyle.Render(prereleaseStr)
	case version.PrereleaseBeta:
		return betaStyle.Render(prereleaseStr)
	case version.PrereleaseAlpha:
		return alphaStyle.Render(prereleaseStr)
	default:
		return prereleaseStr
	}
}

// Run starts the TUI
func Run() error {
	m, err := New()
	if err != nil {
		return err
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("failed to run TUI: %w", err)
	}

	return nil
}
