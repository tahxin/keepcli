package app

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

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
		m.notes = make([]Note, 0, len(msg.notes))
		for _, n := range msg.notes {
			m.notes = append(m.notes, appNoteFromNote(n))
		}
		m.allNotes = append([]Note(nil), m.notes...)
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
		m.allNotes = append([]Note(nil), m.notes...)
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
		m.allNotes = append([]Note(nil), m.notes...)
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
		return (&m).updateGlobal(msg)
	}
	return m, nil
}

func (m *Model) updateGlobal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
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
		if m.view == ViewDashboard {
			m.view = ViewHelp
		} else if m.view == ViewHelp {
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
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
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
	case "d":
		if m.view == ViewDashboard && m.focus == FocusNotes && len(m.notes) > 0 {
			cmd := m.deleteSelectedNote()
			return *m, cmd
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
	m.editorColor = "default"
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
		} else {
			m.notes = append([]Note{{Title: title, Content: content, Color: color}}, m.notes...)
			m.selectedNote = 0
		}
		m.allNotes = append([]Note(nil), m.notes...)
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
	m.allNotes = append([]Note(nil), m.notes...)
	if len(m.notes) == 0 {
		m.selectedNote = 0
	} else if m.selectedNote >= len(m.notes) {
		m.selectedNote = len(m.notes) - 1
	}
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
