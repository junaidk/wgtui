package wg

import (
	"bufio"
	"io"
	"os"
	"strings"
)

// parseConfig reads a WireGuard config and returns a map of public key -> name.
//
// A peer's name is the "# name" comment that appears within its [Peer] block,
// immediately associated with the block's PublicKey. Comments outside a peer
// block, or section headers, do not contribute names.
func parseConfig(r io.Reader) (map[string]string, error) {
	names := make(map[string]string)
	pending := "" // last comment seen within the current section

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "["):
			// New section: any pending comment belonged to the previous one.
			pending = ""
		case strings.HasPrefix(line, "#"):
			pending = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		default:
			if key, ok := configKey(line); ok && key == "PublicKey" {
				if pubkey := configValue(line); pubkey != "" && pending != "" {
					names[pubkey] = pending
				}
				pending = ""
			}
		}
	}
	return names, sc.Err()
}

// loadConfigNames reads names from a config file path. A missing file is not an
// error: it just means no names are available.
func loadConfigNames(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	defer f.Close()
	return parseConfig(f)
}

// configKey returns the key of a "Key = Value" line.
func configKey(line string) (string, bool) {
	k, _, ok := strings.Cut(line, "=")
	if !ok {
		return "", false
	}
	return strings.TrimSpace(k), true
}

// configValue returns the value of a "Key = Value" line.
func configValue(line string) string {
	_, v, ok := strings.Cut(line, "=")
	if !ok {
		return ""
	}
	return strings.TrimSpace(v)
}
