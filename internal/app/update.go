package app

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tahxin/keepcli/internal/note"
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
		m.notes = make([]Note, 0, len(msg.notes))
		for _, n := range msg.notes {
			m.notes = append(m.notes, appNoteFromNote(n))
		}
		if m.selectedNote >= len(m.notes) {
			m.selectedNote = max(0, len(m.notes)-1)
		}
		m.ensureNoteVisible()
		m.errMsg = ""
		return m, nil
	case noteSavedMsg:
		appN := appNoteFromNote(msg.note)
		if msg.created {
			m.notes = append([]Note{appN}, m.notes...)
			m.selectedNote = 0
		} else {
			for i := range m.notes {
				if m.notes[i].ID == appN.ID {
					m.notes[i] = appN
					m.selectedNote = i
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
		m.statusMsg = "Deleted"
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
			m.selectedNote = idx
			m.pendingDeleteNote = nil
			m.pendingDeleteIndex = 0
			m.ensureNoteVisible()
		}
		return m, nil
	case tea.KeyMsg:
		if m.view == ViewEditor {
			return m.updateEditor(msg)
		}
		return m.updateGlobal(msg)
	}
	return m, nil
}

func (m Model) updateGlobal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q":
		if m.view == ViewDashboard {
			return m, tea.Quit
		}
		return m, nil
	case "?":
		if m.view == ViewDashboard {
			m.view = ViewHelp
		} else if m.view == ViewHelp {
			m.view = ViewDashboard
		}
		return m, nil
	case "esc":
		if m.view == ViewDetail || m.view == ViewHelp {
			m.view = ViewDashboard
		}
		return m, nil
	case "enter":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			m.view = ViewDetail
		}
		return m, nil
	case "n":
		if m.view == ViewDashboard {
			m.openNewEditor()
		}
		return m, nil
	case "e":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			m.openEditEditor(m.selectedNote)
		}
		return m, nil
	case "d":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			cmd := m.deleteSelectedNote()
			return m, cmd
		}
		return m, nil
	case "up":
		m.moveSelection(-1)
		return m, nil
	case "down":
		m.moveSelection(1)
		return m, nil
	case "left":
		if m.view == ViewDashboard && m.focus == FocusNotes {
			m.focus = FocusSidebar
		}
		return m, nil
	case "right":
		if m.view == ViewDashboard && m.focus == FocusSidebar {
			m.focus = FocusNotes
		}
		return m, nil
	}
	return m, nil
}

func (m Model) updateEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.editorConfirmDiscard {
		switch msg.String() {
		case "y", "Y", "enter":
			m.editorConfirmDiscard = false
			m.closeEditor()
			return m, nil
		case "n", "N", "esc":
			m.editorConfirmDiscard = false
			return m, nil
		}
		return m, nil
	}

	switch msg.String() {
	case "ctrl+c":
		if m.editorDirty() {
			m.editorConfirmDiscard = true
			return m, nil
		}
		return m, tea.Quit
	case "ctrl+s":
		cmd := m.saveEditor()
		return m, cmd
	case "esc":
		if m.editorDirty() {
			m.editorConfirmDiscard = true
			return m, nil
		}
		m.closeEditor()
		return m, nil
	case "tab", "shift+tab":
		m.switchEditorField()
		return m, nil
	}

	var cmd tea.Cmd
	if m.editorField == EditorFieldTitle {
		m.editorTitle, cmd = m.editorTitle.Update(msg)
	} else {
		m.editorBody, cmd = m.editorBody.Update(msg)
	}
	return m, cmd
}

func (m *Model) openNewEditor() {
	m.editorTitle.SetValue("")
	m.editorBody.SetValue("")
	m.editorOriginalTitle = ""
	m.editorOriginalBody = ""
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
	m.editorOriginalTitle = n.Title
	m.editorOriginalBody = n.Content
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
	if m.repo == nil {
		if m.editorEditingIndex >= 0 && m.editorEditingIndex < len(m.notes) {
			m.notes[m.editorEditingIndex].Title = title
			m.notes[m.editorEditingIndex].Content = content
			m.selectedNote = m.editorEditingIndex
		} else {
			m.notes = append([]Note{{Title: title, Content: content, Color: "default"}}, m.notes...)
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
	if n.Color == "" {
		n.Color = "default"
	}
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
	if m.editorField == EditorFieldTitle {
		m.editorField = EditorFieldBody
		m.editorTitle.Blur()
		m.editorBody.Focus()
		return
	}
	m.editorField = EditorFieldTitle
	m.editorBody.Blur()
	m.editorTitle.Focus()
}

func (m *Model) deleteSelectedNote() tea.Cmd {
	if m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
		return nil
	}
	deleted := m.notes[m.selectedNote]
	id := deleted.ID
	idx := m.selectedNote
	m.notes = append(m.notes[:m.selectedNote], m.notes[m.selectedNote+1:]...)
	if len(m.notes) == 0 {
		m.selectedNote = 0
	} else if m.selectedNote >= len(m.notes) {
		m.selectedNote = len(m.notes) - 1
	}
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
		return m, nil
	}

	if idx, ok := ui.NoteIndexAt(m.width, m.height, msg.X, msg.Y, len(m.notes), m.noteScrollOffset); ok {
		if m.focus == FocusNotes && m.selectedNote == idx {
			m.view = ViewDetail
		} else {
			m.selectedNote = idx
			m.focus = FocusNotes
			m.ensureNoteVisible()
		}
		return m, nil
	}
	return m, nil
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
