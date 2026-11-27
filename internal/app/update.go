package app

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tahxin/keepcli/internal/config"
	"github.com/tahxin/keepcli/internal/label"
	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/search"
	"github.com/tahxin/keepcli/internal/ui"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeEditor()
		return m, nil
	case tea.MouseMsg:
		return m.updateMouse(msg)
	case notesLoadedMsg:
		m.allNotes = make([]Note, 0, len(msg.notes))
		for _, n := range msg.notes {
			m.allNotes = append(m.allNotes, appNoteFromNote(n))
		}
		m.applySidebarFilter()
		m.errMsg = ""
		return m, nil
	case labelsLoadedMsg:
		m.labels = msg.labels
		if m.selectedLabel >= len(m.labels) {
			m.selectedLabel = max(0, len(m.labels)-1)
		}
		m.errMsg = ""
		return m, nil
	case noteSavedMsg:
		appN := appNoteFromNote(msg.note)
		if msg.created {
			m.notes = append([]Note{appN}, m.notes...)
			m.allNotes = append([]Note{appN}, m.allNotes...)
			m.selectedNote = 0
		} else {
			for i := range m.notes {
				if m.notes[i].ID == appN.ID {
					m.notes[i] = appN
					m.selectedNote = i
					break
				}
			}
			for i := range m.allNotes {
				if m.allNotes[i].ID == appN.ID {
					m.allNotes[i] = appN
					break
				}
			}
		}
		m.statusMsg = "Saved"
		m.errMsg = ""
		if m.savePending {
			m.savePending = false
			m.closeEditor()
		}
		m.ensureNoteVisible()
		return m, nil
	case noteDeletedMsg:
		for i := range m.notes {
			if m.notes[i].ID == msg.id {
				m.notes = append(m.notes[:i], m.notes[i+1:]...)
				break
			}
		}
		if len(m.notes) == 0 {
			m.selectedNote = 0
		} else if m.selectedNote >= len(m.notes) {
			m.selectedNote = len(m.notes) - 1
		}
		m.pendingDeleteNote = nil
		m.pendingDeleteIndex = 0
		if m.selectedSidebar == 5 {
			for i := range m.allNotes {
				if m.allNotes[i].ID == msg.id {
					m.allNotes = append(m.allNotes[:i], m.allNotes[i+1:]...)
					break
				}
			}
			m.statusMsg = "Permanently deleted"
		} else {
			for i := range m.allNotes {
				if m.allNotes[i].ID == msg.id {
					m.allNotes[i].Deleted = true
					m.allNotes[i].Pinned = false
					break
				}
			}
			m.statusMsg = "Moved to Trash"
		}
		m.errMsg = ""
		m.ensureNoteVisible()
		return m, nil
	case errMsg:
		m.errMsg = msg.err.Error()
		if m.savePending {
			m.savePending = false
			m.statusMsg = ""
			if m.view != ViewEditor {
				m.view = ViewEditor
			}
		}
		if m.pendingDeleteNote != nil {
			n := *m.pendingDeleteNote
			idx := m.pendingDeleteIndex
			if idx < 0 {
				idx = 0
			}
			if idx > len(m.notes) {
				idx = len(m.notes)
			}
			m.notes = append(m.notes[:idx], append([]Note{n}, m.notes[idx:]...)...)
			m.allNotes = append([]Note(nil), m.notes...)
			m.selectedNote = idx
			m.pendingDeleteNote = nil
			m.pendingDeleteIndex = 0
			m.ensureNoteVisible()
		}
		return m, nil
	case tea.KeyMsg:
		if m.view == ViewEditor {
			return (&m).updateEditor(msg)
		}
		if m.view == ViewLabelManager {
			return (&m).updateLabelManager(msg)
		}
		return (&m).updateGlobal(msg)
	}
	return m, nil
}

