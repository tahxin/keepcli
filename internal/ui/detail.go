package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type ChecklistItemPreview struct {
	Content     string
	IsCompleted bool
}

func RenderDetail(width, height int, n Note, checklist []ChecklistItemPreview, selectedChecklist int) string {
	if width <= 0 {
		width = 80
	}
	boxWidth := width - 4
	if boxWidth < 24 {
		boxWidth = width - 2
	}
	if boxWidth < 20 {
		boxWidth = 20
	}

	title := strings.TrimSpace(n.Title)
	if title == "" {
		title = "Untitled note"
	}
	if n.Pinned {
		title += " 📌"
	}
	if n.Archived {
		title += " [Archived]"
	}
	content := strings.TrimSpace(n.Content)
	if content == "" && len(checklist) == 0 {
		content = "(No content)"
	}
	labels := ""
	if len(n.Labels) > 0 {
		labels = "Labels: " + strings.Join(n.Labels, " ")
	}
	colorInfo := ""
	if n.Color != "" && n.Color != "default" {
		colorInfo = "Color: " + n.Color
	}

	parts := []string{
		lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render(title),
	}
	if n.ReminderText != "" {
		parts = append(parts, lipgloss.NewStyle().Foreground(ColorAccent).Render("⏰ Reminder: "+n.ReminderText))
	}
	if content != "" {
		parts = append(parts, "", content)
	}
	if len(checklist) > 0 {
		parts = append(parts, "", lipgloss.NewStyle().Bold(true).Render("Checklist:"))
		for i, it := range checklist {
			box := "[ ] "
			if it.IsCompleted {
				box = "[x] "
			}
			prefix := "  "
			if i == selectedChecklist {
				prefix = "▶ "
			}
			line := prefix + box + it.Content
			if it.IsCompleted {
				parts = append(parts, MutedStyle().Render(line))
			} else {
				parts = append(parts, line)
			}
		}
	}
	if labels != "" {
		parts = append(parts, "", MutedStyle().Render(labels))
	}
	if colorInfo != "" {
		parts = append(parts, MutedStyle().Render(colorInfo))
	}

	hint := "e Edit  Esc Back  Ctrl+C Quit"
	if len(checklist) > 0 {
		hint = "↑/↓ Select item  Space Toggle  e Edit  Esc Back  Ctrl+C Quit"
	}
	parts = append(parts, "", MutedStyle().Render(hint))

	detailBoxStyle := HelpStyle(boxWidth)
	if c, ok := NoteBorderColor(n.Color); ok {
		detailBoxStyle = detailBoxStyle.BorderForeground(c)
	}

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, detailBoxStyle.Render(strings.Join(parts, "\n")))
}
