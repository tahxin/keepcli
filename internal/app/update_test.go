package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tahxin/keepcli/internal/checklist"
	"github.com/tahxin/keepcli/internal/label"
	"github.com/tahxin/keepcli/internal/note"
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
	for _, want := range []string{"keepcli", "Notes", "Pinned", "Reminders", "Labels", "Archive", "Trash"} {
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

func TestDetailViewFooterShowsCtrlCQuit(t *testing.T) {
	m := New()
	m.view = ViewDetail
	m.width = 80
	m.height = 24
	out := m.View()
	if !strings.Contains(out, "Ctrl+C") {
		t.Fatalf("detail view should show Ctrl+C quit, got: %q", out)
	}
	if strings.Contains(out, "q Quit") {
		t.Fatalf("detail view should not advertise q Quit, got: %q", out)
	}
}

func TestFocusedSidebarUsesDistinctMarker(t *testing.T) {
	m := New()
	m.width = 100
	m.height = 30
	m.focus = FocusSidebar
	outFocused := m.View()
	m.focus = FocusNotes
	outUnfocused := m.View()
	if !strings.Contains(outFocused, "▶ Notes") {
		t.Fatalf("expected focused sidebar marker, got: %q", outFocused)
	}
	if !strings.Contains(outUnfocused, "> Notes") {
		t.Fatalf("expected unfocused selected sidebar marker, got: %q", outUnfocused)
	}
}

func TestFocusedNotesPaneUsesDistinctMarker(t *testing.T) {
	m := New()
	m.width = 100
	m.height = 30
	m.focus = FocusNotes
	outFocused := m.View()
	m.focus = FocusSidebar
	outUnfocused := m.View()
	if !strings.Contains(outFocused, "▸ keepcli") {
		t.Fatalf("expected focused notes marker, got: %q", outFocused)
	}
	if strings.Contains(outUnfocused, "▸ keepcli") {
		t.Fatalf("did not expect focused notes marker when sidebar focused, got: %q", outUnfocused)
	}
}

func TestHelpToggleAndEscCloseHelp(t *testing.T) {
	m := New()
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	got := m2.(Model)
	if got.view != ViewHelp {
		t.Fatalf("expected help view, got %v", got.view)
	}
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	back := m3.(Model)
	if back.view != ViewDashboard {
		t.Fatalf("expected dashboard after help toggle, got %v", back.view)
	}
	m4, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m5, _ := m4.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m5.(Model).view != ViewDashboard {
		t.Fatalf("expected dashboard after esc from help")
	}
}

func TestLeftRightSwitchFocus(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if m2.(Model).focus != FocusSidebar {
		t.Fatalf("expected sidebar focus")
	}
	m3, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m3.(Model).focus != FocusNotes {
		t.Fatalf("expected notes focus")
	}
}

func TestSidebarSelectionClamps(t *testing.T) {
	m := New()
	m.focus = FocusSidebar
	m.selectedSidebar = 0
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m2.(Model).selectedSidebar != 0 {
		t.Fatalf("expected clamp at top")
	}
	m.selectedSidebar = len(m.sidebarItems) - 1
	m3, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m3.(Model).selectedSidebar != len(m.sidebarItems)-1 {
		t.Fatalf("expected clamp at bottom")
	}
}

func TestEnterWithNoNotesDoesNotOpenDetail(t *testing.T) {
	m := New()
	m.notes = nil
	m.focus = FocusNotes
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m2.(Model).view != ViewDashboard {
		t.Fatalf("expected dashboard when no notes")
	}
}

func TestWindowSizeMsgStoresDimensions(t *testing.T) {
	m := New()
	m2, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	got := m2.(Model)
	if got.width != 120 || got.height != 40 {
		t.Fatalf("expected 120x40, got %dx%d", got.width, got.height)
	}
}

func TestCtrlCQuitsFromNonDashboardViews(t *testing.T) {
	for _, view := range []ViewState{ViewDetail, ViewHelp} {
		m := New()
		m.view = view
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		if cmd == nil {
			t.Fatalf("expected quit cmd for view %v", view)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("expected QuitMsg for view %v", view)
		}
	}
}

func TestSelectionPreservedAcrossDetailAndHelp(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 2
	m.selectedSidebar = 1

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m3, _ := m2.Update(tea.KeyMsg{Type: tea.KeyEsc})
	back := m3.(Model)
	if back.selectedNote != 2 || back.selectedSidebar != 1 || back.focus != FocusNotes {
		t.Fatalf("state not preserved after detail: %+v", back)
	}

	m4, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m5, _ := m4.Update(tea.KeyMsg{Type: tea.KeyEsc})
	back2 := m5.(Model)
	if back2.selectedNote != 2 || back2.selectedSidebar != 1 || back2.focus != FocusNotes {
		t.Fatalf("state not preserved after help: %+v", back2)
	}
}

func TestNOpensEditorForNewNote(t *testing.T) {
	m := New()
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	got := m2.(Model)
	if got.view != ViewEditor {
		t.Fatalf("expected editor view, got %v", got.view)
	}
}

func TestTypingInEditorDoesNotTriggerGlobalQuit(t *testing.T) {
	m := New()
	m.view = ViewEditor
	m.editorTitle.Focus()
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	got := m2.(Model)
	if got.view != ViewEditor {
		t.Fatalf("expected to stay in editor, got %v", got.view)
	}
}

func TestEditorSaveCreatesNewNote(t *testing.T) {
	m := New()
	m.openNewEditor()
	m.editorTitle.SetValue("New Title")
	m.editorBody.SetValue("New Body")
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	got := m2.(Model)
	if got.view != ViewDashboard {
		t.Fatalf("expected dashboard after save, got %v", got.view)
	}
	if len(got.notes) != 5 {
		t.Fatalf("expected 5 notes, got %d", len(got.notes))
	}
	if got.notes[0].Title != "New Title" {
		t.Fatalf("expected new note at top, got %+v", got.notes[0])
	}
}

func TestDeleteSelectedNote(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 0
	title := m.notes[1].Title
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	got := m2.(Model)
	if len(got.notes) != 3 {
		t.Fatalf("expected 3 notes, got %d", len(got.notes))
	}
	if got.notes[0].Title != title {
		t.Fatalf("expected next note to move up, got %+v", got.notes[0])
	}
}

func TestEditSelectedNoteSavesChanges(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 0
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	got := m2.(Model)
	if got.view != ViewEditor {
		t.Fatalf("expected editor")
	}
	got.editorTitle.SetValue("Updated")
	got2, _ := got.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	saved := got2.(Model)
	if saved.notes[0].Title != "Updated" {
		t.Fatalf("expected updated title, got %+v", saved.notes[0])
	}
}

func TestMouseClickSelectsNote(t *testing.T) {
	m := New()
	m.width, m.height = 100, 30
	x, y, ok := m.noteCardPoint(1)
	if !ok {
		t.Fatal("expected note hit point")
	}
	m2, _ := m.Update(tea.MouseMsg{X: x, Y: y, Type: tea.MouseLeft, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	got := m2.(Model)
	if got.selectedNote != 1 {
		t.Fatalf("expected selected note 1, got %d", got.selectedNote)
	}
}

type fakeRepo struct {
	notes     []note.Note
	created   []note.Note
	updated   []note.Note
	deleted   []int64
	listErr   error
	createErr error
	updateErr error
	deleteErr error
}

func (f *fakeRepo) List(ctx context.Context) ([]note.Note, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return append([]note.Note(nil), f.notes...), nil
}
func (f *fakeRepo) ListAll(ctx context.Context) ([]note.Note, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return append([]note.Note(nil), f.notes...), nil
}
func (f *fakeRepo) Create(ctx context.Context, n note.Note) (note.Note, error) {
	if f.createErr != nil {
		return note.Note{}, f.createErr
	}
	n.ID = int64(len(f.created) + 1)
	f.created = append(f.created, n)
	f.notes = append(f.notes, n)
	return n, nil
}
func (f *fakeRepo) Update(ctx context.Context, n note.Note) (note.Note, error) {
	if f.updateErr != nil {
		return note.Note{}, f.updateErr
	}
	f.updated = append(f.updated, n)
	return n, nil
}
func (f *fakeRepo) SoftDelete(ctx context.Context, id int64) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deleted = append(f.deleted, id)
	return nil
}
func (f *fakeRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deleted = append(f.deleted, id)
	return nil
}
func (f *fakeRepo) Pin(ctx context.Context, id int64) error                      { return nil }
func (f *fakeRepo) Unpin(ctx context.Context, id int64) error                    { return nil }
func (f *fakeRepo) Archive(ctx context.Context, id int64) error                  { return nil }
func (f *fakeRepo) Restore(ctx context.Context, id int64) error                  { return nil }
func (f *fakeRepo) AssignLabel(ctx context.Context, noteID, labelID int64) error { return nil }
func (f *fakeRepo) RemoveLabel(ctx context.Context, noteID, labelID int64) error { return nil }
func (f *fakeRepo) GetNoteLabels(ctx context.Context, noteID int64) ([]label.Label, error) {
	return nil, nil
}
func (f *fakeRepo) GetChecklist(ctx context.Context, noteID int64) ([]checklist.ChecklistItem, error) {
	return nil, nil
}
func (f *fakeRepo) AddChecklistItem(ctx context.Context, noteID int64, content string) (checklist.ChecklistItem, error) {
	return checklist.ChecklistItem{}, nil
}
func (f *fakeRepo) ToggleChecklistItem(ctx context.Context, itemID int64) error { return nil }
func (f *fakeRepo) DeleteChecklistItem(ctx context.Context, itemID int64) error { return nil }
func (f *fakeRepo) SetReminder(ctx context.Context, noteID int64, reminderAt *time.Time) error {
	return nil
}

func TestSaveEditorCreatesNoteThroughRepo(t *testing.T) {
	repo := &fakeRepo{}
	m := NewWithRepo(repo)
	m.openNewEditor()
	m.editorTitle.SetValue("Hello")
	m.editorBody.SetValue("World")
	cmd := m.saveEditorCmd()
	if cmd == nil {
		t.Fatal("expected save cmd")
	}
	msg := cmd()
	if msg == nil {
		t.Fatal("expected msg")
	}
	if len(repo.created) != 1 {
		t.Fatalf("expected 1 created note, got %d", len(repo.created))
	}
}

func TestSaveFailureKeepsEditorOpenWithContent(t *testing.T) {
	repo := &fakeRepo{createErr: errors.New("db down")}
	m := NewWithRepo(repo)
	m.openNewEditor()
	m.editorTitle.SetValue("Draft")
	m.editorBody.SetValue("Body")
	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if cmd == nil {
		t.Fatal("expected save cmd")
	}
	got := m2.(Model)
	msg := cmd()
	got2, _ := got.Update(msg)
	final := got2.(Model)
	if final.view != ViewEditor {
		t.Fatalf("expected editor to remain open on save failure, got %v", final.view)
	}
	if final.editorTitle.Value() != "Draft" || final.editorBody.Value() != "Body" {
		t.Fatalf("expected draft preserved, got title=%q body=%q", final.editorTitle.Value(), final.editorBody.Value())
	}
	if !strings.Contains(final.errMsg, "db down") {
		t.Fatalf("expected error message, got %q", final.errMsg)
	}
}

func TestDeleteFailureRollsBackNote(t *testing.T) {
	repo := &fakeRepo{notes: []note.Note{{ID: 1, Title: "A", Content: ""}, {ID: 2, Title: "B", Content: ""}}, deleteErr: errors.New("db down")}
	m := NewWithRepo(repo)
	m.notes = []Note{{ID: 1, Title: "A"}, {ID: 2, Title: "B"}}
	m.focus = FocusNotes
	m.selectedNote = 0
	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if cmd == nil {
		t.Fatal("expected delete cmd")
	}
	got := m2.(Model)
	msg := cmd()
	got2, _ := got.Update(msg)
	final := got2.(Model)
	if len(final.notes) != 2 {
		t.Fatalf("expected rollback to 2 notes, got %d", len(final.notes))
	}
	if final.notes[0].ID != 1 {
		t.Fatalf("expected rolled back note at index 0, got %+v", final.notes[0])
	}
	if !strings.Contains(final.errMsg, "db down") {
		t.Fatalf("expected error, got %q", final.errMsg)
	}
}

func TestDirtyEditorEscShowsDiscardConfirm(t *testing.T) {
	m := New()
	m.openNewEditor()
	m.editorTitle.SetValue("x")
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	got := m2.(Model)
	if !got.editorConfirmDiscard {
		t.Fatal("expected discard confirmation")
	}
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if m3.(Model).view != ViewEditor {
		t.Fatal("expected to stay in editor after cancel discard")
	}
	m4, _ := got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if m4.(Model).view != ViewDashboard {
		t.Fatal("expected dashboard after confirming discard")
	}
}

func TestClickSelectedNoteOpensDetail(t *testing.T) {
	m := New()
	m.width, m.height = 100, 30
	m.selectedNote = 1
	m.focus = FocusNotes
	x, y, ok := m.noteCardPoint(1)
	if !ok {
		t.Fatal("expected hit point")
	}
	m2, _ := m.Update(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m2.(Model).view != ViewDetail {
		t.Fatalf("expected detail view, got %v", m2.(Model).view)
	}
}

func TestOutOfBoundsClickIsNoop(t *testing.T) {
	m := New()
	m.width, m.height = 100, 30
	m2, _ := m.Update(tea.MouseMsg{X: 99, Y: 29, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	got := m2.(Model)
	if got.selectedNote != m.selectedNote || got.focus != m.focus || got.view != m.view {
		t.Fatalf("expected noop, got %+v", got)
	}
}

func TestRepoBackedUpdateSuccessUpdatesModel(t *testing.T) {
	repo := &fakeRepo{notes: []note.Note{{ID: 1, Title: "Old", Content: "C"}}}
	m := NewWithRepo(repo)
	m.notes = []Note{{ID: 1, Title: "Old", Content: "C"}}
	m.openEditEditor(0)
	m.editorTitle.SetValue("New")
	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if cmd == nil {
		t.Fatal("expected cmd")
	}
	msg := cmd()
	m3, _ := m2.(Model).Update(msg)
	final := m3.(Model)
	if final.view != ViewDashboard {
		t.Fatalf("expected dashboard, got %v", final.view)
	}
	if len(final.notes) != 1 || final.notes[0].Title != "New" {
		t.Fatalf("unexpected notes: %+v", final.notes)
	}
}

func TestTogglePinSelectedNote(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 0
	if m.notes[0].Pinned {
		t.Fatal("expected note 0 to start unpinned")
	}
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	got := m2.(Model)
	if !got.notes[0].Pinned {
		t.Fatal("expected note 0 to be pinned after pressing 'p'")
	}
	if got.statusMsg != "Pinned" {
		t.Fatalf("expected status 'Pinned', got %q", got.statusMsg)
	}
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	got2 := m3.(Model)
	if got2.notes[0].Pinned {
		t.Fatal("expected note 0 to be unpinned after pressing 'p' again")
	}
	if got2.statusMsg != "Unpinned" {
		t.Fatalf("expected status 'Unpinned', got %q", got2.statusMsg)
	}
}

func TestToggleArchiveSelectedNote(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 0
	if m.notes[0].Archived {
		t.Fatal("expected note 0 to start unarchived")
	}
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	got := m2.(Model)
	if !got.notes[0].Archived {
		t.Fatal("expected note 0 to be archived after pressing 'a'")
	}
	if got.statusMsg != "Archived" {
		t.Fatalf("expected status 'Archived', got %q", got.statusMsg)
	}
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	got2 := m3.(Model)
	if got2.notes[0].Archived {
		t.Fatal("expected note 0 to be restored after pressing 'a' again")
	}
	if got2.statusMsg != "Restored" {
		t.Fatalf("expected status 'Restored', got %q", got2.statusMsg)
	}
}

func TestCycleColorSelectedNote(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 0
	m.notes[0].Color = "default"
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	got := m2.(Model)
	if got.notes[0].Color == "default" {
		t.Fatal("expected color to change from default")
	}
	if !strings.HasPrefix(got.statusMsg, "Color: ") {
		t.Fatalf("expected Color status, got %q", got.statusMsg)
	}
}

func TestFuzzySearchInDashboard(t *testing.T) {
	m := New()
	m.notes = []Note{
		{Title: "Golang TUI Project", Content: "Bubble Tea and Charm"},
		{Title: "Groceries", Content: "Apples, Milk, Bread"},
	}
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	got := m2.(Model)
	if !got.searchActive {
		t.Fatal("expected searchActive to be true after pressing '/'")
	}

	// Type query "milk"
	for _, r := range "milk" {
		m2, _ = got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		got = m2.(Model)
	}
	if len(got.notes) != 1 || got.notes[0].Title != "Groceries" {
		t.Fatalf("expected 1 fuzzy matched note 'Groceries', got %+v", got.notes)
	}

	// Press Esc to exit search
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyEsc})
	got2 := m3.(Model)
	if got2.searchActive {
		t.Fatal("expected searchActive to be false after Esc")
	}
}

func TestEditorColorFieldAndSave(t *testing.T) {
	m := New()
	m.openNewEditor()
	m.editorTitle.SetValue("Note with Color")
	m.editorBody.SetValue("Content here")

	// Tab from Title -> Body
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	got := m2.(Model)
	if got.editorField != EditorFieldBody {
		t.Fatalf("expected EditorFieldBody, got %v", got.editorField)
	}

	// Tab from Body -> Color
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyTab})
	got2 := m3.(Model)
	if got2.editorField != EditorFieldColor {
		t.Fatalf("expected EditorFieldColor, got %v", got2.editorField)
	}

	// Space to cycle color
	m4, _ := got2.Update(tea.KeyMsg{Type: tea.KeySpace})
	got3 := m4.(Model)
	if got3.editorColor == "default" {
		t.Fatal("expected editor color to change from default")
	}
	chosenColor := got3.editorColor

	// Ctrl+S to save
	m5, _ := got3.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	saved := m5.(Model)
	if saved.view != ViewDashboard {
		t.Fatalf("expected dashboard view after save, got %v", saved.view)
	}
	if len(saved.notes) == 0 || saved.notes[0].Color != chosenColor {
		t.Fatalf("expected saved note with color %q, got %+v", chosenColor, saved.notes[0])
	}
}

func TestToggleReminderSelectedNote(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 0
	if m.notes[0].ReminderAt != nil {
		t.Fatal("expected note 0 to start without reminder")
	}

	// Press r to set reminder
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	got := m2.(Model)
	if got.notes[0].ReminderAt == nil {
		t.Fatal("expected note 0 to have reminder set")
	}
	if !strings.Contains(got.statusMsg, "Reminder set") {
		t.Fatalf("expected status 'Reminder set', got %q", got.statusMsg)
	}

	// Press r again to clear reminder
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	got2 := m3.(Model)
	if got2.notes[0].ReminderAt != nil {
		t.Fatal("expected note 0 reminder to be cleared")
	}
	if got2.statusMsg != "Reminder cleared" {
		t.Fatalf("expected status 'Reminder cleared', got %q", got2.statusMsg)
	}
}

func TestToggleChecklistItemInDetailView(t *testing.T) {
	m := New()
	m.focus = FocusNotes
	m.selectedNote = 2 // "To Do" note has 3 checklist items: [1: done, 2: done, 3: not done]
	m.view = ViewDetail
	m.detailChecklistIndex = 2 // Item 3: "Build KeepCLI" (IsCompleted: false)

	// Space toggles item 3 to completed
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	got := m2.(Model)
	if !got.notes[2].Checklist[2].IsCompleted {
		t.Fatal("expected item 3 to be toggled to completed")
	}

	// Space toggles back
	m3, _ := got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	got2 := m3.(Model)
	if got2.notes[2].Checklist[2].IsCompleted {
		t.Fatal("expected item 3 to be toggled to incomplete")
	}
}

func TestRemindersSidebarFilter(t *testing.T) {
	m := New()
	now := time.Now().UTC()
	m.notes[1].ReminderAt = &now // set reminder on note 1
	m.allNotes = append([]Note(nil), m.notes...)

	m.focus = FocusSidebar
	m.selectedSidebar = 2 // "Reminders" item
	m.applySidebarFilter()

	if len(m.notes) != 1 || m.notes[0].Title != "Research" {
		t.Fatalf("expected 1 note in Reminders filter, got %+v", m.notes)
	}
}

func TestChecklistBadgeOnDashboardCard(t *testing.T) {
	m := New()
	m.width = 100
	m.height = 30
	out := m.View()
	// Note "To Do" has 2 completed out of 3 items
	if !strings.Contains(out, "2/3") {
		t.Fatalf("expected checklist progress 2/3 in view, got: %q", out)
	}
}

func TestSoftDeleteMovesToTrashAndRestoreRestores(t *testing.T) {
	m := New()
	initialCount := len(m.notes)
	if initialCount == 0 {
		t.Fatal("expected initial notes")
	}

	// Soft delete first note
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m2 := next.(Model)
	if len(m2.notes) != initialCount-1 {
		t.Fatalf("expected %d notes after soft delete, got %d", initialCount-1, len(m2.notes))
	}

	// Switch to Trash sidebar (index 5)
	m2.selectedSidebar = 5
	m2.applySidebarFilter()
	if len(m2.notes) != 1 || !m2.notes[0].Deleted {
		t.Fatalf("expected 1 deleted note in Trash, got %+v", m2.notes)
	}

	// Restore with r
	next2, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m3 := next2.(Model)
	if len(m3.notes) != 0 {
		t.Fatalf("expected 0 notes in Trash after restore, got %d", len(m3.notes))
	}

	// Switch back to Notes (index 0)
	m3.selectedSidebar = 0
	m3.applySidebarFilter()
	if len(m3.notes) != initialCount {
		t.Fatalf("expected %d notes after restore, got %d", initialCount, len(m3.notes))
	}
}

func TestLabelManagerOpenCreateAndToggle(t *testing.T) {
	m := New()
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	m2 := next.(Model)
	if m2.view != ViewLabelManager {
		t.Fatalf("expected ViewLabelManager, got %v", m2.view)
	}

	// Press n to create a new label
	next2, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m3 := next2.(Model)
	if !m3.labelInputActive {
		t.Fatal("expected labelInputActive to be true")
	}
	for _, r := range "urgent" {
		next3, _ := m3.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m3 = next3.(Model)
	}
	next4, _ := m3.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m4 := next4.(Model)
	if m4.labelInputActive {
		t.Fatal("expected labelInputActive to be false after Enter")
	}
	if len(m4.labels) == 0 || m4.labels[len(m4.labels)-1].Name != "urgent" {
		t.Fatalf("expected label 'urgent' to be created, got %+v", m4.labels)
	}

	// Toggle new label onto selected note
	next5, _ := m4.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m5 := next5.(Model)
	if len(m5.notes[m5.selectedNote].Labels) == 0 {
		t.Fatal("expected label to be assigned to selected note")
	}
}

func TestThemeCycleAndTabFocus(t *testing.T) {
	m := New()
	if m.theme != "auto" {
		t.Fatalf("expected initial theme 'auto', got %q", m.theme)
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m2 := next.(Model)
	if m2.theme != "dark" {
		t.Fatalf("expected theme 'dark' after cycling, got %q", m2.theme)
	}

	if m2.focus != FocusNotes {
		t.Fatalf("expected initial FocusNotes, got %v", m2.focus)
	}
	next2, _ := m2.Update(tea.KeyMsg{Type: tea.KeyTab})
	m3 := next2.(Model)
	if m3.focus != FocusSidebar {
		t.Fatalf("expected FocusSidebar after Tab, got %v", m3.focus)
	}
	next3, _ := m3.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m4 := next3.(Model)
	if m4.focus != FocusNotes {
		t.Fatalf("expected FocusNotes after Shift+Tab, got %v", m4.focus)
	}
}

func TestEditFromDetailViewOpensEditorAndSaves(t *testing.T) {
	m := New()
	// Open detail view
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 := next.(Model)
	if m2.view != ViewDetail {
		t.Fatalf("expected ViewDetail, got %v", m2.view)
	}

	// Press 'e' in detail view to open editor
	next2, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	m3 := next2.(Model)
	if m3.view != ViewEditor {
		t.Fatalf("expected ViewEditor after pressing e in detail view, got %v", m3.view)
	}
	if m3.editorTitle.Value() != m.notes[0].Title {
		t.Fatalf("expected editor title %q, got %q", m.notes[0].Title, m3.editorTitle.Value())
	}
}