func (m *Model) updateGlobal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.confirmPermDelete && m.view == ViewDashboard {
		m.confirmPermDelete = false
		if msg.String() == "y" || msg.String() == "Y" {
			cmd := m.permanentDeleteSelectedNote()
			return *m, cmd
		}
		m.statusMsg = "Permanent delete cancelled"
		return *m, nil
	}

	if m.searchActive && m.view == ViewDashboard {
		switch msg.String() {
		case "esc":
			m.searchActive = false
			m.searchInput.Blur()
			m.searchInput.SetValue("")
			if m.allNotes != nil {
				m.notes = append([]Note(nil), m.allNotes...)
				m.allNotes = nil
			}
			return *m, nil
		case "enter":
			m.searchActive = false
			m.searchInput.Blur()
			m.focus = FocusNotes
			return *m, nil
		default:
			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			m.applyFuzzySearch()
			return *m, cmd
		}
	}

	switch msg.String() {
	case "ctrl+c":
		return *m, tea.Quit
	case "q":
		if m.view == ViewDashboard {
			return *m, tea.Quit
		}
		return *m, nil
	case "?":
		switch m.view {
		case ViewDashboard:
			m.view = ViewHelp
		case ViewHelp:
			m.view = ViewDashboard
		}
		return *m, nil
	case "esc":
		if m.searchInput.Value() != "" {
			m.searchInput.SetValue("")
			if m.allNotes != nil {
				m.notes = append([]Note(nil), m.allNotes...)
				m.allNotes = nil
			} else if m.repo != nil {
				return *m, m.loadNotesCmd()
			}
			return *m, nil
		}
		if m.view == ViewDetail || m.view == ViewHelp {
			m.view = ViewDashboard
		}
		return *m, nil
	case "/":
		if m.view == ViewDashboard {
			m.searchActive = true
			m.allNotes = append([]Note(nil), m.notes...)
			m.searchInput.SetValue("")
			m.searchInput.Focus()
			return *m, nil
		}
		return *m, nil
	case "enter":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			m.view = ViewDetail
			m.detailChecklistIndex = 0
		}
		return *m, nil
	case "space", " ":
		if m.view == ViewDetail {
			cmd := m.toggleSelectedChecklistItem()
			return *m, cmd
		}
		return *m, nil
	case "n":
		if m.view == ViewDashboard {
			m.openNewEditor()
		}
		return *m, nil
	case "e":
		if (m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0) || (m.view == ViewDetail && m.selectedNote >= 0 && m.selectedNote < len(m.notes)) {
			m.openEditEditor(m.selectedNote)
		}
		return *m, nil
	case "p":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			cmd := m.togglePinSelectedNote()
			return *m, cmd
		}
		return *m, nil
	case "a":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			cmd := m.toggleArchiveSelectedNote()
			return *m, cmd
		}
		return *m, nil
	case "r":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			if m.selectedSidebar == 5 {
				cmd := m.restoreSelectedNote()
				return *m, cmd
			}
			cmd := m.toggleReminderSelectedNote()
			return *m, cmd
		}
		return *m, nil
	case "c":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			cmd := m.cycleColorSelectedNote()
			return *m, cmd
		}
		return *m, nil
	case "t":
		if m.view == ViewDashboard {
			m.theme = ui.ApplyTheme(ui.NextTheme(m.theme))
			m.statusMsg = "Theme: " + m.theme
			if m.configFilePath != "" {
				_ = config.Save(m.configFilePath, config.Config{
					Theme:        m.theme,
					DefaultColor: m.defaultColor,
					Autosave:     m.autosave,
				})
			}
			return *m, nil
		}
		return *m, nil
	case "l":
		if m.view == ViewDashboard {
			cmd := m.openLabelManager()
			return *m, cmd
		}
		return *m, nil
	case "d":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			if m.selectedSidebar == 5 {
				m.confirmPermDelete = true
				m.statusMsg = "Permanently delete note? Press y to confirm, any other key to cancel."
				return *m, nil
			}
			cmd := m.deleteSelectedNote()
			return *m, cmd
		}
		return *m, nil
	case "D":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 && m.selectedSidebar == 5 {
			m.confirmPermDelete = true
			m.statusMsg = "Permanently delete note? Press y to confirm, any other key to cancel."
			return *m, nil
		}
		return *m, nil
	case "up":
		if m.view == ViewDetail {
			if m.detailChecklistIndex > 0 {
				m.detailChecklistIndex--
			}
			return *m, nil
		}
		m.moveSelection(-1)
		return *m, nil
	case "down":
		if m.view == ViewDetail {
			if m.selectedNote < len(m.notes) && m.detailChecklistIndex < len(m.notes[m.selectedNote].Checklist)-1 {
				m.detailChecklistIndex++
			}
			return *m, nil
		}
		m.moveSelection(1)
		return *m, nil
	case "left":
		if m.view == ViewDashboard && m.focus == FocusNotes {
			m.focus = FocusSidebar
		}
		return *m, nil
	case "right":
		if m.view == ViewDashboard && m.focus == FocusSidebar {
			m.focus = FocusNotes
		}
		return *m, nil
	case "tab", "shift+tab":
		if m.view == ViewDashboard {
			if m.focus == FocusSidebar {
				m.focus = FocusNotes
			} else {
				m.focus = FocusSidebar
			}
		}
		return *m, nil
	}
	return *m, nil
}

