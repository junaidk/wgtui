package ui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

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

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent)
)

// tableStyles returns the styling for the bubbles table component.
func tableStyles() table.Styles {
	s := table.DefaultStyles()
	s.Header = s.Header.
		Foreground(colorAccent).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(colorAccent).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(colorAccent).
		Bold(false)
	return s
}
