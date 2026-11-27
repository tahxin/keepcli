package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var AvailableThemes = []string{"auto", "dark", "light", "terminal"}

var (
	ColorBorder      lipgloss.TerminalColor = lipgloss.AdaptiveColor{Light: "#555555", Dark: "#777777"}
	ColorAccent      lipgloss.TerminalColor = lipgloss.AdaptiveColor{Light: "#1D4ED8", Dark: "#7AA2F7"}
	ColorMuted       lipgloss.TerminalColor = lipgloss.AdaptiveColor{Light: "#666666", Dark: "#999999"}
	ColorSelectedBg  lipgloss.TerminalColor = lipgloss.AdaptiveColor{Light: "#DCEAFE", Dark: "#243B53"}
	ColorSelectedFg  lipgloss.TerminalColor = lipgloss.AdaptiveColor{Light: "#111111", Dark: "#FFFFFF"}
	ColorNormalFg    lipgloss.TerminalColor = lipgloss.AdaptiveColor{Light: "#222222", Dark: "#DDDDDD"}
	ColorCardBorder  lipgloss.TerminalColor = lipgloss.AdaptiveColor{Light: "#999999", Dark: "#555555"}
	ColorFocusBorder lipgloss.TerminalColor = lipgloss.AdaptiveColor{Light: "#1D4ED8", Dark: "#7AA2F7"}
)

// ApplyTheme updates the active UI color palette and returns the normalized theme name.
func ApplyTheme(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "dark":
		ColorBorder = lipgloss.Color("#777777")
		ColorAccent = lipgloss.Color("#7AA2F7")
		ColorMuted = lipgloss.Color("#999999")
		ColorSelectedBg = lipgloss.Color("#243B53")
		ColorSelectedFg = lipgloss.Color("#FFFFFF")
		ColorNormalFg = lipgloss.Color("#DDDDDD")
		ColorCardBorder = lipgloss.Color("#555555")
		ColorFocusBorder = lipgloss.Color("#7AA2F7")
		return "dark"
	case "light":
		ColorBorder = lipgloss.Color("#555555")
		ColorAccent = lipgloss.Color("#1D4ED8")
		ColorMuted = lipgloss.Color("#666666")
		ColorSelectedBg = lipgloss.Color("#DCEAFE")
		ColorSelectedFg = lipgloss.Color("#111111")
		ColorNormalFg = lipgloss.Color("#222222")
		ColorCardBorder = lipgloss.Color("#999999")
		ColorFocusBorder = lipgloss.Color("#1D4ED8")
		return "light"
	case "terminal":
		ColorBorder = lipgloss.Color("8")
		ColorAccent = lipgloss.Color("4")
		ColorMuted = lipgloss.Color("8")
		ColorSelectedBg = lipgloss.Color("4")
		ColorSelectedFg = lipgloss.Color("15")
		ColorNormalFg = lipgloss.NoColor{}
		ColorCardBorder = lipgloss.Color("8")
		ColorFocusBorder = lipgloss.Color("4")
		return "terminal"
	default:
		ColorBorder = lipgloss.AdaptiveColor{Light: "#555555", Dark: "#777777"}
		ColorAccent = lipgloss.AdaptiveColor{Light: "#1D4ED8", Dark: "#7AA2F7"}
		ColorMuted = lipgloss.AdaptiveColor{Light: "#666666", Dark: "#999999"}
		ColorSelectedBg = lipgloss.AdaptiveColor{Light: "#DCEAFE", Dark: "#243B53"}
		ColorSelectedFg = lipgloss.AdaptiveColor{Light: "#111111", Dark: "#FFFFFF"}
		ColorNormalFg = lipgloss.AdaptiveColor{Light: "#222222", Dark: "#DDDDDD"}
		ColorCardBorder = lipgloss.AdaptiveColor{Light: "#999999", Dark: "#555555"}
		ColorFocusBorder = lipgloss.AdaptiveColor{Light: "#1D4ED8", Dark: "#7AA2F7"}
		return "auto"
	}
}

// NextTheme returns the next theme name after current.
func NextTheme(current string) string {
	for i, t := range AvailableThemes {
		if strings.EqualFold(t, current) {
			return AvailableThemes[(i+1)%len(AvailableThemes)]
		}
	}
	return "dark"
}

func HeaderStyle(width int) lipgloss.Style {
	if width < 20 {
		width = 20
	}
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorAccent).
		Padding(0, 1).
		Width(width)
}

func SidebarStyle(width int) lipgloss.Style {
	if width < 16 {
		width = 16
	}
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(ColorBorder).
		Padding(0, 1).
		Width(width)
}

func SidebarItemStyle(selected, focused bool) lipgloss.Style {
	s := lipgloss.NewStyle().Foreground(ColorNormalFg).Padding(0, 1)
	if selected {
		s = s.Bold(true)
		if focused {
			s = s.Foreground(ColorSelectedFg).Background(ColorSelectedBg)
		} else {
			s = s.Foreground(ColorAccent)
		}
	}
	return s
}

func CardStyle(selected, focused bool, width int) lipgloss.Style {
	if width < 18 {
		width = 18
	}
	borderStyle := lipgloss.RoundedBorder()
	border := ColorCardBorder
	if selected && focused {
		borderStyle = lipgloss.ThickBorder()
		border = ColorFocusBorder
	} else if selected {
		border = ColorAccent
	}
	s := lipgloss.NewStyle().
		Border(borderStyle).
		BorderForeground(border).
		Padding(0, 1).
		Width(width)
	if selected {
		s = s.Bold(true)
	}
	return s
}

func DetailStyle(width int) lipgloss.Style {
	if width < 20 {
		width = 20
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorFocusBorder).
		Padding(1, 2).
		Width(width)
}

func HelpStyle(width int) lipgloss.Style {
	if width < 20 {
		width = 20
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent).
		Padding(1, 2).
		Width(width)
}

func FooterStyle(width int) lipgloss.Style {
	if width < 20 {
		width = 20
	}
	return lipgloss.NewStyle().
		Foreground(ColorMuted).
		Padding(0, 1).
		Width(width)
}

func MutedStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorMuted)
}