func (m *Model) applyFuzzySearch() {
	if m.allNotes == nil {
		m.allNotes = append([]Note(nil), m.notes...)
	}
	pattern := strings.TrimSpace(m.searchInput.Value())
	if pattern == "" {
		m.notes = append([]Note(nil), m.allNotes...)
		m.selectedNote = 0
		m.ensureNoteVisible()
		return
	}
	domainNotes := make([]note.Note, 0, len(m.allNotes))
	for _, n := range m.allNotes {
		domainNotes = append(domainNotes, noteFromAppNote(n))
	}
	matched := search.FuzzyMatchNotes(domainNotes, pattern)
	matchedApp := make([]Note, 0, len(matched))
	for _, mn := range matched {
		matchedApp = append(matchedApp, appNoteFromNote(mn))
	}
	m.notes = matchedApp
	m.selectedNote = 0
	m.ensureNoteVisible()
}

func (m *Model) updateEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.editorConfirmDiscard {
		switch msg.String() {
		case "y", "Y", "enter":
			m.editorConfirmDiscard = false
			m.closeEditor()
			return *m, nil
		case "n", "N", "esc":
			m.editorConfirmDiscard = false
			return *m, nil
		}
		return *m, nil
	}

	switch msg.String() {
	case "ctrl+c":
		if m.editorDirty() {
			m.editorConfirmDiscard = true
			return *m, nil
		}
		return *m, tea.Quit
	case "ctrl+s":
		cmd := m.saveEditor()
		return *m, cmd
	case "esc":
		if m.editorDirty() {
			if m.autosave {
				m.statusMsg = "Saving..."
				cmd := m.saveEditor()
				return *m, cmd
			}
			m.editorConfirmDiscard = true
			return *m, nil
		}
		m.closeEditor()
		return *m, nil
	case "tab", "shift+tab":
		m.switchEditorField()
		return *m, nil
	}

	if m.editorField == EditorFieldColor {
		switch msg.String() {
		case "c", "C", "space", " ", "left", "right":
			m.editorColor = NextColor(m.editorColor)
			return *m, nil
		}
		return *m, nil
	}

	var cmd tea.Cmd
	if m.editorField == EditorFieldTitle {
		m.editorTitle, cmd = m.editorTitle.Update(msg)
	} else {
		m.editorBody, cmd = m.editorBody.Update(msg)
	}
	return *m, cmd
}

func (m *Model) openNewEditor() {
	m.editorTitle.SetValue("")
	m.editorBody.SetValue("")
	if m.defaultColor != "" {
		m.editorColor = m.defaultColor
	} else {
		m.editorColor = "default"
	}
	m.editorOriginalTitle = ""
	m.editorOriginalBody = ""
	m.editorOriginalColor = "default"
	m.editorEditingIndex = -1
	m.editorField = EditorFieldTitle
	m.editorConfirmDiscard = false
	m.editorTitle.Focus()
	m.editorBody.Blur()
	m.resizeEditor()
	m.view = ViewEditor
}

