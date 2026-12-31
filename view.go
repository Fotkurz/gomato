package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205"))

	activePaneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(0, 1)

	inactivePaneStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("240")).
				Padding(0, 1)

	selectedItemStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("229"))

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))
)

// View implements tea.Model.
func (m Model) View() string {
	paneWidth := m.paneWidth()

	todayPane := m.renderTodayPane(paneWidth)
	inboxPane := m.renderInboxPane(paneWidth)

	var body string
	if m.Width >= 80 || m.Width == 0 {
		body = lipgloss.JoinHorizontal(lipgloss.Top, todayPane, " ", inboxPane)
	} else {
		body = lipgloss.JoinVertical(lipgloss.Left, todayPane, inboxPane)
	}

	var sections []string
	sections = append(sections, titleStyle.Render("gomato"))
	sections = append(sections, body)

	if m.Mode != modeNone {
		sections = append(sections, fmt.Sprintf("%s %s", m.inputPromptLabel(), m.Input.View()))
	}

	if m.StatusMsg != "" {
		sections = append(sections, statusStyle.Render(m.StatusMsg))
	}

	help := "i: capture  e: edit  t: time span  m: move  space: done  tab: pane  c: collapse  q: quit"
	if m.Mode != modeNone {
		help = "enter: save  esc: cancel"
	}
	sections = append(sections, helpStyle.Render(help))

	return lipgloss.JoinVertical(lipgloss.Left, sections...) + "\n"
}

func (m Model) inputPromptLabel() string {
	switch m.Mode {
	case modeAdd:
		return "New Inbox task:"
	case modeEditTitle:
		return "Edit task title:"
	case modeEditSpan:
		return "Set time span (empty to clear):"
	default:
		return ""
	}
}

func (m Model) paneWidth() int {
	if m.Width <= 0 {
		return 38
	}
	if m.Width >= 80 {
		return max(30, (m.Width-5)/2)
	}
	return max(30, m.Width-4)
}

func (m Model) renderTodayPane(width int) string {
	today := m.TodayTasks()
	var lines []string
	lines = append(lines, titleStyle.Render(fmt.Sprintf("TODAY'S FOCUS (%d/%d)", len(today), MaxTodayTasks)))

	for slot := 0; slot < MaxTodayTasks; slot++ {
		if slot < len(today) {
			label := formatTaskLabel(fmt.Sprintf("%d. %s", slot+1, today[slot].Title), today[slot].TimeSpan)
			if m.ActivePane == PaneToday && slot == m.TodayCursor {
				lines = append(lines, selectedItemStyle.Render("> "+label))
			} else {
				lines = append(lines, "  "+label)
			}
		} else {
			lines = append(lines, mutedStyle.Render(fmt.Sprintf("  %d. [ empty slot ]", slot+1)))
		}
	}

	style := inactivePaneStyle
	if m.ActivePane == PaneToday {
		style = activePaneStyle
	}
	return style.Width(width).Render(strings.Join(lines, "\n"))
}

func (m Model) renderInboxPane(width int) string {
	inbox := m.InboxTasks()
	var lines []string
	lines = append(lines, titleStyle.Render(fmt.Sprintf("INBOX (%d)", len(inbox))))

	if m.InboxCollapsed {
		lines = append(lines, mutedStyle.Render("[collapsed — press c to expand]"))
	} else if len(inbox) == 0 {
		lines = append(lines, mutedStyle.Render("(empty — press i to capture)"))
	} else {
		for idx, task := range inbox {
			label := formatTaskLabel(task.Title, task.TimeSpan)
			if m.ActivePane == PaneInbox && idx == m.InboxCursor {
				lines = append(lines, selectedItemStyle.Render("> "+label))
			} else {
				lines = append(lines, "  "+label)
			}
		}
	}

	style := inactivePaneStyle
	if m.ActivePane == PaneInbox {
		style = activePaneStyle
	}
	return style.Width(width).Render(strings.Join(lines, "\n"))
}

func formatTaskLabel(title, timeSpan string) string {
	if timeSpan == "" {
		return title
	}
	return fmt.Sprintf("%s [%s]", title, timeSpan)
}
