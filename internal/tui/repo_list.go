package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/toddmoy/herd/internal/git"
)

type repoItem struct {
	git.RepoInfo
	opStatus string // "", "fetching...", "pulling...", "done", "error: ..."
}

func renderRepoRow(r repoItem, isCursor, isSelected bool, width int) string {
	// Checkbox
	check := checkOff.String()
	if isSelected {
		check = checkOn.String()
	}

	// Cursor marker
	cursor := "  "
	if isCursor {
		cursor = "> "
	}

	// Branch
	branch := styleBranch(r.Branch)

	// Status
	status := styleStatus(r.RepoInfo)

	// Sync or operation status
	sync := r.opStatus
	if sync == "" {
		sync = styleSync(r.RepoInfo)
	}

	// Name column — pad to 20 chars
	name := fmt.Sprintf("%-20s", r.Name)
	if len(r.Name) > 20 {
		name = r.Name[:20]
	}

	row := fmt.Sprintf("%s%s %s  %s  %s  %s", cursor, check, name, branch, status, sync)

	if isCursor {
		// Apply cursor background across the full width
		padded := row
		if width > 0 {
			visible := lipgloss.Width(row)
			if visible < width {
				padded = row + strings.Repeat(" ", width-visible)
			}
		}
		return cursorStyle.Render(padded)
	}
	return row
}

func styleBranch(branch string) string {
	styled := branch
	if len(branch) > 15 {
		styled = branch[:15]
	}
	styled = fmt.Sprintf("%-15s", styled)
	switch branch {
	case "main", "master":
		return dim.Render(styled)
	default:
		return purple.Render(styled)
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