func (m *Model) openEditEditor(index int) {
	if index < 0 || index >= len(m.notes) {
		return
	}
	n := m.notes[index]
	m.editorTitle.SetValue(n.Title)
	m.editorBody.SetValue(n.Content)
	color := n.Color
	if color == "" {
		color = "default"
	}
	m.editorColor = color
	m.editorOriginalTitle = n.Title
	m.editorOriginalBody = n.Content
	m.editorOriginalColor = color
	m.editorEditingIndex = index
	m.editorField = EditorFieldTitle
	m.editorConfirmDiscard = false
	m.editorTitle.Focus()
	m.editorBody.Blur()
	m.resizeEditor()
	m.view = ViewEditor
}

func (m *Model) saveEditor() tea.Cmd {
	title := m.editorTitle.Value()
	content := m.editorBody.Value()
	color := m.editorColor
	if color == "" {
		color = "default"
	}
	if m.repo == nil {
		if m.editorEditingIndex >= 0 && m.editorEditingIndex < len(m.notes) {
			m.notes[m.editorEditingIndex].Title = title
			m.notes[m.editorEditingIndex].Content = content
			m.notes[m.editorEditingIndex].Color = color
			m.selectedNote = m.editorEditingIndex
			edited := m.notes[m.editorEditingIndex]
			for i := range m.allNotes {
				if (edited.ID != 0 && m.allNotes[i].ID == edited.ID) || (edited.ID == 0 && m.allNotes[i].Title == m.editorOriginalTitle && m.allNotes[i].Content == m.editorOriginalBody) {
					m.allNotes[i] = edited
					break
				}
			}
		} else {
			newNote := Note{Title: title, Content: content, Color: color}
			m.notes = append([]Note{newNote}, m.notes...)
			m.allNotes = append([]Note{newNote}, m.allNotes...)
			m.selectedNote = 0
		}
		m.editorConfirmDiscard = false
		m.closeEditor()
		return nil
	}

	var n Note
	created := m.editorEditingIndex < 0
	if !created && m.editorEditingIndex >= 0 && m.editorEditingIndex < len(m.notes) {
		n = m.notes[m.editorEditingIndex]
	}
	n.Title = title
	n.Content = content
	n.Color = color
	m.editorConfirmDiscard = false
	m.savePending = true
	m.statusMsg = "Saving..."
	m.errMsg = ""
	repo := m.repo
	return func() tea.Msg {
		var (
			saved note.Note
			err   error
		)
		if created {
			saved, err = repo.Create(context.Background(), noteFromAppNote(n))
		} else {
			saved, err = repo.Update(context.Background(), noteFromAppNote(n))
		}
		if err != nil {
			return errMsg{err: err}
		}
		return noteSavedMsg{note: saved, created: created}
	}
}

func (m *Model) saveEditorCmd() tea.Cmd {
	return m.saveEditor()
}

func (m *Model) closeEditor() {
	m.editorTitle.Blur()
	m.editorBody.Blur()
	m.view = ViewDashboard
}

func (m *Model) switchEditorField() {
	switch m.editorField {
	case EditorFieldTitle:
		m.editorField = EditorFieldBody
		m.editorTitle.Blur()
		m.editorBody.Focus()
	case EditorFieldBody:
		m.editorField = EditorFieldColor
		m.editorTitle.Blur()
		m.editorBody.Blur()
	case EditorFieldColor:
		m.editorField = EditorFieldTitle
		m.editorBody.Blur()
		m.editorTitle.Focus()
	}
}

func (m *Model) togglePinSelectedNote() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	m.notes[m.selectedNote].Pinned = !m.notes[m.selectedNote].Pinned
	pinned := m.notes[m.selectedNote].Pinned
	id := m.notes[m.selectedNote].ID
	if pinned {
		m.statusMsg = "Pinned"
	} else {
		m.statusMsg = "Unpinned"
	}
	if m.repo == nil || id == 0 {
		return nil
	}
	repo := m.repo
	return func() tea.Msg {
		var err error
		if pinned {
			err = repo.Pin(context.Background(), id)
		} else {
			err = repo.Unpin(context.Background(), id)
		}
		if err != nil {
			return errMsg{err: err}
		}
		return nil
	}
}

