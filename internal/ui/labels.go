package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tahxin/keepcli/internal/label"
)

// RenderLabelManager renders the interactive label manager modal.
func RenderLabelManager(width, height int, labels []label.Label, selected int, noteLabels []string, noteTitle string, inputActive bool, inputView string, statusMsg, errMsg string) string {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	boxWidth := width - 8
	if boxWidth < 36 {
		boxWidth = width - 2
	}
	if boxWidth < 24 {
		boxWidth = 24
	}
	if boxWidth > 72 {
		boxWidth = 72
	}

	assigned := make(map[string]bool, len(noteLabels))
	for _, name := range noteLabels {
		assigned[strings.ToLower(strings.TrimPrefix(name, "#"))] = true
		assigned[strings.ToLower(name)] = true
	}

	lines := []string{
		lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render("Label Manager"),
	}
	if noteTitle != "" {
		lines = append(lines, MutedStyle().Render(fmt.Sprintf("Note: %s (Enter/Space toggles label)", truncate(noteTitle, boxWidth-36))))
	} else {
		lines = append(lines, MutedStyle().Render("Manage labels"))
	}
	lines = append(lines, "")

	if len(labels) == 0 {
		lines = append(lines, MutedStyle().Render("No labels yet. Press n to create one."))
	} else {
		for i, l := range labels {
			cursor := "  "
			if i == selected {
				cursor = "▶ "
			}
			check := "[ ]"
			if noteTitle != "" {
				norm := strings.ToLower(strings.TrimPrefix(l.Name, "#"))
				if assigned[norm] || assigned[strings.ToLower(l.Name)] {
					check = "[✓]"
				}
			} else {
				check = "•"
			}
			line := fmt.Sprintf("%s%s #%s", cursor, check, strings.TrimPrefix(l.Name, "#"))
			if i == selected {
				line = lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render(line)
			}
			lines = append(lines, line)
		}
	}

	if inputActive {
		lines = append(lines, "", "New label: "+inputView, MutedStyle().Render("Enter to create, Esc to cancel"))
	}

	if errMsg != "" {
		lines = append(lines, "", lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("Error: "+errMsg))
	} else if statusMsg != "" {
		lines = append(lines, "", MutedStyle().Render(statusMsg))
	}

	lines = append(lines, "", MutedStyle().Render("↑↓ Nav  n New  d Delete  Enter Toggle  Esc/l Close"))

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, HelpStyle(boxWidth).Render(strings.Join(lines, "\n")))
}
