// Command wgtui is a terminal UI for monitoring WireGuard peers.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"wgtui/internal/ui"
	"wgtui/internal/wg"
)

func main() {
	var (
		iface   = flag.String("i", "wg0", "WireGuard interface to monitor")
		config  = flag.String("config", "", "path to the interface config file (default /etc/wireguard/<iface>.conf)")
		demo    = flag.Bool("demo", false, "use synthetic data; runs without WireGuard installed")
	)
	flag.Parse()

	var provider wg.Provider
	if *demo {
		provider = wg.NewFakeProvider()
	} else {
		provider = wg.NewCommandProvider(*iface, *config)
	}

	name := *iface
	if *demo {
		name = "demo"
	}

	p := tea.NewProgram(ui.New(provider, name), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "wgtui:", err)
		os.Exit(1)
	}
}
