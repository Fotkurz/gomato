package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type commandDef struct {
	Name        string
	Aliases     []string
	Description string
	Run         func(m Model) (tea.Model, tea.Cmd)
}

func allCommands() []commandDef {
	return []commandDef{
		{
			Name:        "tasks",
			Aliases:     []string{"home", "main"},
			Description: "Show TODAY & INBOX tasks",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				m.Mode = modeNone
				return m, nil
			},
		},
		{
			Name:        "settings",
			Aliases:     []string{"config", "prefs"},
			Description: "Open configuration settings",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				m.Mode = modeSettings
				m.settingsCursor = 0
				return m, nil
			},
		},
		{
			Name:        "archive",
			Aliases:     []string{"history", "completed", "done-list"},
			Description: "View done & dropped tasks",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				m.Mode = modeArchive
				m.archiveCursor = 0
				m.StatusMsg = ""
				return m, nil
			},
		},
		{
			Name:        "capture",
			Aliases:     []string{"add", "new", "inbox"},
			Description: "Capture a new task into Inbox",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				return m.startCaptureMode()
			},
		},
		{
			Name:        "edit",
			Description: "Edit selected task title",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				return m.startEditTitleMode()
			},
		},
		{
			Name:        "span",
			Aliases:     []string{"time"},
			Description: "Set or clear selected task time span",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				return m.startEditSpanMode()
			},
		},
		{
			Name:        "move",
			Description: "Move task between Inbox and Today",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				return m.moveSelectedTask()
			},
		},
		{
			Name:        "done",
			Aliases:     []string{"complete"},
			Description: "Mark selected task Done",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				return m.completeSelectedTask()
			},
		},
		{
			Name:        "timer",
			Aliases:     []string{"pomo", "start", "pause"},
			Description: "Start or pause Pomodoro timer",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				return m.toggleTimer()
			},
		},
		{
			Name:        "reset",
			Description: "Reset current Pomodoro timer",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				m.resetTimer()
				m.StatusMsg = "Timer reset"
				return m, nil
			},
		},
		{
			Name:        "break",
			Description: "Toggle Focus / Break timer mode",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				m.toggleTimerMode()
				m.StatusMsg = fmt.Sprintf("Switched to %s mode", m.timerMode)
				return m, nil
			},
		},
		{
			Name:        "collapse",
			Aliases:     []string{"toggle-inbox"},
			Description: "Collapse or expand Inbox pane",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				m.InboxCollapsed = !m.InboxCollapsed
				if m.InboxCollapsed && m.ActivePane == PaneInbox {
					m.ActivePane = PaneToday
				}
				return m, nil
			},
		},
		{
			Name:        "quit",
			Aliases:     []string{"q", "exit"},
			Description: "Quit gomato",
			Run: func(m Model) (tea.Model, tea.Cmd) {
				return m, tea.Quit
			},
		},
	}
}

func matchingCommands(query string) []commandDef {
	q := strings.TrimSpace(strings.ToLower(query))
	cmds := allCommands()
	if q == "" {
		return cmds
	}

	var matches []commandDef
	for _, c := range cmds {
		if commandMatches(c, q) {
			matches = append(matches, c)
		}
	}
	return matches
}

func commandMatches(c commandDef, q string) bool {
	if strings.Contains(c.Name, q) {
		return true
	}
	for _, alias := range c.Aliases {
		if strings.Contains(alias, q) {
			return true
		}
	}
	return false
}

func (m Model) openCommandPalette() (tea.Model, tea.Cmd) {
	m.Mode = modeCommand
	m.EditingID = ""
	m.paletteCursor = 0
	m.Input.Placeholder = "type a command (e.g. settings, tasks, timer)..."
	m.Input.SetValue("")
	m.StatusMsg = ""
	return m, m.Input.Focus()
}

func (m Model) updateCommandPalette(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	matches := matchingCommands(m.Input.Value())

	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "esc":
		m.Mode = modeNone
		m.Input.Blur()
		m.Input.Reset()
		m.StatusMsg = ""
		return m, nil

	case "up", "ctrl+p":
		if len(matches) > 0 {
			m.paletteCursor = clamp(m.paletteCursor-1, 0, len(matches)-1)
		}
		return m, nil

	case "down", "ctrl+n":
		if len(matches) > 0 {
			m.paletteCursor = clamp(m.paletteCursor+1, 0, len(matches)-1)
		}
		return m, nil

	case "tab":
		if m.paletteCursor >= 0 && m.paletteCursor < len(matches) {
			m.Input.SetValue(matches[m.paletteCursor].Name)
			m.Input.CursorEnd()
			m.paletteCursor = 0
		}
		return m, nil

	case "enter":
		query := strings.TrimSpace(strings.ToLower(m.Input.Value()))
		m.Mode = modeNone
		m.Input.Blur()
		m.Input.Reset()

		// Prefer exact name/alias match if typed; otherwise run highlighted suggestion.
		for _, c := range matches {
			if c.Name == query {
				return c.Run(m)
			}
			for _, a := range c.Aliases {
				if a == query {
					return c.Run(m)
				}
			}
		}
		if m.paletteCursor >= 0 && m.paletteCursor < len(matches) {
			return matches[m.paletteCursor].Run(m)
		}

		m.StatusMsg = fmt.Sprintf("Unknown command: %s", query)
		return m, nil
	}

	var cmd tea.Cmd
	m.Input, cmd = m.Input.Update(msg)
	// Clamp cursor after query changes.
	newMatches := matchingCommands(m.Input.Value())
	if len(newMatches) == 0 {
		m.paletteCursor = 0
	} else if m.paletteCursor >= len(newMatches) {
		m.paletteCursor = len(newMatches) - 1
	}
	return m, cmd
}
