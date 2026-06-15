package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"wgtui/internal/wg"
)

// TestDemoFrameSnapshot renders a full demo frame and logs it. Run with
//
//	go test ./internal/ui -run DemoFrameSnapshot -v
//
// to eyeball the layout. It also asserts every demo peer name appears.
func TestDemoFrameSnapshot(t *testing.T) {
	m := New(wg.NewFakeProvider(), "demo")
	sized, _ := m.Update(tea.WindowSizeMsg{Width: 92, Height: 20})
	m = sized.(Model)

	cmd := m.fetch()
	msg := cmd() // peersMsg from the fake provider
	loaded, _ := m.Update(msg)
	m = loaded.(Model)

	view := m.View()
	t.Logf("\n%s", view)

	for _, name := range []string{"alice.johnson", "bob.van", "carol.smith", "dave.lee"} {
		if !strings.Contains(view, name) {
			t.Errorf("rendered frame missing peer %q", name)
		}
	}
	for _, label := range []string{"online", "offline", "never"} {
		if !strings.Contains(view, label) {
			t.Errorf("rendered frame missing status %q", label)
		}
	}
}
