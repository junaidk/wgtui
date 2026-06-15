package wg

import (
	"os"
	"testing"
)

func TestParseDump(t *testing.T) {
	data, err := os.ReadFile("../../testdata/wg0.dump")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	peers, err := parseDump(string(data))
	if err != nil {
		t.Fatalf("parseDump: %v", err)
	}
	if len(peers) != 3 {
		t.Fatalf("got %d peers, want 3 (interface line must be skipped)", len(peers))
	}

	first := peers[0]
	if first.PublicKey != "aB1cD2eF3gH4iJ5kL6mN7oP8qR9sT0uV1wX2yZ3aB4=" {
		t.Errorf("pubkey = %q", first.PublicKey)
	}
	if first.Endpoint != "203.0.113.10:51820" {
		t.Errorf("endpoint = %q", first.Endpoint)
	}
	if got := []string{"10.0.0.2/32"}; !equalStrings(first.AllowedIPs, got) {
		t.Errorf("allowedIPs = %v, want %v", first.AllowedIPs, got)
	}
	if first.LatestHandshake.Unix() != 1700000000 {
		t.Errorf("handshake = %v", first.LatestHandshake.Unix())
	}
	if first.RxBytes != 1258291 || first.TxBytes != 524288 {
		t.Errorf("rx/tx = %d/%d", first.RxBytes, first.TxBytes)
	}
	if first.Keepalive != 25 {
		t.Errorf("keepalive = %d, want 25", first.Keepalive)
	}

	second := peers[1]
	if got := []string{"10.0.0.3/32", "10.0.0.4/32"}; !equalStrings(second.AllowedIPs, got) {
		t.Errorf("second allowedIPs = %v, want %v", second.AllowedIPs, got)
	}
	if second.Keepalive != 0 {
		t.Errorf("off keepalive should be 0, got %d", second.Keepalive)
	}

	never := peers[2]
	if !never.LatestHandshake.IsZero() {
		t.Errorf("handshake 0 should be zero time, got %v", never.LatestHandshake)
	}
	if never.Endpoint != "" {
		t.Errorf("(none) endpoint should be empty, got %q", never.Endpoint)
	}
}

func TestParseDumpToleratesBlankAndShortLines(t *testing.T) {
	const dump = "IFACEKEY\t(none)\t51820\toff\n\nGOODKEY\t(none)\t1.2.3.4:5\t10.0.0.9/32\t0\t0\t0\toff\nshort\tline\n"
	peers, err := parseDump(dump)
	if err != nil {
		t.Fatalf("parseDump: %v", err)
	}
	if len(peers) != 1 {
		t.Fatalf("got %d peers, want 1", len(peers))
	}
	if peers[0].PublicKey != "GOODKEY" {
		t.Errorf("pubkey = %q", peers[0].PublicKey)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
