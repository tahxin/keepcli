package app

import (
	"strings"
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

func TestDashboardViewContainsCoreSections(t *testing.T) {
	m := New()
	m.width = 100
	m.height = 30
	out := m.View()
	for _, want := range []string{"KEEPCLI", "Notes", "Pinned", "Reminders", "Labels", "Archive", "Trash"} {
		if !strings.Contains(out, want) {
			t.Fatalf("view missing %q", want)
		}
	}
}

func TestHelpViewContainsShortcuts(t *testing.T) {
	m := New()
	m.view = ViewHelp
	out := m.View()
	for _, want := range []string{"Enter", "Esc", "q", "?"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help missing %q", want)
		}
	}
}

func TestQDoesNotQuitInHelpView(t *testing.T) {
	m := New()
	m.view = ViewHelp
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd != nil {
		msg := cmd()
		if _, ok := msg.(tea.QuitMsg); ok {
			t.Fatal("did not expect quit in help view")
		}
	}
}

func TestSelectionStaysInBounds(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = len(m.notes) - 1
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	got := m2.(Model)
	if got.selectedNote != len(got.notes)-1 {
		t.Fatalf("expected selection to clamp, got %d", got.selectedNote)
	}
}

func TestDetailViewUntitledFallback(t *testing.T) {
	m := New()
	m.view = ViewDetail
	m.notes = []Note{{Title: "", Content: "body"}}
	m.selectedNote = 0
	out := m.View()
	if !strings.Contains(out, "Untitled note") {
		t.Fatalf("expected untitled fallback, got: %q", out)
	}
}

func TestSmallWindowDoesNotPanic(t *testing.T) {
	m := New()
	m.width = 10
	m.height = 5
	_ = m.View()
	m.view = ViewHelp
	_ = m.View()
	m.view = ViewDetail
	_ = m.View()
}
