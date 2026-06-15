package wg

import (
	"context"
	"fmt"
	"os/exec"
)

// CommandProvider reads live WireGuard state by shelling out to the `wg` binary
// and reading the interface's config file for peer names.
type CommandProvider struct {
	Iface      string // interface name, e.g. "wg0"
	ConfigPath string // path to the .conf file for name lookups
}

// NewCommandProvider builds a provider for the given interface. If configPath is
// empty it defaults to /etc/wireguard/<iface>.conf.
func NewCommandProvider(iface, configPath string) *CommandProvider {
	if configPath == "" {
		configPath = fmt.Sprintf("/etc/wireguard/%s.conf", iface)
	}
	return &CommandProvider{Iface: iface, ConfigPath: configPath}
}

// Peers runs `wg show <iface> dump`, parses it, and joins config names.
func (p *CommandProvider) Peers(ctx context.Context) ([]Peer, error) {
	out, err := exec.CommandContext(ctx, "wg", "show", p.Iface, "dump").Output()
	if err != nil {
		return nil, fmt.Errorf("wg show %s: %w", p.Iface, err)
	}
	peers, err := parseDump(string(out))
	if err != nil {
		return nil, err
	}
	names, err := loadConfigNames(p.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", p.ConfigPath, err)
	}
	return joinNames(peers, names), nil
}