func (m *Model) toggleArchiveSelectedNote() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	m.notes[m.selectedNote].Archived = !m.notes[m.selectedNote].Archived
	archived := m.notes[m.selectedNote].Archived
	id := m.notes[m.selectedNote].ID
	if archived {
		m.statusMsg = "Archived"
	} else {
		m.statusMsg = "Restored"
	}
	if m.repo == nil || id == 0 {
		return nil
	}
	repo := m.repo
	return func() tea.Msg {
		var err error
		if archived {
			err = repo.Archive(context.Background(), id)
		} else {
			err = repo.Restore(context.Background(), id)
		}
		if err != nil {
			return errMsg{err: err}
		}
		return nil
	}
}

func (m *Model) toggleReminderSelectedNote() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	var newReminder *time.Time
	if m.notes[m.selectedNote].ReminderAt == nil {
		tomorrow := time.Now().Add(24 * time.Hour)
		t := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 9, 0, 0, 0, time.Local)
		newReminder = &t
		m.notes[m.selectedNote].ReminderAt = newReminder
		m.statusMsg = "Reminder set: Tomorrow 09:00"
	} else {
		m.notes[m.selectedNote].ReminderAt = nil
		m.statusMsg = "Reminder cleared"
	}
	id := m.notes[m.selectedNote].ID
	if m.repo == nil || id == 0 {
		return nil
	}
	repo := m.repo
	return func() tea.Msg {
		err := repo.SetReminder(context.Background(), id, newReminder)
		if err != nil {
			return errMsg{err: err}
		}
		return nil
	}
}

func (m *Model) toggleSelectedChecklistItem() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	n := &m.notes[m.selectedNote]
	if len(n.Checklist) == 0 || m.detailChecklistIndex < 0 || m.detailChecklistIndex >= len(n.Checklist) {
		return nil
	}
	it := &n.Checklist[m.detailChecklistIndex]
	it.IsCompleted = !it.IsCompleted
	itemID := it.ID
	if it.IsCompleted {
		m.statusMsg = "Completed: " + it.Content
	} else {
		m.statusMsg = "Incomplete: " + it.Content
	}
	if m.repo == nil || itemID == 0 {
		return nil
	}
	repo := m.repo
	return func() tea.Msg {
		err := repo.ToggleChecklistItem(context.Background(), itemID)
		if err != nil {
			return errMsg{err: err}
		}
		return nil
	}
}

func (m *Model) cycleColorSelectedNote() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	next := NextColor(m.notes[m.selectedNote].Color)
	m.notes[m.selectedNote].Color = next
	m.statusMsg = "Color: " + next
	id := m.notes[m.selectedNote].ID
	if m.repo == nil || id == 0 {
		return nil
	}
	repo := m.repo
	n := noteFromAppNote(m.notes[m.selectedNote])
	return func() tea.Msg {
		_, err := repo.Update(context.Background(), n)
		if err != nil {
			return errMsg{err: err}
		}
		return nil
	}
}

func (m *Model) deleteSelectedNote() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	deleted := m.notes[m.selectedNote]
	id := deleted.ID
	idx := m.selectedNote
	m.notes = append(m.notes[:m.selectedNote], m.notes[m.selectedNote+1:]...)
	for i := range m.allNotes {
		if (id != 0 && m.allNotes[i].ID == id) || (id == 0 && m.allNotes[i].Title == deleted.Title && m.allNotes[i].Content == deleted.Content) {
			m.allNotes[i].Deleted = true
			m.allNotes[i].Pinned = false
			break
		}
	}
	if len(m.notes) == 0 {
		m.selectedNote = 0
	} else if m.selectedNote >= len(m.notes) {
		m.selectedNote = len(m.notes) - 1
	}
	m.statusMsg = "Moved to Trash"
	m.ensureNoteVisible()
	if m.repo == nil || id == 0 {
		return nil
	}
	m.pendingDeleteNote = &deleted
	m.pendingDeleteIndex = idx
	repo := m.repo
	return func() tea.Msg {
		if err := repo.SoftDelete(context.Background(), id); err != nil {
			return errMsg{err: err}
		}
		return noteDeletedMsg{id: id}
	}
}

