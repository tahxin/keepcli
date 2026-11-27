package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// UI Styles
func HeaderStyle(w int) lipgloss.Style { return lipgloss.NewStyle().Bold(true).Padding(0, 1) }
func MutedStyle() lipgloss.Style { return lipgloss.NewStyle().Faint(true) }
func ColorAccent() lipgloss.Color { return lipgloss.Color("#4D9DE0") }
func CardStyle(selected, focused bool, w int) lipgloss.Style {
	if selected {
		if focused {
			return lipgloss.NewStyle().Background(lipgloss.Color("#3a3a3a")).Foreground(lipgloss.Color("#ffffff"))
		} else {
			return lipgloss.NewStyle().Background(lipgloss.Color("#2a2a2a")).Foreground(lipgloss.Color("#bbbbbb"))
		}
	}
	return lipgloss.NewStyle().Background(lipgloss.Color("#1a1a1a")).Foreground(lipgloss.Color("#bbbbbb"))
}
func SidebarStyle(w int) lipgloss.Style { return lipgloss.NewStyle().Background(lipgloss.Color("#1a1a1a")) }
func SidebarSectionTitleStyle() lipgloss.Style { return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#bbbbbb")) }
func SidebarItemStyle(selected, focused bool) lipgloss.Style {
	if selected {
		if focused {
			return lipgloss.NewStyle().Background(lipgloss.Color("#3a3a3a")).Foreground(lipgloss.Color("#ffffff"))
		} else {
			return lipgloss.NewStyle().Background(lipgloss.Color("#2a2a2a")).Foreground(lipgloss.Color("#bbbbbb"))
		}
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#bbbbbb"))
}
func FooterStyle(w int) lipgloss.Style { return lipgloss.NewStyle().Faint(true).Padding(0, 1) }

type Note struct {
	Title   string
	Content string
	Labels  []string
	Pinned  bool
}

func RenderDashboard(width, height int, sidebarItems []string, selectedSidebar int, sidebarFocused bool, notes []Note, selectedNote int, notesFocused bool, scrollOffset int) string {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}

	header := HeaderStyle(width).Render("◈ keepcli") + "\n" + MutedStyle().Render("  Your thoughts, organized in the terminal.")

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

	var sidebar string
	if sidebarWidth > 0 {
		// Build sidebar sections
		sections := []struct{Title string; Items []string}{
			{Title: "Notes", Items: []string{"All", "Pinned", "Archive", "Trash"}},
			{Title: "Labels", Items: []string{"Work", "Personal", "Ideas"}},
		}
		// Update selected section based on sidebar index
		for i, s := range sections {
			if i == selectedSidebar {
				s.Selected = 0
				s.Focused = sidebarFocused
			}
		}
		sidebar = renderSidebar(sections, sidebarWidth)
	}

	main := renderMain(notes, selectedNote, notesFocused, mainWidth, height, scrollOffset)

	body := main
	if sidebarWidth > 0 {
		body = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
	}

	footer := FooterStyle(width).Render("↑↓ Nav  Enter Open  n New  e Edit  p Pin  a Archive  d Trash  ? Help  q Quit")
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)

func renderSidebar(items []string, selected int, focused bool, width int) string {
	lines := make([]string, 0, len(items)+2)
	for i, item := range items {
		prefix := "  "
		if i == selected {
			if focused {
				prefix = "▶ "
			} else {
				prefix = "> "
			}
		}
		label := prefix + item
		lines = append(lines, SidebarItemStyle(i == selected, focused).Width(width-4).Render(label))
	}
	content := strings.Join(lines, "\n")
	return SidebarStyle(width).Render(content)
}

func renderMain(notes []Note, selectedNote int, notesFocused bool, width, height, scrollOffset int) string {
	titleText := "keepcli"
	if notesFocused {
		titleText = "▸ keepcli"
	}
	title := lipgloss.NewStyle().Bold(true).Padding(0, 1).Render(titleText)
	if len(notes) == 0 {
		empty := MutedStyle().Padding(1, 2).Render("No notes yet. Press n to create one.")
		return lipgloss.JoinVertical(lipgloss.Left, title, empty)
	}

	cardWidth := 34
	if width < 45 {
		cardWidth = width - 4
	}
	if cardWidth < 18 {
		cardWidth = 18
	}

	cols := 2
	if width < 72 || cardWidth >= width-6 {
		cols = 1
	}
	cardHeight := 6
	visibleRows := (height - 6) / cardHeight
	if visibleRows < 1 {
		visibleRows = 1
	}
	startRow := scrollOffset
	if startRow < 0 {
		startRow = 0
	}
	maxStart := ((len(notes) - 1) / cols) - visibleRows + 1
	if maxStart < 0 {
		maxStart = 0
	}
	if startRow > maxStart {
		startRow = maxStart
	}
	startIdx := startRow * cols
	endIdx := startIdx + visibleRows*cols
	if endIdx > len(notes) {
		endIdx = len(notes)
	}

	cards := make([]string, 0, endIdx-startIdx)
	for i := startIdx; i < endIdx; i++ {
		cards = append(cards, renderCard(notes[i], i == selectedNote, notesFocused, cardWidth))
	}

	var grid string
	if cols == 1 {
		grid = lipgloss.JoinVertical(lipgloss.Left, cards...)
	} else {
		rows := make([]string, 0, (len(cards)+1)/2)
		for i := 0; i < len(cards); i += 2 {
			if i+1 < len(cards) {
				rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cards[i], cards[i+1]))
			} else {
				rows = append(rows, cards[i])
			}
		}
		grid = lipgloss.JoinVertical(lipgloss.Left, rows...)
	}

	return lipgloss.NewStyle().Padding(0, 1).Render(lipgloss.JoinVertical(lipgloss.Left, title, grid))
}

}}
	title := strings.TrimSpace(n.Title)
	if title == "" {
		title = "Untitled note"
	}
	content := strings.TrimSpace(n.Content)
	content = truncate(content, 80)
	labels := ""
	if len(n.Labels) > 0 {
		labels = strings.Join(n.Labels, " ")
	}
	pin := ""
	if n.Pinned {
		pin = " 📌"
	}

	parts := []string{lipgloss.NewStyle().Bold(true).Render(truncate(title+pin, width-6))}
	if content != "" {
		parts = append(parts, MutedStyle().Render(content))
	}
	if labels != "" {
		parts = append(parts, lipgloss.NewStyle().Foreground(ColorAccent).Render(truncate(labels, width-6)))
	}
	body := strings.Join(parts, "\n")
	return CardStyle(selected, focused, width).Render(body)
}

