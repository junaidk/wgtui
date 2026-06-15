package wg

import (
	"strings"
	"testing"
)

func TestParseConfig(t *testing.T) {
	const cfg = `[Interface]
PrivateKey = SECRET
ListenPort = 51820

[Peer]
# bob.vandermeer
PublicKey = KEY_BOB

[Peer]
# alice.johnson
PublicKey = KEY_ALICE

[Peer]
PublicKey = KEY_NONAME
`
	got, err := parseConfig(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}

	want := map[string]string{
		"KEY_BOB":   "bob.vandermeer",
		"KEY_ALICE": "alice.johnson",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("name for %q = %q, want %q", k, got[k], v)
		}
	}
	if _, ok := got["KEY_NONAME"]; ok {
		t.Errorf("peer without comment should have no name, got %q", got["KEY_NONAME"])
	}
}

func TestParseConfigIgnoresStrayComments(t *testing.T) {
	// A comment not directly preceding a PublicKey must not leak into the next peer.
	const cfg = `# top of file note
[Peer]
PublicKey = KEY_A

# stray note between peers
[Peer]
# real.name
PublicKey = KEY_B
`
	got, err := parseConfig(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if _, ok := got["KEY_A"]; ok {
		t.Errorf("KEY_A should be unnamed, got %q", got["KEY_A"])
	}
	if got["KEY_B"] != "real.name" {
		t.Errorf("KEY_B name = %q, want real.name", got["KEY_B"])
	}
}
