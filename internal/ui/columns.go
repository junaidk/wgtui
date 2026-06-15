package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"wgtui/internal/wg"
)

// Column indices, shared by header/row builders and the table StyleFunc.
const (
	colName = iota
	colStatus
	colEndpoint
	colAllowedIPs
	colHandshake
	colTransfer
)

// headers returns the table header labels, ordered by column index.
func headers() []string {
	return []string{"Name", "Status", "Endpoint", "Allowed IPs", "Handshake", "Transfer (↓rx / ↑tx)"}
}

// peerRow renders a peer as plain-text cells, ordered to match headers().
// Color is applied separately by the table StyleFunc so that cell truncation
// stays correct.
func peerRow(p wg.Peer, now time.Time) []string {
	return []string{
		nameCell(p),
		statusText(p.Status(now)),
		endpointCell(p.Endpoint),
		allowedIPsCell(p.AllowedIPs),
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

func allowedIPsCell(ips []string) string {
	if len(ips) == 0 {
		return "—"
	}
	return strings.Join(ips, ", ")
}

// statusText is the plain-text status label. The marker glyph is identical for
// every state so the column aligns; color (applied via statusStyle) and the
// word distinguish them.
func statusText(s wg.Status) string {
	switch s {
	case wg.StatusOnline:
		return "● online"
	case wg.StatusOffline:
		return "● offline"
	default:
		return "● never"
	}
}

// statusStyle returns the color style for a status, applied by the table's
// StyleFunc.
func statusStyle(s wg.Status) lipgloss.Style {
	switch s {
	case wg.StatusOnline:
		return onlineStyle
	case wg.StatusOffline:
		return offlineStyle
	default:
		return neverStyle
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
