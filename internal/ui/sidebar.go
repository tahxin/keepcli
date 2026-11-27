package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Sidebar section types
type SidebarSection struct {
	Title    string
	Items    []string
	Selected int
	Focused  bool
}

func SidebarSectionTitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(ColorAccent)
}

func RenderSidebarSections(sections []SidebarSection, width int) string {
	lines := make([]string, 0, len(sections)*5)
	for _, section := range sections {
		if section.Title != "" {
			lines = append(lines, SidebarSectionTitleStyle().Width(width-4).Render(section.Title))
		}
		for i, item := range section.Items {
			prefix := "  "
			if i == section.Selected {
				if section.Focused {
					prefix = "▶ "
				} else {
					prefix = "> "
				}
			}
			label := prefix + item
			lines = append(lines, SidebarItemStyle(i == section.Selected, section.Focused).Width(width-4).Render(label))
		}
		lines = append(lines, "") // spacer
	}
	content := strings.TrimSpace(strings.Join(lines, "\n"))
	return SidebarStyle(width).Render(content)
}
