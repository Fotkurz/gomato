package main

import (
	"os"
	"time"

	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	focusDuration  = 25 * time.Minute
	breakDuration  = 5 * time.Minute
	timerModeFocus = "FOCUS"
	timerModeBreak = "BREAK"
)

func (m Model) toggleTimer() (tea.Model, tea.Cmd) {
	if m.timerActive {
		m.timerActive = false
		m.StatusMsg = "Timer paused"
		return m, m.focusTimer.Stop()
	}

	if m.timerMode == timerModeFocus && m.activeTaskID == "" {
		if m.ActivePane != PaneToday {
			m.StatusMsg = "Select a task in TODAY to start focus timer"
			return m, nil
		}
		task, ok := m.selectedTask()
		if !ok {
			m.StatusMsg = "No task selected in TODAY"
			return m, nil
		}
		m.activeTaskID = task.ID
	}

	m.timerActive = true
	m.StatusMsg = ""
	return m, m.focusTimer.Start()
}

func (m *Model) resetTimer() {
	m.timerActive = false
	if m.timerMode == timerModeBreak {
		m.focusTimer = timer.New(breakDuration)
	} else {
		m.timerMode = timerModeFocus
		m.focusTimer = timer.New(focusDuration)
	}
	m.activeTaskID = ""
}

func (m *Model) toggleTimerMode() {
	if m.timerMode == timerModeFocus {
		m.timerMode = timerModeBreak
	} else {
		m.timerMode = timerModeFocus
	}
	m.resetTimer()
}

func (m *Model) stopAndClearActiveTask() {
	m.timerActive = false
	m.activeTaskID = ""
	if m.timerMode == timerModeFocus {
		m.focusTimer = timer.New(focusDuration)
	}
}

func (m Model) handleTimerTimeout() (tea.Model, tea.Cmd) {
	m.timerActive = false

	if m.timerMode == timerModeFocus {
		if m.activeTaskID != "" {
			_ = m.incrementTaskPomos(m.activeTaskID)
		}
		m.timerMode = timerModeBreak
		m.focusTimer = timer.New(breakDuration)
		m.activeTaskID = ""
		m.StatusMsg = "Focus complete! Switch to BREAK (press p to start)"
	} else {
		m.timerMode = timerModeFocus
		m.focusTimer = timer.New(focusDuration)
		m.activeTaskID = ""
		m.StatusMsg = "Break complete! Select a task and press p to focus"
	}

	return m, ringBellCmd()
}

func ringBellCmd() tea.Cmd {
	return func() tea.Msg {
		_, _ = os.Stdout.WriteString("\a")
		return nil
	}
}
