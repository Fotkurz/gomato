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
	if m.Mode == modeMorningRitual {
		return m.renderMorningRitual()
	}
	if m.Mode == modeSettings {
		return m.renderSettings()
	}
	if m.Mode == modeArchive {
		return m.renderArchive()
	}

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

	if m.Mode == modeCommand {
		sections = append(sections, m.renderCommandPalette())
	}

	sections = append(sections, body)

	if m.Mode != modeNone && m.Mode != modeCommand {
		sections = append(sections, fmt.Sprintf("%s %s", m.inputPromptLabel(), m.Input.View()))
	}

	if m.StatusMsg != "" {
		sections = append(sections, statusStyle.Render(m.StatusMsg))
	}

	help := "↑/↓: nav  i: capture  t: span  m: move  space: done  p: timer  tab: pane  : cmd  q: quit"
	if m.Mode == modeCommand {
		help = "enter: run  tab: autocomplete  ↑/↓: select  esc: cancel"
	} else if m.Mode != modeNone {
		help = "enter: save  esc: cancel"
	}
	sections = append(sections, helpStyle.Render(help))

	return lipgloss.JoinVertical(lipgloss.Left, sections...) + "\n"
}

func (m Model) renderCommandPalette() string {
	matches := matchingCommands(m.Input.Value())
	var lines []string
	lines = append(lines, fmt.Sprintf(":%s", m.Input.View()))

	if len(matches) == 0 {
		lines = append(lines, mutedStyle.Render("  (no matching commands)"))
	} else {
		limit := min(6, len(matches))
		for i := 0; i < limit; i++ {
			c := matches[i]
			entry := fmt.Sprintf(":%-10s %s", c.Name, mutedStyle.Render(c.Description))
			if i == m.paletteCursor {
				lines = append(lines, selectedItemStyle.Render("> :")+selectedItemStyle.Render(fmt.Sprintf("%-10s ", c.Name))+mutedStyle.Render(c.Description))
			} else {
				lines = append(lines, "  "+entry)
			}
		}
	}

	width := max(50, m.paneWidth()*2+1)
	return activePaneStyle.Width(width).Render(strings.Join(lines, "\n"))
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
	maxToday := m.maxTodayTasks()
	var lines []string
	lines = append(lines, titleStyle.Render(fmt.Sprintf("TODAY'S FOCUS (%d/%d)", len(today), maxToday)))
	lines = append(lines, timerBarStyle.Render(m.renderTimerBar()))

	for slot := 0; slot < maxToday; slot++ {
		if slot < len(today) {
			task := today[slot]
			label := formatTaskLabel(fmt.Sprintf("%d. %s", slot+1, task.Title), task.TimeSpan, task.CompletedPomos, task.RolloverCount)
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
			label := formatTaskLabel(task.Title, task.TimeSpan, task.CompletedPomos, task.RolloverCount)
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

func (m Model) renderMorningRitual() string {
	modalWidth := 56
	if m.Width > 0 && m.Width-6 < modalWidth {
		modalWidth = max(32, m.Width-6)
	}

	var lines []string
	lines = append(lines, titleStyle.Render(fmt.Sprintf("MORNING RITUAL — Rollover Triage (%d left)", len(m.ritualQueue))))
	lines = append(lines, mutedStyle.Render(fmt.Sprintf("Confirmed for TODAY: %d/%d", len(m.confirmedTodayTasks()), m.maxTodayTasks())))
	lines = append(lines, "")

	if task, ok := m.currentRitualTask(); ok {
		lines = append(lines, selectedItemStyle.Render(formatTaskLabel(task.Title, task.TimeSpan, task.CompletedPomos, task.RolloverCount)))
	}
	lines = append(lines, "")

	if m.ritualSwapping {
		lines = append(lines, statusStyle.Render("TODAY is full (3/3). Choose a task to demote to INBOX:"))
		for idx, t := range m.confirmedTodayTasks() {
			if idx == m.ritualSwapCursor {
				lines = append(lines, selectedItemStyle.Render("> "+t.Title))
			} else {
				lines = append(lines, "  "+t.Title)
			}
		}
		lines = append(lines, "")
		lines = append(lines, helpStyle.Render("↑/↓: select  enter: swap to inbox  esc: cancel"))
	} else {
		lines = append(lines, "[t] Keep Today   [b] Send to Inbox   [d] Drop / Archive")
		lines = append(lines, "")
		lines = append(lines, helpStyle.Render("t: keep today  b: backlog (inbox)  d: drop  q: quit"))
	}

	box := activePaneStyle.Width(modalWidth).Render(strings.Join(lines, "\n"))
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render("gomato"), box) + "\n"
}

func (m Model) renderSettings() string {
	cfg := m.Config.normalize()
	rows := []struct {
		label string
		value string
	}{
		{"Focus duration", fmt.Sprintf("%d min", cfg.FocusMinutes)},
		{"Break duration", fmt.Sprintf("%d min", cfg.BreakMinutes)},
		{"TODAY WIP limit", fmt.Sprintf("%d tasks", cfg.MaxTodayTasks)},
	}

	var lines []string
	lines = append(lines, titleStyle.Render("SETTINGS"))
	lines = append(lines, mutedStyle.Render(fmt.Sprintf("Config file: %s", m.ConfigPath)))
	lines = append(lines, "")

	for i, r := range rows {
		line := fmt.Sprintf("%-18s < %s >", r.label+":", r.value)
		if i == m.settingsCursor {
			lines = append(lines, selectedItemStyle.Render("> "+line))
		} else {
			lines = append(lines, "  "+line)
		}
	}

	lines = append(lines, "")
	lines = append(lines, helpStyle.Render("↑/↓: select  ←/→: adjust  enter: save & apply  esc: close"))

	box := activePaneStyle.Width(54).Render(strings.Join(lines, "\n"))
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render("gomato"), box) + "\n"
}

func (m Model) renderArchive() string {
	archived := m.ArchivedTasks()
	width := max(54, m.paneWidth()*2+1)

	var lines []string
	lines = append(lines, titleStyle.Render(fmt.Sprintf("ARCHIVE — Done & Dropped (%d)", len(archived))))
	lines = append(lines, "")

	if len(archived) == 0 {
		lines = append(lines, mutedStyle.Render("(no done or dropped tasks yet)"))
	} else {
		for idx, task := range archived {
			tag := fmt.Sprintf("[%s]", task.Status)
			label := fmt.Sprintf("%s %s", mutedStyle.Render(tag), formatTaskLabel(task.Title, task.TimeSpan, task.CompletedPomos, task.RolloverCount))
			if idx == m.archiveCursor {
				lines = append(lines, selectedItemStyle.Render("> ")+label)
			} else {
				lines = append(lines, "  "+label)
			}
		}
	}

	if m.StatusMsg != "" {
		lines = append(lines, "")
		lines = append(lines, statusStyle.Render(m.StatusMsg))
	}

	lines = append(lines, "")
	lines = append(lines, helpStyle.Render("↑/↓: select  m/enter: restore to inbox  : command  esc: back  q: quit"))

	box := activePaneStyle.Width(width).Render(strings.Join(lines, "\n"))
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render("gomato"), box) + "\n"
}

func formatTaskLabel(title, timeSpan string, pomos, rollovers int) string {
	var suffix []string
	if timeSpan != "" {
		suffix = append(suffix, fmt.Sprintf("[%s]", timeSpan))
	}
	if pomos > 0 {
		suffix = append(suffix, fmt.Sprintf("🍅×%d", pomos))
	}
	if rollovers > 0 {
		suffix = append(suffix, fmt.Sprintf("↻%d", rollovers))
	}
	if len(suffix) == 0 {
		return title
	}
	return title + " " + strings.Join(suffix, " ")
}
