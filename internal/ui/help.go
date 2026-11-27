package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderHelp(width, height int) string {
	if width <= 0 {
		width = 80
	}
	boxWidth := width - 8
	if boxWidth < 30 {
		boxWidth = width - 2
	}
	if boxWidth < 20 {
		boxWidth = 20
	}

	lines := []string{
		lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render("Keyboard Shortcuts"),
		"",
		"↑ / ↓      Move selection",
		"← / →      Switch sidebar / notes focus",
		"Enter      Open selected note",
		"n          New note",
		"e          Edit selected note",
		"d          Delete selected note",
		"Tab        Switch editor field",
		"Ctrl+S     Save note (editor)",
		"Esc        Back / cancel / close help",
		"?          Toggle help",
		"Mouse      Click select/open, wheel scroll",
		"q          Quit (dashboard)",
		"Ctrl+C     Quit",
		"",
		MutedStyle().Render("Press Esc or ? to close."),
	}

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, HelpStyle(boxWidth).Render(strings.Join(lines, "\n")))
}