func truncate(s string, max int) string {
	if max <= 0 || len([]rune(s)) <= max {
		return s
	}
	r := []rune(s)
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

func dashboardLayout(width, height int) (sidebarWidth, mainX, bodyY int) {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	sidebarWidth = 20
	if width < 60 {
		sidebarWidth = 16
	}
	if width < 40 {
		sidebarWidth = 0
	}
	mainX = 0
	if sidebarWidth > 0 {
		mainX = sidebarWidth
	}
	bodyY = 2 // header + subtitle
	return sidebarWidth, mainX, bodyY
}

func NoteHitPoint(width, height, noteIndex, noteCount, scrollOffset int) (x, y int, ok bool) {
	if noteIndex < 0 || noteIndex >= noteCount {
		return 0, 0, false
	}
	sidebarWidth, mainX, bodyY := dashboardLayout(width, height)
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
	cols := 2
	if mainWidth < 72 || cardWidth >= mainWidth-6 {
		cols = 1
	}
	cardHeight := 6
	titleY := bodyY + 1
	gridY := titleY + 1
	row := noteIndex/cols - scrollOffset
	if row < 0 {
		return 0, 0, false
	}
	col := noteIndex % cols
	x = mainX + 1 + col*cardWidth + 2
	y = gridY + row*cardHeight + 1
	return x, y, true
}

func SidebarHitIndex(width, height, y int, itemCount int) (int, bool) {
	sidebarWidth, _, bodyY := dashboardLayout(width, height)
	if sidebarWidth == 0 || itemCount == 0 {
		return 0, false
	}
	idx := y - bodyY
	if idx < 0 || idx >= itemCount {
		return 0, false
	}
	_ = sidebarWidth
	return idx, true
}

func NoteIndexAt(width, height, x, y, noteCount, scrollOffset int) (int, bool) {
	if noteCount <= 0 {
		return 0, false
	}
	sidebarWidth, mainX, bodyY := dashboardLayout(width, height)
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
	cols := 2
	if mainWidth < 72 || cardWidth >= mainWidth-6 {
		cols = 1
	}
	cardHeight := 6
	titleY := bodyY + 1
	gridY := titleY + 1
	if y < gridY {
		return 0, false
	}
	relY := y - gridY
	row := relY/cardHeight + scrollOffset
	relX := x - (mainX + 1)
	if relX < 0 {
		return 0, false
	}
	col := relX / cardWidth
	if col < 0 || col >= cols {
		return 0, false
	}
	idx := row*cols + col
	if idx < 0 || idx >= noteCount {
		return 0, false
	}
	return idx, true
}
