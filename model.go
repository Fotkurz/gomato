package main

import (
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/timer"
)

// Pane identifies which list currently has keyboard focus.
type Pane int

const (
	PaneToday Pane = iota
	PaneInbox
)

// inputMode tracks which text-input prompt, if any, is currently active.
type inputMode int

const (
	modeNone inputMode = iota
	modeAdd
	modeEditTitle
	modeEditSpan
)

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

	focusTimer   timer.Model
	timerActive  bool
	timerMode    string
	activeTaskID string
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
		focusTimer:  timer.New(focusDuration),
		timerMode:   timerModeFocus,
	}, nil
}
