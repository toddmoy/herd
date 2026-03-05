package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/toddmoy/herd/internal/git"
)

type inspectDoneMsg struct{ repos []git.RepoInfo }
type fetchDoneMsg struct {
	index int
	err   error
}
type pullDoneMsg struct {
	index  int
	output string
	err    error
}

func inspectAllCmd(paths []string) tea.Cmd {
	return func() tea.Msg {
		return inspectDoneMsg{repos: git.InspectAll(paths, 8)}
	}
}

func fetchRepoCmd(index int, path string) tea.Cmd {
	return func() tea.Msg {
		_, err := git.RunGit(path, "fetch")
		return fetchDoneMsg{index: index, err: err}
	}
}

func pullRepoCmd(index int, path string) tea.Cmd {
	return func() tea.Msg {
		out, err := git.RunGit(path, "pull")
		return pullDoneMsg{index: index, output: out, err: err}
	}
}
