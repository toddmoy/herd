package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/toddmoy/herd/internal/git"
)

var (
	green  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	purple = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))
	dim    = lipgloss.NewStyle().Faint(true)
	header = lipgloss.NewStyle().Bold(true)
)

// RenderTable renders a styled lipgloss table for interactive terminals.
func RenderTable(repos []git.RepoInfo) string {
	rows := make([][]string, len(repos))
	for i, r := range repos {
		rows[i] = []string{
			r.Name,
			styleBranch(r.Branch),
			styleStatus(r),
			styleSync(r),
		}
	}

	t := table.New().
		Border(lipgloss.HiddenBorder()).
		Headers(
			header.Render("REPO"),
			header.Render("BRANCH"),
			header.Render("STATUS"),
			header.Render("SYNC"),
		).
		Rows(rows...)

	return t.Render()
}

func styleBranch(branch string) string {
	switch branch {
	case "main", "master":
		return dim.Render(branch)
	default:
		return purple.Render(branch)
	}
}

func styleStatus(r git.RepoInfo) string {
	if r.Error != nil {
		return yellow.Render("error")
	}
	if r.Dirty {
		return yellow.Render("dirty")
	}
	return green.Render("clean")
}

func styleSync(r git.RepoInfo) string {
	sym := r.SyncSymbol()
	switch {
	case r.Error != nil:
		return yellow.Render(sym)
	case sym == "✓":
		return green.Render(sym)
	case r.Ahead == -1:
		return dim.Render(sym)
	default:
		return yellow.Render(sym)
	}
}
