package main

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	timerModeFocus = "FOCUS"
	timerModeBreak = "BREAK"
)

func (m Model) focusDuration() time.Duration {
	return m.Config.FocusDuration()
}

func (m Model) breakDuration() time.Duration {
	return m.Config.BreakDuration()
}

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
	var alertCmd tea.Cmd
	if m.timerMode == timerModeBreak {
		m.StatusMsg = fmt.Sprintf("Break started (%d min)", m.Config.normalize().BreakMinutes)
		alertCmd = sendAlertCmd("gomato — Break Started", m.StatusMsg)
	} else {
		taskTitle := "Focus session"
		if idx := m.findTaskIndex(m.activeTaskID); idx != -1 {
			taskTitle = m.Tasks[idx].Title
		}
		m.StatusMsg = fmt.Sprintf("Focus started: %s", taskTitle)
		alertCmd = sendAlertCmd("gomato — Focus Started", fmt.Sprintf("%s (%d min)", taskTitle, m.Config.normalize().FocusMinutes))
	}

	return m, tea.Batch(m.focusTimer.Start(), alertCmd)
}

func (m *Model) resetTimer() {
	m.timerActive = false
	if m.timerMode == timerModeBreak {
		m.focusTimer = timer.New(m.breakDuration())
	} else {
		m.timerMode = timerModeFocus
		m.focusTimer = timer.New(m.focusDuration())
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
		m.focusTimer = timer.New(m.focusDuration())
	}
}

func (m Model) handleTimerTimeout() (tea.Model, tea.Cmd) {
	m.timerActive = false

	if m.timerMode == timerModeFocus {
		if m.activeTaskID != "" {
			_ = m.incrementTaskPomos(m.activeTaskID)
		}
		m.timerMode = timerModeBreak
		m.focusTimer = timer.New(m.breakDuration())
		m.activeTaskID = ""
		m.StatusMsg = "Focus complete! Switch to BREAK (press p to start)"
		return m, sendAlertCmd("gomato — Focus Complete!", "Time for a break. Press p to start.")
	}

	m.timerMode = timerModeFocus
	m.focusTimer = timer.New(m.focusDuration())
	m.activeTaskID = ""
	m.StatusMsg = "Break complete! Select a task and press p to focus"
	return m, sendAlertCmd("gomato — Break Complete!", "Time to start your next focus task.")
}
