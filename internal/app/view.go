package app

import (
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/tahxin/keepcli/internal/ui"
)

func formatReminder(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Local().Format("Jan 02 15:04")
}

func (m Model) View() string {
	switch m.view {
	case ViewHelp:
		return ui.RenderHelp(m.width, m.height)
	case ViewDetail:
		note := ui.Note{}
		var checklistPreviews []ui.ChecklistItemPreview
		if m.selectedNote >= 0 && m.selectedNote < len(m.notes) {
			n := m.notes[m.selectedNote]
			var chkDone, chkTotal int
			if len(n.Checklist) > 0 {
				chkTotal = len(n.Checklist)
				for _, it := range n.Checklist {
					if it.IsCompleted {
						chkDone++
					}
					checklistPreviews = append(checklistPreviews, ui.ChecklistItemPreview{
						Content:     it.Content,
						IsCompleted: it.IsCompleted,
					})
				}
			}
			note = ui.Note{
				Title:          n.Title,
				Content:        n.Content,
				Color:          n.Color,
				Labels:         n.Labels,
				Pinned:         n.Pinned,
				Archived:       n.Archived,
				Deleted:        n.Deleted,
				ChecklistTotal: chkTotal,
				ChecklistDone:  chkDone,
				ReminderText:   formatReminder(n.ReminderAt),
			}
		}
		return ui.RenderDetail(m.width, m.height, note, checklistPreviews, m.detailChecklistIndex)
	case ViewEditor:
		return ui.RenderEditor(m.width, m.height, m.editorTitle.View(), m.editorBody.View(), m.editorColor, m.editorField == EditorFieldTitle, m.editorField == EditorFieldColor, m.editorEditingIndex >= 0, m.editorConfirmDiscard)
	case ViewLabelManager:
		var noteLabels []string
		var noteTitle string
		if m.selectedNote >= 0 && m.selectedNote < len(m.notes) {
			noteLabels = m.notes[m.selectedNote].Labels
			noteTitle = m.notes[m.selectedNote].Title
			if noteTitle == "" {
				noteTitle = "Untitled"
			}
		}
		return ui.RenderLabelManager(m.width, m.height, m.labels, m.selectedLabel, noteLabels, noteTitle, m.labelInputActive, m.labelInput.View(), m.statusMsg, m.errMsg)
	default:
		notes := make([]ui.Note, 0, len(m.notes))
		for _, n := range m.notes {
			var chkDone, chkTotal int
			if len(n.Checklist) > 0 {
				chkTotal = len(n.Checklist)
				for _, it := range n.Checklist {
					if it.IsCompleted {
						chkDone++
					}
				}
			}
			notes = append(notes, ui.Note{
				Title:          n.Title,
				Content:        n.Content,
				Color:          n.Color,
				Labels:         n.Labels,
				Pinned:         n.Pinned,
				Archived:       n.Archived,
				Deleted:        n.Deleted,
				ChecklistTotal: chkTotal,
				ChecklistDone:  chkDone,
				ReminderText:   formatReminder(n.ReminderAt),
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
