package app

import (
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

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
}

func New() Model {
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
		notes: []Note{
			{
				Title:   "Project Ideas",
				Content: "TUI project using Go Charm ecosystem...",
				Color:   "default",
				Labels:  []string{"#programming"},
			},
			{
				Title:   "Research",
				Content: "Read papers on computational linguistics...",
				Color:   "default",
				Labels:  []string{"#research"},
			},
			{
				Title:   "To Do",
				Content: "□ Finish CS50\n□ Learn Go\n□ Build KeepCLI",
				Color:   "default",
			},
			{
				Title:   "Book Notes",
				Content: "Emerson - The American Scholar...",
				Color:   "default",
				Labels:  []string{"#reading"},
			},
		},
		selectedSidebar:    0,
		selectedNote:       0,
		editorTitle:        ti,
		editorBody:         ta,
		editorField:        EditorFieldTitle,
		editorEditingIndex: -1,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) editorDirty() bool {
	return m.editorTitle.Value() != m.editorOriginalTitle || m.editorBody.Value() != m.editorOriginalBody
}

func (m Model) noteCardPoint(index int) (x, y int, ok bool) {
	return ui.NoteHitPoint(m.width, m.height, index, len(m.notes))
}
