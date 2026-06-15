package ui

import "github.com/charmbracelet/lipgloss"

// Color palette for the TUI.
var (
	colorAccent  = lipgloss.Color("#7D56F4") // headers / borders
	colorOnline  = lipgloss.Color("#43BF6D") // green
	colorOffline = lipgloss.Color("#D9A441") // amber
	colorMuted   = lipgloss.Color("#6C6C6C") // grey
	colorError   = lipgloss.Color("#E84855") // red
)

var (
	onlineStyle  = lipgloss.NewStyle().Foreground(colorOnline)
	offlineStyle = lipgloss.NewStyle().Foreground(colorOffline)
	neverStyle   = lipgloss.NewStyle().Foreground(colorMuted)

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(colorAccent).
			Bold(true).
			Padding(0, 1)

	metaStyle = lipgloss.NewStyle().Foreground(colorMuted)

	errorStyle = lipgloss.NewStyle().Foreground(colorError).Bold(true)

	helpStyle = lipgloss.NewStyle().Foreground(colorMuted)

	// Table cell styling for lipgloss/table.
	cellStyle   = lipgloss.NewStyle().Padding(0, 1)
	headerStyle = cellStyle.Foreground(colorAccent).Bold(true)
	borderStyle = lipgloss.NewStyle().Foreground(colorAccent)
)
