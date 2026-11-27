package app

import tea "github.com/charmbracelet/bubbletea"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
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
	}
}
