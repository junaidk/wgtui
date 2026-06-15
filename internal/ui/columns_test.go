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
		LatestHandshake: now.Add(-10 * time.Second),
		RxBytes:         1258291,
		TxBytes:         524288,
	}
	row := peerRow(p, now)
	if row[0] != "bob.vandermeer" {
		t.Errorf("name cell = %q", row[0])
	}
	if row[2] != "203.0.113.10:51820" {
		t.Errorf("endpoint cell = %q", row[2])
	}
	if row[3] != "10s ago" {
		t.Errorf("handshake cell = %q", row[3])
	}
	if row[4] != "↓1.2 MiB ↑512.0 KiB" {
		t.Errorf("transfer cell = %q", row[4])
	}
}

func TestPeerRowUnnamedAndNever(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	p := wg.Peer{PublicKey: "aB1cD2eF3gH4=", Endpoint: ""}
	row := peerRow(p, now)
	if row[0] == "" {
		t.Errorf("unnamed peer should fall back to a key label, got empty")
	}
	if row[2] != "—" {
		t.Errorf("empty endpoint should render as dash, got %q", row[2])
	}
	if row[3] != "never" {
		t.Errorf("zero handshake should render never, got %q", row[3])
	}
}
