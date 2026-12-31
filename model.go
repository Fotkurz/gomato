package main

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// MaxTodayTasks is the hard-enforced WIP limit for TODAY'S FOCUS.
const MaxTodayTasks = 3

var (
	ErrTodayFull    = errors.New("today is full (3/3)")
	ErrTaskNotFound = errors.New("task not found")
	ErrEmptyTitle   = errors.New("task title cannot be empty")
)

var idSeq atomic.Int64

// Pane identifies which list currently has keyboard focus.
type Pane int

const (
	PaneToday Pane = iota
	PaneInbox
)

// Status represents the lifecycle state of a task.
type Status string

const (
	StatusInbox Status = "inbox"
	StatusToday Status = "today"
	StatusDone  Status = "done"
)

// inputMode tracks which text-input prompt, if any, is currently active.
type inputMode int

const (
	modeNone inputMode = iota
	modeAdd
	modeEditTitle
	modeEditSpan
)

// Task represents a single todo item persisted in tasks.json.
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	TimeSpan    string     `json:"time_span,omitempty"`
	Status      Status     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// Model holds the application state for gomato.
type Model struct {
	Tasks          []Task
	ActivePane     Pane
	TodayCursor    int
	InboxCursor    int
	InboxCollapsed bool
	Mode           inputMode
	EditingID      string
	Input          textinput.Model
	StatusMsg      string
	Width          int
	Height         int
	StoragePath    string
}

// NewModel initializes a Model and loads persisted tasks from storagePath.
func NewModel(storagePath string) (Model, error) {
	if storagePath == "" {
		storagePath = DefaultStoragePath
	}
	tasks, err := LoadTasks(storagePath)
	if err != nil {
		return Model{}, err
	}

	ti := textinput.New()
	ti.Placeholder = "Capture task for Inbox..."
	ti.CharLimit = 120
	ti.Width = 48

	return Model{
		Tasks:       tasks,
		ActivePane:  PaneToday,
		Input:       ti,
		StoragePath: storagePath,
	}, nil
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.Mode != modeNone {
			return m.updateInput(msg)
		}
		return m.updateNormal(msg)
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
		m.Mode = modeAdd
		m.EditingID = ""
		m.Input.Placeholder = "Capture task for Inbox..."
		m.Input.SetValue("")
		m.StatusMsg = ""
		return m, m.Input.Focus()

	case "e":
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

	case "t":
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

	case "up", "k":
		m.moveCursor(-1)

	case "down", "j":
		m.moveCursor(1)

	case "m":
		id, ok := m.selectedTaskID()
		if !ok {
			return m, nil
		}
		if err := m.MoveTask(id); err != nil {
			m.StatusMsg = err.Error()
			return m, nil
		}
		m.clampCursors()
		if m.ActivePane == PaneInbox {
			m.StatusMsg = "Moved to TODAY"
		} else {
			m.StatusMsg = "Moved to INBOX"
		}

	case " ":
		id, ok := m.selectedTaskID()
		if !ok {
			return m, nil
		}
		if err := m.CompleteTask(id); err != nil {
			m.StatusMsg = err.Error()
			return m, nil
		}
		m.clampCursors()
		m.StatusMsg = "Marked Done (slot freed)"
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

// PromoteToToday moves a task into TODAY if fewer than MaxTodayTasks are active.
func (m *Model) PromoteToToday(id string) error {
	idx := m.findTaskIndex(id)
	if idx == -1 {
		return ErrTaskNotFound
	}
	if m.Tasks[idx].Status == StatusToday {
		return nil
	}
	if len(m.TodayTasks()) >= MaxTodayTasks {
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
	return SaveTasks(m.StoragePath, m.Tasks)
}

func nextTaskID() string {
	seq := idSeq.Add(1)
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), seq)
}
