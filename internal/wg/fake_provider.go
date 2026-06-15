package wg

import (
	"context"
	"time"
)

// FakeProvider returns synthetic peers without needing WireGuard installed. It
// is used by tests and by the --demo mode. Each call to Peers refreshes
// handshake times and grows transfer counters so the demo UI looks live.
type FakeProvider struct {
	calls int
}

// NewFakeProvider builds a demo provider.
func NewFakeProvider() *FakeProvider { return &FakeProvider{} }

// Peers returns a deterministic-but-evolving set of synthetic peers.
func (f *FakeProvider) Peers(ctx context.Context) ([]Peer, error) {
	f.calls++
	now := time.Now()
	step := int64(f.calls)

	peers := []Peer{
		{
			Name:            "bob.van",
			PublicKey:       "aB1cD2eF3gH4iJ5kL6mN7oP8qR9sT0uV1wX2yZ3aB4=",
			Endpoint:        "203.0.113.10:51820",
			AllowedIPs:      []string{"10.0.0.2/32"},
			LatestHandshake: now.Add(-12 * time.Second),
			RxBytes:         1258291 + step*4096,
			TxBytes:         524288 + step*2048,
			Keepalive:       25,
		},
		{
			Name:            "alice.johnson",
			PublicKey:       "bC2dE3fG4hI5jK6lM7nO8pQ9rS0tU1vW2xY3zA4bC5=",
			Endpoint:        "198.51.100.7:48123",
			AllowedIPs:      []string{"10.0.0.3/32", "10.0.0.4/32"},
			LatestHandshake: now.Add(-95 * time.Second),
			RxBytes:         987654321 + step*65536,
			TxBytes:         123456789 + step*16384,
			Keepalive:       0,
		},
		{
			Name:            "carol.smith",
			PublicKey:       "cD3eF4gH5iJ6kL7mN8oP9qR0sT1uV2wX3yZ4aB5cD6=",
			Endpoint:        "192.0.2.55:51820",
			AllowedIPs:      []string{"10.0.0.5/32"},
			LatestHandshake: now.Add(-14 * time.Minute),
			RxBytes:         42_000_000,
			TxBytes:         8_400_000,
			Keepalive:       0,
		},
		{
			Name:            "dave.lee",
			PublicKey:       "dE4fG5hI6jK7lM8nO9pQ0rS1tU2vW3xY4zA5bC6dE7=",
			Endpoint:        "",
			AllowedIPs:      []string{"10.0.0.6/32"},
			LatestHandshake: time.Time{}, // never connected
			RxBytes:         0,
			TxBytes:         0,
			Keepalive:       0,
		},
	}
	return peers, nil
}
