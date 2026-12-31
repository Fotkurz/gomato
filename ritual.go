package main

import tea "github.com/charmbracelet/bubbletea"

func (m *Model) initMorningRitual() error {
	today := m.currentDate()
	if m.LastOpenedDate == today {
		return nil
	}

	var queue []string
	for _, t := range m.Tasks {
		if t.Status == StatusToday {
			queue = append(queue, t.ID)
		}
	}

	if len(queue) == 0 {
		m.LastOpenedDate = today
		return m.save()
	}

	m.ritualQueue = queue
	m.Mode = modeMorningRitual
	return nil
}

func (m Model) currentRitualTask() (Task, bool) {
	if len(m.ritualQueue) == 0 {
		return Task{}, false
	}
	idx := m.findTaskIndex(m.ritualQueue[0])
	if idx == -1 {
		return Task{}, false
	}
	return m.Tasks[idx], true
}

func (m Model) confirmedTodayTasks() []Task {
	queued := make(map[string]struct{}, len(m.ritualQueue))
	for _, id := range m.ritualQueue {
		queued[id] = struct{}{}
	}

	var confirmed []Task
	for _, t := range m.Tasks {
		if t.Status == StatusToday {
			if _, pending := queued[t.ID]; !pending {
				confirmed = append(confirmed, t)
			}
		}
	}
	return confirmed
}

func (m Model) updateMorningRitual(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.ritualSwapping {
		return m.updateRitualSwap(msg)
	}

	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "t":
		if len(m.confirmedTodayTasks()) >= m.maxTodayTasks() {
			m.ritualSwapping = true
			m.ritualSwapCursor = 0
			m.StatusMsg = ""
			return m, nil
		}
		m.popRitualQueue()
		m.finishRitualIfDone()

	case "b":
		if len(m.ritualQueue) > 0 {
			if idx := m.findTaskIndex(m.ritualQueue[0]); idx != -1 {
				m.Tasks[idx].Status = StatusInbox
				m.Tasks[idx].RolloverCount++
				m.Tasks[idx].CompletedAt = nil
			}
			m.popRitualQueue()
			_ = m.save()
		}
		m.finishRitualIfDone()

	case "d":
		if len(m.ritualQueue) > 0 {
			if idx := m.findTaskIndex(m.ritualQueue[0]); idx != -1 {
				m.Tasks[idx].Status = StatusDropped
			}
			m.popRitualQueue()
			_ = m.save()
		}
		m.finishRitualIfDone()
	}

	return m, nil
}

func (m Model) updateRitualSwap(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	confirmed := m.confirmedTodayTasks()
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.ritualSwapping = false
		return m, nil
	case "up", "k":
		if len(confirmed) > 0 {
			m.ritualSwapCursor = clamp(m.ritualSwapCursor-1, 0, len(confirmed)-1)
		}
	case "down", "j":
		if len(confirmed) > 0 {
			m.ritualSwapCursor = clamp(m.ritualSwapCursor+1, 0, len(confirmed)-1)
		}
	case "enter":
		if m.ritualSwapCursor >= 0 && m.ritualSwapCursor < len(confirmed) {
			demoteID := confirmed[m.ritualSwapCursor].ID
			if idx := m.findTaskIndex(demoteID); idx != -1 {
				m.Tasks[idx].Status = StatusInbox
				m.Tasks[idx].RolloverCount++
				m.Tasks[idx].CompletedAt = nil
			}
			m.popRitualQueue()
			m.ritualSwapping = false
			_ = m.save()
			m.finishRitualIfDone()
		}
	}
	return m, nil
}

func (m *Model) popRitualQueue() {
	if len(m.ritualQueue) > 0 {
		m.ritualQueue = m.ritualQueue[1:]
	}
}

func (m *Model) finishRitualIfDone() {
	// Skip any missing task IDs that may no longer exist.
	for len(m.ritualQueue) > 0 && m.findTaskIndex(m.ritualQueue[0]) == -1 {
		m.ritualQueue = m.ritualQueue[1:]
	}
	if len(m.ritualQueue) > 0 {
		return
	}

	m.Mode = modeNone
	m.LastOpenedDate = m.currentDate()
	m.clampCursors()
	_ = m.save()
	m.StatusMsg = "Morning ritual complete"
}
