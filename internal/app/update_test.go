package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestQuitWithQ(t *testing.T) {
	m := New()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("expected quit command, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg, got %T", msg)
	}
}

func TestArrowNavigationMovesNoteSelection(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 0
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	got := m2.(Model)
	if got.selectedNote != 1 {
		t.Fatalf("expected selectedNote 1, got %d", got.selectedNote)
	}
}

func TestEnterOpensDetailAndEscReturns(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := m2.(Model)
	if got.view != ViewDetail {
		t.Fatalf("expected ViewDetail, got %v", got.view)
	}
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyEsc})
	back := m3.(Model)
	if back.view != ViewDashboard {
		t.Fatalf("expected ViewDashboard, got %v", back.view)
	}
}
