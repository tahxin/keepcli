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
		"↑ / ↓      Move selection / checklist item",
		"← / →      Switch sidebar / notes focus",
		"Enter      Open selected note",
		"Space      Toggle checklist item (in detail)",
		"n          New note",
		"e          Edit selected note",
		"p          Toggle pin selected note",
		"a          Toggle archive selected note",
		"r          Set / clear reminder (tomorrow 9am)",
		"d          Delete selected note",
		"/          Search notes (fuzzy)",
		"c          Cycle note color",
		"Tab        Switch editor field",
		"Ctrl+S     Save note (editor)",
		"Esc        Back / cancel / close help / clear search",
		"?          Toggle help",
		"Mouse      Click select/open, wheel scroll",
		"q          Quit (dashboard)",
		"Ctrl+C     Quit",
		"",
		MutedStyle().Render("Press Esc or ? to close."),
	}

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, HelpStyle(boxWidth).Render(strings.Join(lines, "\n")))
}
