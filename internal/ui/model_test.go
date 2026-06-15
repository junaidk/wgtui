package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"wgtui/internal/wg"
)

func TestUpdatePeersMsgPopulatesRows(t *testing.T) {
	m := New(wg.NewFakeProvider(), "wg0")

	msg := peersMsg{peers: []wg.Peer{
		{Name: "bob", Endpoint: "1.2.3.4:5", LatestHandshake: time.Now()},
		{Name: "alice"},
	}}
	updated, _ := m.Update(msg)
	m = updated.(Model)

	if len(m.peers) != 2 {
		t.Fatalf("got %d peers, want 2", len(m.peers))
	}
	view := m.View()
	if !strings.Contains(view, "bob") || !strings.Contains(view, "alice") {
		t.Errorf("rendered table should contain both peers, got:\n%s", view)
	}
	if m.err != nil {
		t.Errorf("unexpected error: %v", m.err)
	}
}

func TestUpdatePeersMsgError(t *testing.T) {
	m := New(wg.NewFakeProvider(), "wg0")
	updated, _ := m.Update(peersMsg{err: errors.New("wg not found")})
	m = updated.(Model)

	if m.err == nil {
		t.Fatal("expected error to be stored")
	}
	if !strings.Contains(m.View(), "wg not found") {
		t.Errorf("error should render in view, got:\n%s", m.View())
	}
}

func TestUpdateQuitKey(t *testing.T) {
	m := New(wg.NewFakeProvider(), "wg0")
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("q should return a command")
	}
	if msg := cmd(); msg == nil {
		t.Error("quit command should produce a message")
	}
}

func TestViewShowsInterfaceAndHelp(t *testing.T) {
	m := New(wg.NewFakeProvider(), "wg-test")
	view := m.View()
	if !strings.Contains(view, "wg-test") {
		t.Errorf("view should show interface name")
	}
	if !strings.Contains(view, "q quit") {
		t.Errorf("view should show help line")
	}
}
