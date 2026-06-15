package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"wgtui/internal/wg"
)

// columns defines the table layout. Widths are tuned for a typical terminal and
// are adjusted to fill the available width at render time.
func columns() []table.Column {
	return []table.Column{
		{Title: "Name", Width: 18},
		{Title: "Status", Width: 12},
		{Title: "Endpoint", Width: 22},
		{Title: "Handshake", Width: 12},
		{Title: "Transfer (↓rx / ↑tx)", Width: 24},
	}
}

// peerRow renders a peer as a table row, ordered to match columns().
func peerRow(p wg.Peer, now time.Time) table.Row {
	return table.Row{
		nameCell(p),
		statusCell(p.Status(now)),
		endpointCell(p.Endpoint),
		formatHandshake(p.LatestHandshake, now),
		fmt.Sprintf("↓%s ↑%s", formatBytes(p.RxBytes), formatBytes(p.TxBytes)),
	}
}

func nameCell(p wg.Peer) string {
	if p.Name != "" {
		return p.Name
	}
	// Fall back to a short prefix of the public key so the row is identifiable.
	key := p.PublicKey
	if len(key) > 10 {
		key = key[:10] + "…"
	}
	return key
}

func endpointCell(endpoint string) string {
	if endpoint == "" {
		return "—"
	}
	return endpoint
}

func statusCell(s wg.Status) string {
	// Use one consistent marker glyph for every state so the cells align; color
	// and the text label distinguish them.
	switch s {
	case wg.StatusOnline:
		return onlineStyle.Render("● online")
	case wg.StatusOffline:
		return offlineStyle.Render("● offline")
	default:
		return neverStyle.Render("● never")
	}
}

// formatHandshake renders a handshake time as a compact relative age.
func formatHandshake(t, now time.Time) string {
	if t.IsZero() {
		return "never"
	}
	d := now.Sub(t)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours())/24)
	}
}

// formatBytes renders a byte count in binary (IEC) units.
func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