func (m *Model) restoreSelectedNote() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	restored := m.notes[m.selectedNote]
	id := restored.ID
	m.notes = append(m.notes[:m.selectedNote], m.notes[m.selectedNote+1:]...)
	for i := range m.allNotes {
		if (id != 0 && m.allNotes[i].ID == id) || (id == 0 && m.allNotes[i].Title == restored.Title && m.allNotes[i].Content == restored.Content) {
			m.allNotes[i].Deleted = false
			m.allNotes[i].Archived = false
			break
		}
	}
	if len(m.notes) == 0 {
		m.selectedNote = 0
	} else if m.selectedNote >= len(m.notes) {
		m.selectedNote = len(m.notes) - 1
	}
	m.statusMsg = "Restored from Trash"
	m.ensureNoteVisible()
	if m.repo == nil || id == 0 {
		return nil
	}
	repo := m.repo
	return func() tea.Msg {
		if err := repo.Restore(context.Background(), id); err != nil {
			return errMsg{err: err}
		}
		return nil
	}
}

func (m *Model) permanentDeleteSelectedNote() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	deleted := m.notes[m.selectedNote]
	id := deleted.ID
	idx := m.selectedNote
	m.notes = append(m.notes[:m.selectedNote], m.notes[m.selectedNote+1:]...)
	for i := range m.allNotes {
		if (id != 0 && m.allNotes[i].ID == id) || (id == 0 && m.allNotes[i].Title == deleted.Title && m.allNotes[i].Content == deleted.Content) {
			m.allNotes = append(m.allNotes[:i], m.allNotes[i+1:]...)
			break
		}
	}
	if len(m.notes) == 0 {
		m.selectedNote = 0
	} else if m.selectedNote >= len(m.notes) {
		m.selectedNote = len(m.notes) - 1
	}
	m.statusMsg = "Permanently deleted"
	m.ensureNoteVisible()
	if m.repo == nil || id == 0 {
		return nil
	}
	m.pendingDeleteNote = &deleted
	m.pendingDeleteIndex = idx
	repo := m.repo
	return func() tea.Msg {
		if err := repo.Delete(context.Background(), id); err != nil {
			return errMsg{err: err}
		}
		return noteDeletedMsg{id: id}
	}
}

func (m *Model) openLabelManager() tea.Cmd {
	m.view = ViewLabelManager
	m.labelInputActive = false
	m.labelInput.Blur()
	m.labelInput.SetValue("")
	m.errMsg = ""
	if m.labelRepo == nil {
		seen := make(map[string]bool)
		var list []label.Label
		for _, n := range m.allNotes {
			for _, name := range n.Labels {
				norm := strings.TrimPrefix(name, "#")
				if norm == "" || seen[strings.ToLower(norm)] {
					continue
				}
				seen[strings.ToLower(norm)] = true
				list = append(list, label.Label{ID: int64(len(list) + 1), Name: norm})
			}
		}
		m.labels = list
		if m.selectedLabel >= len(m.labels) {
			m.selectedLabel = max(0, len(m.labels)-1)
		}
		return nil
	}
	lr := m.labelRepo
	return func() tea.Msg {
		labels, err := lr.List(context.Background())
		if err != nil {
			return errMsg{err: err}
		}
		return labelsLoadedMsg{labels: labels}
	}
}

