// Package ui implements the Bubble Tea terminal interface for wgtui.
package ui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"wgtui/internal/wg"
)

// refreshInterval is how often the table polls the provider.
const refreshInterval = 2 * time.Second

// fetchTimeout bounds a single provider call.
const fetchTimeout = 5 * time.Second

// Messages exchanged inside the Bubble Tea loop.
type (
	tickMsg  time.Time
	peersMsg struct {
		peers []wg.Peer
		err   error
	}
)

// Model is the application state for the TUI.
type Model struct {
	provider   wg.Provider
	iface      string
	table      table.Model
	peers      []wg.Peer
	err        error
	lastUpdate time.Time
	width      int
	height     int
}

// New builds a Model bound to a provider and interface.
func New(provider wg.Provider, iface string) Model {
	t := table.New(
		table.WithColumns(columns()),
		table.WithFocused(true),
		table.WithHeight(12),
	)
	t.SetStyles(tableStyles())
	return Model{provider: provider, iface: iface, table: t}
}

// Init starts the first fetch and the refresh ticker.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.fetch(), tick())
}

// Update handles messages and keystrokes.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resizeTable()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			return m, m.fetch()
		}

	case tickMsg:
		// Schedule the next tick and fetch fresh data.
		return m, tea.Batch(m.fetch(), tick())

	case peersMsg:
		m.lastUpdate = time.Now()
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
			m.peers = msg.peers
			m.refreshRows()
		}
		return m, nil
	}

	// Delegate remaining messages (e.g. navigation keys) to the table.
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// View renders the full screen.
func (m Model) View() string {
	now := time.Now()

	title := titleStyle.Render(fmt.Sprintf(" WireGuard · %s ", m.iface))
	updated := "updating…"
	if !m.lastUpdate.IsZero() {
		updated = "updated " + formatHandshake(m.lastUpdate, now)
	}
	count := fmt.Sprintf("%d peers", len(m.peers))
	header := lipgloss.JoinHorizontal(
		lipgloss.Center,
		title,
		metaStyle.Render(fmt.Sprintf("  %s  ·  %s", count, updated)),
	)

	body := borderStyle.Render(m.table.View())

	status := ""
	if m.err != nil {
		status = errorStyle.Render("⚠ " + m.err.Error())
	}
	help := helpStyle.Render("↑/↓ navigate · r refresh · q quit")

	parts := []string{header, body}
	if status != "" {
		parts = append(parts, status)
	}
	parts = append(parts, help)
	return lipgloss.JoinVertical(lipgloss.Left, parts...) + "\n"
}

// refreshRows rebuilds table rows from the current peers.
func (m *Model) refreshRows() {
	now := time.Now()
	rows := make([]table.Row, 0, len(m.peers))
	for _, p := range m.peers {
		rows = append(rows, peerRow(p, now))
	}
	m.table.SetRows(rows)
}

// resizeTable adapts the table to the terminal size, distributing extra width
// to the flexible columns (Name, Endpoint).
func (m *Model) resizeTable() {
	if m.width <= 0 {
		return
	}
	if m.height > 6 {
		m.table.SetHeight(m.height - 6)
	}
}

// fetch returns a command that loads peers from the provider.
func (m Model) fetch() tea.Cmd {
	provider := m.provider
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		peers, err := provider.Peers(ctx)
		return peersMsg{peers: peers, err: err}
	}
}

// tick returns a command that fires a tickMsg after the refresh interval.
func tick() tea.Cmd {
	return tea.Tick(refreshInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
