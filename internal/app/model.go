package app

import tea "github.com/charmbracelet/bubbletea"

type ViewState int

const (
	ViewDashboard ViewState = iota
	ViewDetail
	ViewHelp
)

type FocusArea int

const (
	FocusSidebar FocusArea = iota
	FocusNotes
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
}

func New() Model {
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
		selectedSidebar: 0,
		selectedNote:    0,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
