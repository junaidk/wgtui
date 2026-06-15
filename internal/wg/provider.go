package wg

import (
	"context"
	"sort"
)

// Provider supplies the current set of peers for an interface. It decouples the
// UI from the data source so the app can run against real WireGuard state or a
// fake one in tests and demos.
type Provider interface {
	Peers(ctx context.Context) ([]Peer, error)
}

// joinNames attaches config-derived names to peers, matched by public key, and
// sorts the result by name (named peers first) for stable display.
func joinNames(peers []Peer, names map[string]string) []Peer {
	for i := range peers {
		if name, ok := names[peers[i].PublicKey]; ok {
			peers[i].Name = name
		}
	}
	sort.SliceStable(peers, func(i, j int) bool {
		a, b := peers[i], peers[j]
		switch {
		case a.Name != "" && b.Name == "":
			return true
		case a.Name == "" && b.Name != "":
			return false
		case a.Name != b.Name:
			return a.Name < b.Name
		default:
			return a.PublicKey < b.PublicKey
		}
	})
	return peers
}
