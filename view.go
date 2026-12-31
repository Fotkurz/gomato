package main

import (
	"fmt"
	"strings"
	"time"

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

	runningTaskStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("42"))

	timerBarStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("81"))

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

	help := "i: capture  e: edit  t: span  m: move  space: done  p: timer  r: reset  b: break  tab: pane  c: collapse  q: quit"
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
	lines = append(lines, timerBarStyle.Render(m.renderTimerBar()))

	for slot := 0; slot < MaxTodayTasks; slot++ {
		if slot < len(today) {
			task := today[slot]
			label := formatTaskLabel(fmt.Sprintf("%d. %s", slot+1, task.Title), task.TimeSpan, task.CompletedPomos)
			isRunning := m.timerActive && m.timerMode == timerModeFocus && task.ID == m.activeTaskID
			isSelected := m.ActivePane == PaneToday && slot == m.TodayCursor

			switch {
			case isRunning && isSelected:
				lines = append(lines, runningTaskStyle.Render("> "+label+" ▶"))
			case isRunning:
				lines = append(lines, runningTaskStyle.Render("  "+label+" ▶"))
			case isSelected:
				lines = append(lines, selectedItemStyle.Render("> "+label))
			default:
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

func (m Model) renderTimerBar() string {
	mode := m.timerMode
	if mode == "" {
		mode = timerModeFocus
	}
	clock := formatTimerDuration(m.focusTimer.Timeout)

	detail := "Paused"
	if m.timerActive {
		detail = "Running"
	}
	if mode == timerModeFocus && m.activeTaskID != "" {
		if idx := m.findTaskIndex(m.activeTaskID); idx != -1 {
			detail = m.Tasks[idx].Title
		}
	}
	return fmt.Sprintf("[%s] %s • %s", mode, clock, detail)
}

func formatTimerDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	totalSeconds := int(d.Round(time.Second).Seconds())
	mins := totalSeconds / 60
	secs := totalSeconds % 60
	return fmt.Sprintf("%02d:%02d", mins, secs)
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
			label := formatTaskLabel(task.Title, task.TimeSpan, task.CompletedPomos)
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

func formatTaskLabel(title, timeSpan string, pomos int) string {
	var suffix []string
	if timeSpan != "" {
		suffix = append(suffix, fmt.Sprintf("[%s]", timeSpan))
	}
	if pomos > 0 {
		suffix = append(suffix, fmt.Sprintf("🍅×%d", pomos))
	}
	if len(suffix) == 0 {
		return title
	}
	return title + " " + strings.Join(suffix, " ")
}
