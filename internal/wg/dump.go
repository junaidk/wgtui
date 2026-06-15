package wg

import (
	"strconv"
	"strings"
	"time"
)

// parseDump parses the output of `wg show <iface> dump`.
//
// The first line describes the interface itself and is skipped. Each remaining
// line is a peer with tab-separated fields:
//
//	public-key  preshared-key  endpoint  allowed-ips  latest-handshake  rx  tx  keepalive
//
// "(none)" placeholders, a handshake of 0 (never), and "off" keepalive are
// normalized. Malformed or short lines are skipped rather than failing.
func parseDump(out string) ([]Peer, error) {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	var peers []Peer
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue // interface line or blank
		}
		f := strings.Split(line, "\t")
		if len(f) < 8 {
			continue
		}
		peers = append(peers, Peer{
			PublicKey:       f[0],
			Endpoint:        none(f[2]),
			AllowedIPs:      parseAllowedIPs(f[3]),
			LatestHandshake: parseHandshake(f[4]),
			RxBytes:         parseInt(f[5]),
			TxBytes:         parseInt(f[6]),
			Keepalive:       parseKeepalive(f[7]),
		})
	}
	return peers, nil
}

// none maps WireGuard's "(none)" placeholder to an empty string.
func none(s string) string {
	if s == "(none)" {
		return ""
	}
	return s
}

func parseAllowedIPs(s string) []string {
	if s == "" || s == "(none)" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseHandshake(s string) time.Time {
	sec := parseInt(s)
	if sec == 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0)
}

func parseKeepalive(s string) int {
	if s == "off" {
		return 0
	}
	return int(parseInt(s))
}

func parseInt(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}
