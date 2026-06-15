// Package ui implements the Bubble Tea terminal interface for wgtui.
package ui

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"wgtui/internal/wg"
)

// refreshInterval is how often the table polls the provider.
const refreshInterval = 2 * time.Second

// fetchTimeout bounds a single provider call.
const fetchTimeout = 5 * time.Second

// chromeHeight is the number of lines used by the header, help, and table
// border, reserved when sizing the table to the terminal.
const chromeHeight = 6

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
	peers      []wg.Peer
	err        error
	lastUpdate time.Time
	width      int
	height     int
}

// New builds a Model bound to a provider and interface.
func New(provider wg.Provider, iface string) Model {
	return Model{provider: provider, iface: iface, width: 92, height: 20}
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
		}
		return m, nil
	}

	return m, nil
}

// View renders the full screen.
func (m Model) View() string {
	now := time.Now()

	title := titleStyle.Render(fmt.Sprintf(" WireGuard · %s ", m.iface))
	updated := "updating…"
	if !m.lastUpdate.IsZero() {
		updated = "updated " + formatHandshake(m.lastUpdate, now)
	}
	header := lipgloss.JoinHorizontal(
		lipgloss.Center,
		title,
		metaStyle.Render(fmt.Sprintf("  %d peers  ·  %s", len(m.peers), updated)),
	)

	body := m.renderTable(now)

	status := ""
	if m.err != nil {
		status = errorStyle.Render("⚠ " + m.err.Error())
	}
	help := helpStyle.Render("r refresh · q quit")

	parts := []string{header, body}
	if status != "" {
		parts = append(parts, status)
	}
	parts = append(parts, help)
	return lipgloss.JoinVertical(lipgloss.Left, parts...) + "\n"
}

// renderTable builds the peer table with per-status color via StyleFunc.
func (m Model) renderTable(now time.Time) string {
	peers := m.peers

	rows := make([][]string, 0, len(peers))
	for _, p := range peers {
		rows = append(rows, peerRow(p, now))
	}

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(borderStyle).
		Headers(headers()...).
		Rows(rows...).
		Width(m.width).
		Wrap(false).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			if col == colStatus && row >= 0 && row < len(peers) {
				return statusStyle(peers[row].Status(now)).Padding(0, 1)
			}
			return cellStyle
		})

	if h := m.height - chromeHeight; h > 0 {
		t = t.Height(h)
	}
	return t.Render()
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