func (m *Model) updateLabelManager(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.labelInputActive {
		switch msg.String() {
		case "esc":
			m.labelInputActive = false
			m.labelInput.Blur()
			m.labelInput.SetValue("")
			return *m, nil
		case "enter":
			name := strings.TrimSpace(strings.TrimPrefix(m.labelInput.Value(), "#"))
			m.labelInputActive = false
			m.labelInput.Blur()
			m.labelInput.SetValue("")
			if name == "" {
				return *m, nil
			}
			if m.labelRepo == nil {
				m.labels = append(m.labels, label.Label{ID: int64(len(m.labels) + 1), Name: name})
				m.selectedLabel = len(m.labels) - 1
				m.statusMsg = "Label created: #" + name
				return *m, nil
			}
			lr := m.labelRepo
			return *m, func() tea.Msg {
				if _, err := lr.Create(context.Background(), name, "default"); err != nil {
					return errMsg{err: err}
				}
				labels, err := lr.List(context.Background())
				if err != nil {
					return errMsg{err: err}
				}
				return labelsLoadedMsg{labels: labels}
			}
		default:
			var cmd tea.Cmd
			m.labelInput, cmd = m.labelInput.Update(msg)
			return *m, cmd
		}
	}

	switch msg.String() {
	case "ctrl+c":
		return *m, tea.Quit
	case "esc", "l":
		m.view = ViewDashboard
		m.errMsg = ""
		return *m, nil
	case "up":
		if m.selectedLabel > 0 {
			m.selectedLabel--
		}
		return *m, nil
	case "down":
		if m.selectedLabel < len(m.labels)-1 {
			m.selectedLabel++
		}
		return *m, nil
	case "n":
		m.labelInputActive = true
		m.labelInput.SetValue("")
		m.labelInput.Focus()
		return *m, nil
	case "d":
		if m.selectedLabel < 0 || m.selectedLabel >= len(m.labels) {
			return *m, nil
		}
		lbl := m.labels[m.selectedLabel]
		m.labels = append(m.labels[:m.selectedLabel], m.labels[m.selectedLabel+1:]...)
		if m.selectedLabel >= len(m.labels) && m.selectedLabel > 0 {
			m.selectedLabel--
		}
		m.removeLabelFromNotes(lbl.Name)
		m.statusMsg = "Deleted label #" + strings.TrimPrefix(lbl.Name, "#")
		if m.labelRepo == nil {
			return *m, nil
		}
		lr := m.labelRepo
		return *m, func() tea.Msg {
			if err := lr.Delete(context.Background(), lbl.ID); err != nil {
				return errMsg{err: err}
			}
			return nil
		}
	case "enter", " ":
		if m.selectedLabel < 0 || m.selectedLabel >= len(m.labels) || m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
			return *m, nil
		}
		lbl := m.labels[m.selectedLabel]
		n := &m.notes[m.selectedNote]
		assigned := m.toggleNoteLabel(n, lbl.Name)
		if assigned {
			m.statusMsg = "Assigned #" + strings.TrimPrefix(lbl.Name, "#")
		} else {
			m.statusMsg = "Removed #" + strings.TrimPrefix(lbl.Name, "#")
		}
		if m.labelRepo == nil || n.ID == 0 {
			return *m, nil
		}
		lr := m.labelRepo
		noteID := n.ID
		labelID := lbl.ID
		return *m, func() tea.Msg {
			if assigned {
				if err := lr.Assign(context.Background(), noteID, labelID); err != nil {
					return errMsg{err: err}
				}
			} else {
				if err := lr.Unassign(context.Background(), noteID, labelID); err != nil {
					return errMsg{err: err}
				}
			}
			return nil
		}
	}
	return *m, nil
}

func (m *Model) toggleNoteLabel(n *Note, labelName string) bool {
	norm := strings.ToLower(strings.TrimPrefix(labelName, "#"))
	idx := -1
	for i, existing := range n.Labels {
		if strings.ToLower(strings.TrimPrefix(existing, "#")) == norm {
			idx = i
			break
		}
	}
	assigned := false
	if idx >= 0 {
		n.Labels = append(n.Labels[:idx], n.Labels[idx+1:]...)
	} else {
		n.Labels = append(n.Labels, strings.TrimPrefix(labelName, "#"))
		assigned = true
	}
	for i := range m.allNotes {
		if (n.ID != 0 && m.allNotes[i].ID == n.ID) || (n.ID == 0 && m.allNotes[i].Title == n.Title && m.allNotes[i].Content == n.Content) {
			m.allNotes[i].Labels = append([]string(nil), n.Labels...)
			break
		}
	}
	return assigned
}

func (m *Model) removeLabelFromNotes(labelName string) {
	norm := strings.ToLower(strings.TrimPrefix(labelName, "#"))
	filter := func(labels []string) []string {
		out := labels[:0]
		for _, l := range labels {
			if strings.ToLower(strings.TrimPrefix(l, "#")) != norm {
				out = append(out, l)
			}
		}
		return out
	}
	for i := range m.notes {
		m.notes[i].Labels = filter(m.notes[i].Labels)
	}
	for i := range m.allNotes {
		m.allNotes[i].Labels = filter(m.allNotes[i].Labels)
	}
}

