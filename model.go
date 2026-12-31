package main

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/timer"
)

// Pane identifies which list currently has keyboard focus.
type Pane int

const (
	PaneToday Pane = iota
	PaneInbox
)

// inputMode tracks which text-input prompt or modal, if any, is currently active.
type inputMode int

const (
	modeNone inputMode = iota
	modeAdd
	modeEditTitle
	modeEditSpan
	modeMorningRitual
	modeSettings
	modeCommand
	modeArchive
)

// Model holds the application state for gomato.
type Model struct {
	Tasks          []Task
	LastOpenedDate string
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
	ConfigPath     string
	Config         Config

	focusTimer   timer.Model
	timerActive  bool
	timerMode    string
	activeTaskID string

	ritualQueue      []string
	ritualSwapping   bool
	ritualSwapCursor int
	settingsCursor   int
	paletteCursor    int
	archiveCursor    int
	alertedTasks     map[string]bool
	todayOverride    string
}

// NewModel initializes a Model and loads persisted tasks from storagePath.
func NewModel(storagePath string) (Model, error) {
	return newModelWithOptions(storagePath, DefaultConfigPath, "")
}

func newModelWithDate(storagePath, today string) (Model, error) {
	return newModelWithOptions(storagePath, "", today)
}

func newModelWithOptions(storagePath, configPath, today string) (Model, error) {
	cfg := DefaultConfig()
	if configPath != "" {
		loadedCfg, err := LoadConfig(configPath)
		if err != nil {
			return Model{}, err
		}
		cfg = loadedCfg
	}

	if storagePath == "" {
		storagePath = cfg.StoragePath
	}
	store, err := LoadStore(storagePath)
	if err != nil {
		return Model{}, err
	}

	ti := textinput.New()
	ti.Placeholder = "Capture task for Inbox..."
	ti.CharLimit = 120
	ti.Width = 48

	m := Model{
		Tasks:          store.Tasks,
		LastOpenedDate: store.LastOpenedDate,
		ActivePane:     PaneToday,
		Input:          ti,
		StoragePath:    storagePath,
		ConfigPath:     configPath,
		Config:         cfg,
		focusTimer:     timer.New(cfg.FocusDuration()),
		timerMode:      timerModeFocus,
		alertedTasks:   make(map[string]bool),
		todayOverride:  today,
	}
	if err := m.initMorningRitual(); err != nil {
		return Model{}, err
	}
	return m, nil
}

func (m Model) currentDate() string {
	if m.todayOverride != "" {
		return m.todayOverride
	}
	return time.Now().Format("2006-01-02")
}
