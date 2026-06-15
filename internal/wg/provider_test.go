package wg

import (
	"context"
	"testing"
)

func TestJoinNamesAttachesAndSorts(t *testing.T) {
	peers := []Peer{
		{PublicKey: "KEY_Z"},
		{PublicKey: "KEY_A"},
		{PublicKey: "KEY_NONAME"},
	}
	names := map[string]string{"KEY_Z": "zeta", "KEY_A": "alpha"}

	got := joinNames(peers, names)

	if got[0].Name != "alpha" || got[1].Name != "zeta" {
		t.Errorf("named peers should sort first by name, got %q then %q", got[0].Name, got[1].Name)
	}
	if got[2].Name != "" || got[2].PublicKey != "KEY_NONAME" {
		t.Errorf("unnamed peer should sort last, got %+v", got[2])
	}
}

func TestFakeProviderReturnsPeers(t *testing.T) {
	p := NewFakeProvider()
	peers, err := p.Peers(context.Background())
	if err != nil {
		t.Fatalf("Peers: %v", err)
	}
	if len(peers) == 0 {
		t.Fatal("fake provider returned no peers")
	}
	if peers[0].Name == "" {
		t.Errorf("expected named peers from fake provider")
	}
}
