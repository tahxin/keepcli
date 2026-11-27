package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderDetail(width, height int, n Note) string {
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
	content := strings.TrimSpace(n.Content)
	if content == "" {
		content = "(No content)"
	}
	labels := ""
	if len(n.Labels) > 0 {
		labels = "Labels: " + strings.Join(n.Labels, " ")
	}

	parts := []string{
		lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render(title),
		"",
		content,
	}
	if labels != "" {
		parts = append(parts, "", MutedStyle().Render(labels))
	}
	parts = append(parts, "", MutedStyle().Render("Esc Back  Ctrl+C Quit"))

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, HelpStyle(boxWidth).Render(strings.Join(parts, "\n")))
}