func (m *Model) resizeEditor() {
	w := m.width - 10
	if w < 30 {
		w = 30
	}
	if w > 100 {
		w = 100
	}
	m.editorTitle.Width = w
	m.editorBody.SetWidth(w)
	h := m.height - 12
	if h < 5 {
		h = 5
	}
	m.editorBody.SetHeight(h)
}

func (m Model) updateMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.view != ViewDashboard {
		return m, nil
	}
	if msg.Action != tea.MouseActionPress && msg.Action != tea.MouseActionRelease {
		// handle wheel which may come as press in some terminals
	}
	if msg.Button == tea.MouseButtonWheelUp {
		m.moveSelection(-1)
		return m, nil
	}
	if msg.Button == tea.MouseButtonWheelDown {
		m.moveSelection(1)
		return m, nil
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}

	if idx, ok := ui.SidebarHitIndex(m.width, m.height, msg.Y, len(m.sidebarItems)); ok && msg.X < 24 {
		m.selectedSidebar = idx
		m.focus = FocusSidebar
		m.applySidebarFilter()
		return m, nil
	}

	if idx, ok := ui.NoteIndexAt(m.width, m.height, msg.X, msg.Y, len(m.notes), m.noteScrollOffset); ok {
		if m.focus == FocusNotes && m.selectedNote == idx {
			m.view = ViewDetail
			m.detailChecklistIndex = 0
		} else {
			m.selectedNote = idx
			m.focus = FocusNotes
			m.ensureNoteVisible()
		}
		return m, nil
	}
	return m, nil
}

func (m *Model) applySidebarFilter() {
	if m.allNotes == nil {
		m.allNotes = append([]Note(nil), m.notes...)
	}
	switch m.selectedSidebar {
	case 1: // Pinned
		var filtered []Note
		for _, n := range m.allNotes {
			if n.Pinned && !n.Deleted {
				filtered = append(filtered, n)
			}
		}
		m.notes = filtered
	case 2: // Reminders
		var filtered []Note
		for _, n := range m.allNotes {
			if n.ReminderAt != nil && !n.Deleted {
				filtered = append(filtered, n)
			}
		}
		m.notes = filtered
	case 3: // Labels
		var filtered []Note
		for _, n := range m.allNotes {
			if len(n.Labels) > 0 && !n.Deleted {
				filtered = append(filtered, n)
			}
		}
		m.notes = filtered
	case 4: // Archive
		var filtered []Note
		for _, n := range m.allNotes {
			if n.Archived && !n.Deleted {
				filtered = append(filtered, n)
			}
		}
		m.notes = filtered
	case 5: // Trash
		var filtered []Note
		for _, n := range m.allNotes {
			if n.Deleted {
				filtered = append(filtered, n)
			}
		}
		m.notes = filtered
	default: // 0: Notes
		var filtered []Note
		for _, n := range m.allNotes {
			if !n.Archived && !n.Deleted {
				filtered = append(filtered, n)
			}
		}
		m.notes = filtered
	}
	m.selectedNote = 0
	m.ensureNoteVisible()
}

func (m *Model) moveSelection(delta int) {
	if m.view != ViewDashboard {
		return
	}
	switch m.focus {
	case FocusSidebar:
		if len(m.sidebarItems) == 0 {
			return
		}
		next := m.selectedSidebar + delta
		if next < 0 {
			next = 0
		}
		if next >= len(m.sidebarItems) {
			next = len(m.sidebarItems) - 1
		}
		m.selectedSidebar = next
		m.applySidebarFilter()
	case FocusNotes:
		if len(m.notes) == 0 {
			return
		}
		next := m.selectedNote + delta
		if next < 0 {
			next = 0
		}
		if next >= len(m.notes) {
			next = len(m.notes) - 1
		}
		m.selectedNote = next
		m.ensureNoteVisible()
	}
}
