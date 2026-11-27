package app

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/tahxin/keepcli/internal/checklist"
	"github.com/tahxin/keepcli/internal/config"
	"github.com/tahxin/keepcli/internal/label"
	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/ui"
)

type ViewState int

const (
	ViewDashboard ViewState = iota
	ViewDetail
	ViewHelp
	ViewEditor
	ViewLabelManager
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
	EditorFieldColor
)

var AvailableColors = []string{"default", "red", "orange", "yellow", "green", "teal", "blue", "purple", "pink"}

func NextColor(current string) string {
	for i, c := range AvailableColors {
		if strings.EqualFold(c, current) {
			return AvailableColors[(i+1)%len(AvailableColors)]
		}
	}
	return "red"
}

type Note struct {
	ID         int64
	Title      string
	Content    string
	Color      string
	Pinned     bool
	Archived   bool
	Deleted    bool
	Labels     []string
	Checklist  []checklist.ChecklistItem
	ReminderAt *time.Time
}

type Model struct {
	view             ViewState
	focus            FocusArea
	sidebarItems     []string
	notes            []Note
	allNotes         []Note
	selectedSidebar  int
	selectedNote     int
	noteScrollOffset int
	width            int
	height           int

	detailChecklistIndex int

	searchActive bool
	searchInput  textinput.Model

	editorTitle          textinput.Model
	editorBody           textarea.Model
	editorColor          string
	editorField          EditorField
	editorEditingIndex   int // -1 for new note
	editorOriginalTitle  string
	editorOriginalBody   string
	editorOriginalColor  string
	editorConfirmDiscard bool

	repo               note.Repository
	labelRepo          label.Repository
	labels             []label.Label
	selectedLabel      int
	labelInputActive   bool
	labelInput         textinput.Model
	confirmPermDelete  bool
	theme              string
	defaultColor       string
	autosave           bool
	configFilePath     string
	statusMsg          string
	errMsg             string
	savePending        bool
	pendingDeleteNote  *Note
	pendingDeleteIndex int
}

type notesLoadedMsg struct{ notes []note.Note }
type noteSavedMsg struct {
	note    note.Note
	created bool
}
type noteDeletedMsg struct{ id int64 }
type labelsLoadedMsg struct{ labels []label.Label }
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

	si := textinput.New()
	si.Placeholder = "Search notes (fuzzy)..."
	si.CharLimit = 100
	si.Width = 40

	li := textinput.New()
	li.Placeholder = "Label name..."
	li.CharLimit = 50
	li.Width = 30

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
		searchInput:        si,
		labelInput:         li,
		editorTitle:        ti,
		editorBody:         ta,
		editorColor:        "default",
		editorField:        EditorFieldTitle,
		editorEditingIndex: -1,
		theme:              "auto",
		defaultColor:       "default",
		autosave:           false,
	}
}

func (m *Model) ApplyConfig(cfg config.Config, cfgPath string) {
	m.theme = ui.ApplyTheme(cfg.Theme)
	if cfg.DefaultColor != "" {
		m.defaultColor = cfg.DefaultColor
	}
	m.autosave = cfg.Autosave
	m.configFilePath = cfgPath
}

func New() Model {
	m := newBaseModel()
	m.notes = []Note{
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
			Checklist: []checklist.ChecklistItem{
				{ID: 1, Content: "Finish CS50", IsCompleted: true},
				{ID: 2, Content: "Learn Go", IsCompleted: true},
				{ID: 3, Content: "Build KeepCLI", IsCompleted: false},
			},
		},
		{
			Title:   "Book Notes",
			Content: "Emerson - The American Scholar...",
			Color:   "default",
			Labels:  []string{"#reading"},
		},
	}
	m.allNotes = append([]Note(nil), m.notes...)
	return m
}

func NewWithRepo(repo note.Repository) Model {
	m := newBaseModel()
	m.repo = repo
	m.notes = nil
	return m
}

func NewWithRepos(repo note.Repository, labelRepo label.Repository) Model {
	m := NewWithRepo(repo)
	m.labelRepo = labelRepo
	return m
}

func NewWithStartupError(err error) Model {
	m := newBaseModel()
	m.notes = nil
	m.errMsg = err.Error()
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
		notes, err := repo.ListAll(context.Background())
		if err != nil {
			return errMsg{err: err}
		}
		return notesLoadedMsg{notes: notes}
	}
}

func (m Model) editorDirty() bool {
	return m.editorTitle.Value() != m.editorOriginalTitle || m.editorBody.Value() != m.editorOriginalBody || m.editorColor != m.editorOriginalColor
}

func (m Model) noteCardPoint(index int) (x, y int, ok bool) {
	return ui.NoteHitPoint(m.width, m.height, index, len(m.notes), m.noteScrollOffset)
}

func appNoteFromNote(n note.Note) Note {
	return Note{
		ID:         n.ID,
		Title:      n.Title,
		Content:    n.Content,
		Color:      n.Color,
		Pinned:     n.Pinned,
		Archived:   n.Archived,
		Deleted:    n.Deleted,
		Labels:     n.Labels,
		Checklist:  n.Checklist,
		ReminderAt: n.ReminderAt,
	}
}

func noteFromAppNote(n Note) note.Note {
	return note.Note{
		ID:         n.ID,
		Title:      n.Title,
		Content:    n.Content,
		Color:      n.Color,
		Pinned:     n.Pinned,
		Archived:   n.Archived,
		Deleted:    n.Deleted,
		Labels:     n.Labels,
		Checklist:  n.Checklist,
		ReminderAt: n.ReminderAt,
	}
}

func (m *Model) ensureNoteVisible() {
	if len(m.notes) == 0 {
		m.noteScrollOffset = 0
		return
	}
	cols, visibleRows := noteGridLayout(m.width, m.height)
	row := m.selectedNote / cols
	if row < m.noteScrollOffset {
		m.noteScrollOffset = row
	}
	if row >= m.noteScrollOffset+visibleRows {
		m.noteScrollOffset = row - visibleRows + 1
	}
	maxStart := ((len(m.notes) - 1) / cols) - visibleRows + 1
	if maxStart < 0 {
		maxStart = 0
	}
	if m.noteScrollOffset > maxStart {
		m.noteScrollOffset = maxStart
	}
	if m.noteScrollOffset < 0 {
		m.noteScrollOffset = 0
	}
}

func noteGridLayout(width, height int) (cols, visibleRows int) {
	if width <= 0 {
		width = 80
	}
	sidebarWidth := 20
	if width < 60 {
		sidebarWidth = 16
	}
	if width < 40 {
		sidebarWidth = 0
	}
	mainWidth := width - sidebarWidth - 2
	if mainWidth < 20 {
		mainWidth = width - 2
	}
	cardWidth := 34
	if mainWidth < 45 {
		cardWidth = mainWidth - 4
	}
	if cardWidth < 18 {
		cardWidth = 18
	}
	cols = 2
	if mainWidth < 72 || cardWidth >= mainWidth-6 {
		cols = 1
	}
	cardHeight := 6
	visibleRows = (height - 6) / cardHeight
	if visibleRows < 1 {
		visibleRows = 1
	}
	return cols, visibleRows
}
