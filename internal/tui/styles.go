package tui

import "github.com/charmbracelet/lipgloss"

var (
	green  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	purple = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))
	dim    = lipgloss.NewStyle().Faint(true)

	headerStyle  = lipgloss.NewStyle().Bold(true).Padding(0, 1)
	helpBarStyle = lipgloss.NewStyle().Faint(true).Padding(0, 1)
	cursorStyle  = lipgloss.NewStyle().Background(lipgloss.Color("236"))
	checkOn      = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).SetString("[x]")
	checkOff     = lipgloss.NewStyle().Faint(true).SetString("[ ]")
)
