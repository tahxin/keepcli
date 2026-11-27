package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderEditor(width, height int, titleView, bodyView string, titleFocused, editing, confirmDiscard bool) string {
	if width <= 0 {
		width = 80
	}
	boxWidth := width - 6
	if boxWidth < 40 {
		boxWidth = width - 2
	}
	if boxWidth < 20 {
		boxWidth = 20
	}

	mode := "New Note"
	if editing {
		mode = "Edit Note"
	}

	titleLabel := "Title:"
	bodyLabel := "Body:"
	if titleFocused {
		titleLabel = "▸ Title:"
	} else {
		bodyLabel = "▸ Body:"
	}

	parts := []string{
		lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render(mode),
		"",
		MutedStyle().Render(titleLabel),
		titleView,
		"",
		MutedStyle().Render(bodyLabel),
		bodyView,
		"",
		MutedStyle().Render("Tab Switch field  Ctrl+S Save  Esc Cancel"),
	}
	if confirmDiscard {
		parts = append(parts, lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render("Discard unsaved changes? (y/n)"))
	}

	box := HelpStyle(boxWidth).Render(strings.Join(parts, "\n"))
	if height > 0 {
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
	}
	return box
}
