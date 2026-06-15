package ui

import (
	"testing"
	"time"

	"wgtui/internal/wg"
)

func TestFormatBytes(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KiB"},
		{1536, "1.5 KiB"},
		{1258291, "1.2 MiB"},
		{987654321, "941.9 MiB"},
	}
	for _, c := range cases {
		if got := formatBytes(c.in); got != c.want {
			t.Errorf("formatBytes(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFormatHandshake(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	cases := []struct {
		name string
		ts   time.Time
		want string
	}{
		{"never", time.Time{}, "never"},
		{"seconds", now.Add(-25 * time.Second), "25s ago"},
		{"minutes", now.Add(-3 * time.Minute), "3m ago"},
		{"hours", now.Add(-2 * time.Hour), "2h ago"},
		{"days", now.Add(-50 * time.Hour), "2d ago"},
	}
	for _, c := range cases {
		if got := formatHandshake(c.ts, now); got != c.want {
			t.Errorf("%s: formatHandshake = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestPeerRow(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	p := wg.Peer{
		Name:            "bob.vandermeer",
		Endpoint:        "203.0.113.10:51820",
		AllowedIPs:      []string{"10.0.0.2/32", "10.0.0.3/32"},
		LatestHandshake: now.Add(-10 * time.Second),
		RxBytes:         1258291,
		TxBytes:         524288,
	}
	row := peerRow(p, now)
	if row[colName] != "bob.vandermeer" {
		t.Errorf("name cell = %q", row[colName])
	}
	if row[colEndpoint] != "203.0.113.10:51820" {
		t.Errorf("endpoint cell = %q", row[colEndpoint])
	}
	if row[colAllowedIPs] != "10.0.0.2/32, 10.0.0.3/32" {
		t.Errorf("allowed IPs cell = %q", row[colAllowedIPs])
	}
	if row[colHandshake] != "10s ago" {
		t.Errorf("handshake cell = %q", row[colHandshake])
	}
	if row[colTransfer] != "↓1.2 MiB ↑512.0 KiB" {
		t.Errorf("transfer cell = %q", row[colTransfer])
	}
}

func TestPeerRowUnnamedAndNever(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	p := wg.Peer{PublicKey: "aB1cD2eF3gH4=", Endpoint: ""}
	row := peerRow(p, now)
	if row[colName] == "" {
		t.Errorf("unnamed peer should fall back to a key label, got empty")
	}
	if row[colEndpoint] != "—" {
		t.Errorf("empty endpoint should render as dash, got %q", row[colEndpoint])
	}
	if row[colAllowedIPs] != "—" {
		t.Errorf("empty allowed IPs should render as dash, got %q", row[colAllowedIPs])
	}
	if row[colHandshake] != "never" {
		t.Errorf("zero handshake should render never, got %q", row[colHandshake])
	}
}
