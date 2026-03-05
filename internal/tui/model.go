package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	paths    []string
	repos    []repoItem
	cursor   int
	selected map[int]bool
	offset   int // viewport scroll offset

	width  int
	height int

	help    help.Model
	spinner spinner.Model

	opActive     bool
	opLabel      string
	opsRemaining int

	ready bool // true after first inspectDoneMsg
}

func NewModel(paths []string) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	h := help.New()
	return Model{
		paths:    paths,
		selected: make(map[int]bool),
		help:     h,
		spinner:  s,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, inspectAllCmd(m.paths))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case inspectDoneMsg:
		m.repos = make([]repoItem, len(msg.repos))
		for i, r := range msg.repos {
			m.repos[i] = repoItem{RepoInfo: r}
		}
		m.ready = true
		if m.opActive {
			m.opActive = false
			m.opLabel = ""
		}
		return m, nil

	case fetchDoneMsg:
		if msg.index < len(m.repos) {
			if msg.err != nil {
				m.repos[msg.index].opStatus = yellow.Render("fetch err")
			} else {
				m.repos[msg.index].opStatus = green.Render("fetched")
			}
		}
		m.opsRemaining--
		if m.opsRemaining <= 0 {
			return m, inspectAllCmd(m.paths)
		}
		return m, nil

	case pullDoneMsg:
		if msg.index < len(m.repos) {
			if msg.err != nil {
				m.repos[msg.index].opStatus = yellow.Render("pull err")
			} else {
				m.repos[msg.index].opStatus = green.Render("pulled")
			}
		}
		m.opsRemaining--
		if m.opsRemaining <= 0 {
			return m, inspectAllCmd(m.paths)
		}
		return m, nil

	case tea.KeyMsg:
		if m.opActive {
			// Only allow quit during operations
			if key.Matches(msg, keys.Quit) {
				return m, tea.Quit
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
				m.scrollIntoView()
			}

		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.repos)-1 {
				m.cursor++
				m.scrollIntoView()
			}

		case key.Matches(msg, keys.Top):
			m.cursor = 0
			m.offset = 0

		case key.Matches(msg, keys.Bottom):
			m.cursor = max(0, len(m.repos)-1)
			m.scrollIntoView()

		case key.Matches(msg, keys.Toggle):
			if len(m.repos) > 0 {
				if m.selected[m.cursor] {
					delete(m.selected, m.cursor)
				} else {
					m.selected[m.cursor] = true
				}
			}

		case key.Matches(msg, keys.All):
			for i := range m.repos {
				m.selected[i] = true
			}

		case key.Matches(msg, keys.None):
			m.selected = make(map[int]bool)

		case key.Matches(msg, keys.Fetch):
			return m, m.runOnTargets("fetch", func(i int, r repoItem) tea.Cmd {
				return fetchRepoCmd(i, r.Path)
			})

		case key.Matches(msg, keys.Pull):
			return m, m.runOnTargets("pull", func(i int, r repoItem) tea.Cmd {
				return pullRepoCmd(i, r.Path)
			})

		case key.Matches(msg, keys.Refresh):
			m.opActive = true
			m.opLabel = "Refreshing..."
			return m, inspectAllCmd(m.paths)

		case key.Matches(msg, keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		}
	}

	return m, nil
}

func (m *Model) runOnTargets(label string, cmdFn func(int, repoItem) tea.Cmd) tea.Cmd {
	targets := m.targetIndices()
	if len(targets) == 0 {
		return nil
	}

	m.opActive = true
	m.opsRemaining = len(targets)
	m.opLabel = fmt.Sprintf("%sing %d repo(s)...", label, len(targets))

	cmds := make([]tea.Cmd, len(targets))
	for j, i := range targets {
		m.repos[i].opStatus = yellow.Render(label + "ing...")
		cmds[j] = cmdFn(i, m.repos[i])
	}
	return tea.Batch(cmds...)
}

func (m *Model) targetIndices() []int {
	if len(m.selected) > 0 {
		indices := make([]int, 0, len(m.selected))
		for i := range m.selected {
			indices = append(indices, i)
		}
		return indices
	}
	if len(m.repos) > 0 {
		return []int{m.cursor}
	}
	return nil
}

func (m *Model) visibleRows() int {
	// header(1) + blank(1) + help(~2) + padding
	chrome := 4
	if m.help.ShowAll {
		chrome = 7
	}
	rows := m.height - chrome
	if rows < 1 {
		rows = 1
	}
	return rows
}

func (m *Model) scrollIntoView() {
	visible := m.visibleRows()
	if m.cursor < m.offset {
		m.offset = m.cursor
	} else if m.cursor >= m.offset+visible {
		m.offset = m.cursor - visible + 1
	}
}

func (m Model) View() string {
	if !m.ready {
		return m.spinner.View() + " Discovering repos..."
	}

	var b strings.Builder

	// Header
	title := fmt.Sprintf("herd — %d repos", len(m.repos))
	if len(m.selected) > 0 {
		title += fmt.Sprintf(" (%d selected)", len(m.selected))
	}
	if m.opActive {
		title += "  " + m.spinner.View() + " " + m.opLabel
	}
	b.WriteString(headerStyle.Render(title))
	b.WriteString("\n\n")

	// Repo list with viewport
	visible := m.visibleRows()
	end := m.offset + visible
	if end > len(m.repos) {
		end = len(m.repos)
	}

	for i := m.offset; i < end; i++ {
		row := renderRepoRow(m.repos[i], i == m.cursor, m.selected[i], m.width)
		b.WriteString(row)
		b.WriteString("\n")
	}

	// Pad remaining space
	rendered := end - m.offset
	for i := rendered; i < visible; i++ {
		b.WriteString("\n")
	}

	// Help bar
	b.WriteString("\n")
	helpView := m.help.View(keys)
	b.WriteString(helpBarStyle.Render(helpView))

	return lipgloss.Place(m.width, m.height, lipgloss.Left, lipgloss.Top, b.String())
}
