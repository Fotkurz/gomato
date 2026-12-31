package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"
)

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		reminderTickCmd(),
		func() tea.Msg { return reminderTickMsg(time.Now()) },
	)
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case timer.TickMsg:
		if msg.ID != m.focusTimer.ID() || !m.timerActive {
			return m, nil
		}
		var cmd tea.Cmd
		m.focusTimer, cmd = m.focusTimer.Update(msg)
		return m, cmd

	case timer.StartStopMsg:
		if msg.ID != m.focusTimer.ID() {
			return m, nil
		}
		var cmd tea.Cmd
		m.focusTimer, cmd = m.focusTimer.Update(msg)
		return m, cmd

	case timer.TimeoutMsg:
		if msg.ID != m.focusTimer.ID() {
			return m, nil
		}
		return m.handleTimerTimeout()

	case reminderTickMsg:
		cmd := m.checkTaskReminders(time.Time(msg))
		return m, tea.Batch(reminderTickCmd(), cmd)

	case tea.KeyMsg:
		switch m.Mode {
		case modeMorningRitual:
			return m.updateMorningRitual(msg)
		case modeSettings:
			return m.updateSettings(msg)
		case modeArchive:
			return m.updateArchive(msg)
		case modeCommand:
			return m.updateCommandPalette(msg)
		case modeNone:
			return m.updateNormal(msg)
		default:
			return m.updateInput(msg)
		}
	}

	return m, nil
}

func (m Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.Mode = modeNone
		m.EditingID = ""
		m.Input.Blur()
		m.Input.Reset()
		m.StatusMsg = ""
		return m, nil
	case "enter":
		return m.commitInput()
	}

	var cmd tea.Cmd
	m.Input, cmd = m.Input.Update(msg)
	return m, cmd
}

func (m Model) commitInput() (tea.Model, tea.Cmd) {
	val := m.Input.Value()

	switch m.Mode {
	case modeAdd:
		task, err := m.AddInboxTask(val)
		if err != nil {
			m.StatusMsg = err.Error()
			return m, nil
		}
		m.InboxCollapsed = false
		m.ActivePane = PaneInbox
		m.InboxCursor = max(0, len(m.InboxTasks())-1)
		m.StatusMsg = fmt.Sprintf("Added to Inbox: %s", task.Title)

	case modeEditTitle:
		idx := m.findTaskIndex(m.EditingID)
		if idx == -1 {
			m.StatusMsg = ErrTaskNotFound.Error()
			break
		}
		if err := m.UpdateTask(m.EditingID, val, m.Tasks[idx].TimeSpan); err != nil {
			m.StatusMsg = err.Error()
			return m, nil
		}
		m.StatusMsg = "Task updated"

	case modeEditSpan:
		idx := m.findTaskIndex(m.EditingID)
		if idx == -1 {
			m.StatusMsg = ErrTaskNotFound.Error()
			break
		}
		if err := m.UpdateTask(m.EditingID, m.Tasks[idx].Title, val); err != nil {
			m.StatusMsg = err.Error()
			return m, nil
		}
		delete(m.alertedTasks, "start:"+m.EditingID)
		delete(m.alertedTasks, "end:"+m.EditingID)
		if strings.TrimSpace(val) == "" {
			m.StatusMsg = "Time span cleared"
		} else {
			m.StatusMsg = fmt.Sprintf("Time span set: %s", strings.TrimSpace(val))
		}
	}

	m.Mode = modeNone
	m.EditingID = ""
	m.Input.Blur()
	m.Input.Reset()
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "tab":
		if m.ActivePane == PaneToday && !m.InboxCollapsed {
			m.ActivePane = PaneInbox
		} else {
			m.ActivePane = PaneToday
		}
		m.StatusMsg = ""

	case "c":
		m.InboxCollapsed = !m.InboxCollapsed
		if m.InboxCollapsed && m.ActivePane == PaneInbox {
			m.ActivePane = PaneToday
		}
		m.StatusMsg = ""

	case "i":
		return m.startCaptureMode()

	case "e":
		return m.startEditTitleMode()

	case "t":
		return m.startEditSpanMode()

	case "up", "k":
		m.moveCursor(-1)

	case "down", "j":
		m.moveCursor(1)

	case "m":
		return m.moveSelectedTask()

	case " ":
		return m.completeSelectedTask()

	case "p":
		return m.toggleTimer()

	case "r":
		m.resetTimer()
		m.StatusMsg = "Timer reset"

	case "b":
		m.toggleTimerMode()
		m.StatusMsg = fmt.Sprintf("Switched to %s mode", m.timerMode)

	case "s":
		m.Mode = modeSettings
		m.settingsCursor = 0
		m.StatusMsg = ""

	case ":":
		return m.openCommandPalette()
	}

	return m, nil
}

func (m Model) startCaptureMode() (tea.Model, tea.Cmd) {
	m.Mode = modeAdd
	m.EditingID = ""
	m.Input.Placeholder = "Capture task for Inbox..."
	m.Input.SetValue("")
	m.StatusMsg = ""
	return m, m.Input.Focus()
}

func (m Model) startEditTitleMode() (tea.Model, tea.Cmd) {
	task, ok := m.selectedTask()
	if !ok {
		return m, nil
	}
	m.Mode = modeEditTitle
	m.EditingID = task.ID
	m.Input.Placeholder = "Task title..."
	m.Input.SetValue(task.Title)
	m.Input.CursorEnd()
	m.StatusMsg = ""
	return m, m.Input.Focus()
}

