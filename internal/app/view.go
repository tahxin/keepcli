package app

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/tahxin/keepcli/internal/ui"
)

func (m Model) View() string {
	switch m.view {
	case ViewHelp:
		return ui.RenderHelp(m.width, m.height)
	case ViewDetail:
		note := ui.Note{}
		if m.selectedNote >= 0 && m.selectedNote < len(m.notes) {
			n := m.notes[m.selectedNote]
			note = ui.Note{
				Title:    n.Title,
				Content:  n.Content,
				Color:    n.Color,
				Labels:   n.Labels,
				Pinned:   n.Pinned,
				Archived: n.Archived,
				Deleted:  n.Deleted,
			}
		}
		return ui.RenderDetail(m.width, m.height, note)
	case ViewEditor:
		return ui.RenderEditor(m.width, m.height, m.editorTitle.View(), m.editorBody.View(), m.editorColor, m.editorField == EditorFieldTitle, m.editorField == EditorFieldColor, m.editorEditingIndex >= 0, m.editorConfirmDiscard)
	default:
		notes := make([]ui.Note, 0, len(m.notes))
		for _, n := range m.notes {
			notes = append(notes, ui.Note{
				Title:    n.Title,
				Content:  n.Content,
				Color:    n.Color,
				Labels:   n.Labels,
				Pinned:   n.Pinned,
				Archived: n.Archived,
				Deleted:  n.Deleted,
			})
		}
		out := ui.RenderDashboard(m.width, m.height, m.sidebarItems, m.selectedSidebar, m.focus == FocusSidebar, notes, m.selectedNote, m.focus == FocusNotes, m.noteScrollOffset)
		if m.searchActive {
			out += "\n" + lipgloss.NewStyle().Foreground(ui.ColorAccent).Render("Search: ") + m.searchInput.View() + " (Enter apply, Esc cancel)"
		} else if m.searchInput.Value() != "" {
			out += "\n" + lipgloss.NewStyle().Foreground(ui.ColorAccent).Render("Filter: ") + m.searchInput.Value() + " (Press / to search, Esc to clear)"
		}
		if m.errMsg != "" {
			return out + "\nError: " + m.errMsg
		}
		if m.statusMsg != "" {
			return out + "\n" + m.statusMsg
		}
		return out
	}
}
