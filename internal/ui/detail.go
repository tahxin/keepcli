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
	if n.Archived {
		title += " [Archived]"
	}
	content := strings.TrimSpace(n.Content)
	if content == "" {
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
		"",
		content,
	}
	if labels != "" {
		parts = append(parts, "", MutedStyle().Render(labels))
	}
	if colorInfo != "" {
		parts = append(parts, MutedStyle().Render(colorInfo))
	}
	parts = append(parts, "", MutedStyle().Render("Esc Back  Ctrl+C Quit"))

	detailBoxStyle := HelpStyle(boxWidth)
	if c, ok := NoteBorderColor(n.Color); ok {
		detailBoxStyle = detailBoxStyle.BorderForeground(c)
	}

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, detailBoxStyle.Render(strings.Join(parts, "\n")))
}