func (m Model) startEditSpanMode() (tea.Model, tea.Cmd) {
	task, ok := m.selectedTask()
	if !ok {
		return m, nil
	}
	m.Mode = modeEditSpan
	m.EditingID = task.ID
	m.Input.Placeholder = "e.g. 25m, 1h, 09:00-10:00"
	m.Input.SetValue(task.TimeSpan)
	m.Input.CursorEnd()
	m.StatusMsg = ""
	return m, m.Input.Focus()
}

func (m Model) moveSelectedTask() (tea.Model, tea.Cmd) {
	id, ok := m.selectedTaskID()
	if !ok {
		return m, nil
	}
	if err := m.MoveTask(id); err != nil {
		m.StatusMsg = err.Error()
		return m, nil
	}
	if id == m.activeTaskID {
		m.stopAndClearActiveTask()
	}
	m.clampCursors()
	if m.ActivePane == PaneInbox {
		m.StatusMsg = "Moved to TODAY"
	} else {
		m.StatusMsg = "Moved to INBOX"
	}
	return m, nil
}

func (m Model) completeSelectedTask() (tea.Model, tea.Cmd) {
	id, ok := m.selectedTaskID()
	if !ok {
		return m, nil
	}
	if err := m.CompleteTask(id); err != nil {
		m.StatusMsg = err.Error()
		return m, nil
	}
	if id == m.activeTaskID {
		m.stopAndClearActiveTask()
	}
	m.clampCursors()
	m.StatusMsg = "Marked Done (slot freed)"
	return m, nil
}

func (m Model) updateSettings(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.Mode = modeNone
		return m, nil
	case ":":
		return m.openCommandPalette()
	case "up", "k":
		m.settingsCursor = clamp(m.settingsCursor-1, 0, 2)
	case "down", "j", "tab":
		m.settingsCursor = (m.settingsCursor + 1) % 3
	case "left", "h", "-":
		m.adjustSetting(-1)
	case "right", "l", "+", "=":
		m.adjustSetting(1)
	case "enter":
		if m.ConfigPath != "" {
			if err := SaveConfig(m.ConfigPath, m.Config); err != nil {
				m.StatusMsg = err.Error()
				return m, nil
			}
		}
		if !m.timerActive {
			m.resetTimer()
		}
		m.Mode = modeNone
		m.StatusMsg = "Settings saved"
	}
	return m, nil
}

func (m *Model) adjustSetting(delta int) {
	m.Config = m.Config.normalize()
	switch m.settingsCursor {
	case 0:
		m.Config.FocusMinutes = clamp(m.Config.FocusMinutes+delta, 1, 180)
	case 1:
		m.Config.BreakMinutes = clamp(m.Config.BreakMinutes+delta, 1, 60)
	case 2:
		m.Config.MaxTodayTasks = clamp(m.Config.MaxTodayTasks+delta, 1, 10)
	}
}

func (m Model) updateArchive(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	archived := m.ArchivedTasks()

	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.Mode = modeNone
		m.StatusMsg = ""
		return m, nil
	case ":":
		return m.openCommandPalette()
	case "up", "k":
		if len(archived) > 0 {
			m.archiveCursor = clamp(m.archiveCursor-1, 0, len(archived)-1)
		}
	case "down", "j":
		if len(archived) > 0 {
			m.archiveCursor = clamp(m.archiveCursor+1, 0, len(archived)-1)
		}
	case "m", "b", "enter":
		if m.archiveCursor < 0 || m.archiveCursor >= len(archived) {
			return m, nil
		}
		task := archived[m.archiveCursor]
		if err := m.DemoteToInbox(task.ID); err != nil {
			m.StatusMsg = err.Error()
			return m, nil
		}
		remaining := len(m.ArchivedTasks())
		if remaining == 0 {
			m.archiveCursor = 0
		} else if m.archiveCursor >= remaining {
			m.archiveCursor = remaining - 1
		}
		m.StatusMsg = fmt.Sprintf("Restored to Inbox: %s", task.Title)
	}

	return m, nil
}

func (m *Model) moveCursor(delta int) {
	if m.ActivePane == PaneToday {
		n := len(m.TodayTasks())
		if n == 0 {
			m.TodayCursor = 0
			return
		}
		m.TodayCursor = clamp(m.TodayCursor+delta, 0, n-1)
		return
	}

	n := len(m.InboxTasks())
	if n == 0 {
		m.InboxCursor = 0
		return
	}
	m.InboxCursor = clamp(m.InboxCursor+delta, 0, n-1)
}

func (m *Model) clampCursors() {
	if n := len(m.TodayTasks()); n == 0 {
		m.TodayCursor = 0
	} else if m.TodayCursor >= n {
		m.TodayCursor = n - 1
	}

	if n := len(m.InboxTasks()); n == 0 {
		m.InboxCursor = 0
	} else if m.InboxCursor >= n {
		m.InboxCursor = n - 1
	}
}

func (m Model) selectedTask() (Task, bool) {
	if m.ActivePane == PaneToday {
		tasks := m.TodayTasks()
		if m.TodayCursor < 0 || m.TodayCursor >= len(tasks) {
			return Task{}, false
		}
		return tasks[m.TodayCursor], true
	}

	tasks := m.InboxTasks()
	if m.InboxCursor < 0 || m.InboxCursor >= len(tasks) {
		return Task{}, false
	}
	return tasks[m.InboxCursor], true
}

func (m Model) selectedTaskID() (string, bool) {
	task, ok := m.selectedTask()
	return task.ID, ok
}

func clamp(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
