package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Note struct {
	Title   string
	Content string
	Labels  []string
	Pinned  bool
}

func RenderDashboard(width, height int, sidebarItems []string, selectedSidebar int, sidebarFocused bool, notes []Note, selectedNote int, notesFocused bool) string {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}

	header := HeaderStyle(width).Render("◈ KEEPCLI") + "\n" + MutedStyle().Render("  Your thoughts, organized in the terminal.")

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
		sidebar = renderSidebar(sidebarItems, selectedSidebar, sidebarFocused, sidebarWidth)
	}

	main := renderMain(notes, selectedNote, notesFocused, mainWidth)

	body := main
	if sidebarWidth > 0 {
		body = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
	}

	footer := FooterStyle(width).Render("↑↓ Navigate  Enter Open  ? Help  q Quit  Esc Back")
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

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

func renderMain(notes []Note, selectedNote int, notesFocused bool, width int) string {
	titleText := "MY NOTES"
	if notesFocused {
		titleText = "▸ MY NOTES"
	}
	title := lipgloss.NewStyle().Bold(true).Padding(0, 1).Render(titleText)
	if len(notes) == 0 {
		empty := MutedStyle().Padding(1, 2).Render("No notes yet. Press n to create one (coming in v0.2.0).")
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

	cards := make([]string, 0, len(notes))
	for i, n := range notes {
		cards = append(cards, renderCard(n, i == selectedNote, notesFocused, cardWidth))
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

func renderCard(n Note, selected, focused bool, width int) string {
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
