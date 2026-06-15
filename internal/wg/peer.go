// Package wg models WireGuard peers and provides ways to read their state.
package wg

import "time"

// Status describes a peer's connection state, derived from handshake age.
type Status int

const (
	// StatusNever means the peer has never completed a handshake.
	StatusNever Status = iota
	// StatusOnline means a handshake occurred within the online threshold.
	StatusOnline
	// StatusOffline means the last handshake is older than the threshold.
	StatusOffline
)

// OnlineThreshold is the maximum age of a handshake for a peer to count as online.
const OnlineThreshold = 3 * time.Minute

// Peer is a single WireGuard peer joined with its config-derived name.
type Peer struct {
	Name            string    // from the "# name" comment in the config
	PublicKey       string    // base64 public key
	Endpoint        string    // remote ip:port, may be empty
	AllowedIPs      []string  // configured allowed IP ranges
	LatestHandshake time.Time // zero value means never
	RxBytes         int64     // bytes received from the peer
	TxBytes         int64     // bytes sent to the peer
	Keepalive       int       // persistent keepalive in seconds, 0 if off
}

// Status reports the peer's connection state relative to now.
func (p Peer) Status(now time.Time) Status {
	if p.LatestHandshake.IsZero() {
		return StatusNever
	}
	if now.Sub(p.LatestHandshake) <= OnlineThreshold {
		return StatusOnline
	}
	return StatusOffline
}
