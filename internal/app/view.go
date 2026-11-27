package app

import "github.com/tahxin/keepcli/internal/ui"

func (m Model) View() string {
	switch m.view {
	case ViewHelp:
		return ui.RenderHelp(m.width, m.height)
	case ViewDetail:
		note := ui.Note{}
		if m.selectedNote >= 0 && m.selectedNote < len(m.notes) {
			n := m.notes[m.selectedNote]
			note = ui.Note{Title: n.Title, Content: n.Content, Labels: n.Labels, Pinned: n.Pinned}
		}
		return ui.RenderDetail(m.width, m.height, note)
	default:
		notes := make([]ui.Note, 0, len(m.notes))
		for _, n := range m.notes {
			notes = append(notes, ui.Note{Title: n.Title, Content: n.Content, Labels: n.Labels, Pinned: n.Pinned})
		}
		return ui.RenderDashboard(m.width, m.height, m.sidebarItems, m.selectedSidebar, m.focus == FocusSidebar, notes, m.selectedNote, m.focus == FocusNotes)
	}
}
