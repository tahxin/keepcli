package app

import (
	"context"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/ui"
)

type ViewState int

const (
	ViewDashboard ViewState = iota
	ViewDetail
	ViewHelp
	ViewEditor
)

type FocusArea int

const (
	FocusSidebar FocusArea = iota
	FocusNotes
)

type EditorField int

const (
	EditorFieldTitle EditorField = iota
	EditorFieldBody
)

type Note struct {
	ID      int64
	Title   string
	Content string
	Color   string
	Pinned  bool
	Labels  []string
}

type Model struct {
	view            ViewState
	focus           FocusArea
	sidebarItems    []string
	notes           []Note
	selectedSidebar int
	selectedNote    int
	width           int
	height          int

	editorTitle          textinput.Model
	editorBody           textarea.Model
	editorField          EditorField
	editorEditingIndex   int // -1 for new note
	editorOriginalTitle  string
	editorOriginalBody   string
	editorConfirmDiscard bool

	repo      note.Repository
	statusMsg string
	errMsg    string
}

type notesLoadedMsg struct{ notes []note.Note }
type noteSavedMsg struct {
	note    note.Note
	created bool
}
type noteDeletedMsg struct{ id int64 }
type errMsg struct{ err error }

func newBaseModel() Model {
	ti := textinput.New()
	ti.Placeholder = "Title"
	ti.CharLimit = 200
	ti.Width = 60

	ta := textarea.New()
	ta.Placeholder = "Write your note..."
	ta.CharLimit = 5000
	ta.SetWidth(60)
	ta.SetHeight(8)

	return Model{
		view:  ViewDashboard,
		focus: FocusNotes,
		sidebarItems: []string{
			"Notes",
			"Pinned",
			"Reminders",
			"Labels",
			"Archive",
			"Trash",
		},
		selectedSidebar:    0,
		selectedNote:       0,
		editorTitle:        ti,
		editorBody:         ta,
		editorField:        EditorFieldTitle,
		editorEditingIndex: -1,
	}
}

func New() Model {
	m := newBaseModel()
	m.notes = []Note{
		{Title: "Project Ideas", Content: "TUI project using Go Charm ecosystem...", Color: "default", Labels: []string{"#programming"}},
		{Title: "Research", Content: "Read papers on computational linguistics...", Color: "default", Labels: []string{"#research"}},
		{Title: "To Do", Content: "□ Finish CS50\n□ Learn Go\n□ Build KeepCLI", Color: "default"},
		{Title: "Book Notes", Content: "Emerson - The American Scholar...", Color: "default", Labels: []string{"#reading"}},
	}
	return m
}

func NewWithRepo(repo note.Repository) Model {
	m := newBaseModel()
	m.repo = repo
	m.notes = nil
	return m
}

func (m Model) Init() tea.Cmd {
	if m.repo == nil {
		return nil
	}
	return m.loadNotesCmd()
}

func (m Model) loadNotesCmd() tea.Cmd {
	repo := m.repo
	return func() tea.Msg {
		notes, err := repo.List(context.Background())
		if err != nil {
			return errMsg{err: err}
		}
		return notesLoadedMsg{notes: notes}
	}
}

func (m Model) editorDirty() bool {
	return m.editorTitle.Value() != m.editorOriginalTitle || m.editorBody.Value() != m.editorOriginalBody
}

func (m Model) noteCardPoint(index int) (x, y int, ok bool) {
	return ui.NoteHitPoint(m.width, m.height, index, len(m.notes))
}

func appNoteFromNote(n note.Note) Note {
	return Note{ID: n.ID, Title: n.Title, Content: n.Content, Color: n.Color, Pinned: n.Pinned}
}

func noteFromAppNote(n Note) note.Note {
	return note.Note{ID: n.ID, Title: n.Title, Content: n.Content, Color: n.Color, Pinned: n.Pinned}
}
