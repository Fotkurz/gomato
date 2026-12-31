package main

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

// MaxTodayTasks is the hard-enforced WIP limit for TODAY'S FOCUS.
const MaxTodayTasks = 3

var (
	ErrTodayFull    = errors.New("today is full (3/3)")
	ErrTaskNotFound = errors.New("task not found")
	ErrEmptyTitle   = errors.New("task title cannot be empty")
)

var idSeq atomic.Int64

// Status represents the lifecycle state of a task.
type Status string

const (
	StatusInbox   Status = "inbox"
	StatusToday   Status = "today"
	StatusDone    Status = "done"
	StatusDropped Status = "dropped"
)

// Task represents a single todo item persisted in tasks.json.
type Task struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	TimeSpan       string     `json:"time_span,omitempty"`
	Status         Status     `json:"status"`
	CompletedPomos int        `json:"completed_pomos"`
	RolloverCount  int        `json:"rollover_count"`
	CreatedAt      time.Time  `json:"created_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
}

// TodayTasks returns all active tasks scheduled for TODAY.
func (m Model) TodayTasks() []Task {
	return m.tasksByStatus(StatusToday)
}

// InboxTasks returns all tasks currently in the INBOX.
func (m Model) InboxTasks() []Task {
	return m.tasksByStatus(StatusInbox)
}

// DoneTasks returns all completed tasks retained for review.
func (m Model) DoneTasks() []Task {
	return m.tasksByStatus(StatusDone)
}

// ArchivedTasks returns all done and dropped tasks for review.
func (m Model) ArchivedTasks() []Task {
	var out []Task
	for _, t := range m.Tasks {
		if t.Status == StatusDone || t.Status == StatusDropped {
			out = append(out, t)
		}
	}
	return out
}

func (m Model) tasksByStatus(status Status) []Task {
	var out []Task
	for _, t := range m.Tasks {
		if t.Status == status {
			out = append(out, t)
		}
	}
	return out
}

// AddInboxTask creates a new task in INBOX and persists the change.
func (m *Model) AddInboxTask(title string) (Task, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return Task{}, ErrEmptyTitle
	}

	task := Task{
		ID:        nextTaskID(),
		Title:     trimmed,
		Status:    StatusInbox,
		CreatedAt: time.Now().UTC(),
	}
	m.Tasks = append(m.Tasks, task)
	if err := m.save(); err != nil {
		return Task{}, err
	}
	return task, nil
}

// UpdateTask updates a task's title and optional time span and persists the change.
func (m *Model) UpdateTask(id, title, timeSpan string) error {
	idx := m.findTaskIndex(id)
	if idx == -1 {
		return ErrTaskNotFound
	}
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		return ErrEmptyTitle
	}

	m.Tasks[idx].Title = trimmedTitle
	m.Tasks[idx].TimeSpan = strings.TrimSpace(timeSpan)
	return m.save()
}

func (m Model) maxTodayTasks() int {
	if m.Config.MaxTodayTasks > 0 {
		return m.Config.MaxTodayTasks
	}
	return MaxTodayTasks
}

// PromoteToToday moves a task into TODAY if fewer than maxTodayTasks are active.
func (m *Model) PromoteToToday(id string) error {
	idx := m.findTaskIndex(id)
	if idx == -1 {
		return ErrTaskNotFound
	}
	if m.Tasks[idx].Status == StatusToday {
		return nil
	}
	if len(m.TodayTasks()) >= m.maxTodayTasks() {
		return ErrTodayFull
	}

	m.Tasks[idx].Status = StatusToday
	m.Tasks[idx].CompletedAt = nil
	return m.save()
}

// DemoteToInbox moves a task back into INBOX, freeing its TODAY slot if applicable.
func (m *Model) DemoteToInbox(id string) error {
	idx := m.findTaskIndex(id)
	if idx == -1 {
		return ErrTaskNotFound
	}
	if m.Tasks[idx].Status == StatusInbox {
		return nil
	}

	m.Tasks[idx].Status = StatusInbox
	m.Tasks[idx].CompletedAt = nil
	return m.save()
}

// MoveTask toggles a task between INBOX and TODAY, respecting the 3-task WIP limit.
func (m *Model) MoveTask(id string) error {
	idx := m.findTaskIndex(id)
	if idx == -1 {
		return ErrTaskNotFound
	}

	switch m.Tasks[idx].Status {
	case StatusInbox:
		return m.PromoteToToday(id)
	case StatusToday:
		return m.DemoteToInbox(id)
	default:
		return nil
	}
}

// CompleteTask marks a task as done, freeing its TODAY slot while retaining it in tasks.json.
func (m *Model) CompleteTask(id string) error {
	idx := m.findTaskIndex(id)
	if idx == -1 {
		return ErrTaskNotFound
	}

	now := time.Now().UTC()
	m.Tasks[idx].Status = StatusDone
	m.Tasks[idx].CompletedAt = &now
	return m.save()
}

func (m *Model) incrementTaskPomos(id string) error {
	idx := m.findTaskIndex(id)
	if idx == -1 {
		return ErrTaskNotFound
	}
	m.Tasks[idx].CompletedPomos++
	return m.save()
}

func (m Model) findTaskIndex(id string) int {
	for i, t := range m.Tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func (m Model) save() error {
	if m.StoragePath == "" {
		return nil
	}
	return SaveStore(m.StoragePath, StoreData{
		LastOpenedDate: m.LastOpenedDate,
		Tasks:          m.Tasks,
	})
}

func nextTaskID() string {
	seq := idSeq.Add(1)
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), seq)
}
