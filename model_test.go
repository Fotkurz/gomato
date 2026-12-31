package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func newTestModel(t *testing.T) (Model, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.json")
	m, err := NewModel(path)
	if err != nil {
		t.Fatalf("NewModel failed: %v", err)
	}
	return m, path
}

func TestLoadTasksMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.json")
	tasks, err := LoadTasks(path)
	if err != nil {
		t.Fatalf("expected no error for missing file, got %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected 0 tasks, got %d", len(tasks))
	}
}

func TestAddInboxTaskAndPersistence(t *testing.T) {
	m, path := newTestModel(t)

	if _, err := m.AddInboxTask("   "); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("expected ErrEmptyTitle, got %v", err)
	}

	task, err := m.AddInboxTask("  Write gomato spec  ")
	if err != nil {
		t.Fatalf("AddInboxTask failed: %v", err)
	}
	if task.Title != "Write gomato spec" {
		t.Fatalf("expected trimmed title, got %q", task.Title)
	}
	if task.Status != StatusInbox {
		t.Fatalf("expected StatusInbox, got %q", task.Status)
	}

	reloaded, err := NewModel(path)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if len(reloaded.InboxTasks()) != 1 {
		t.Fatalf("expected 1 inbox task after reload, got %d", len(reloaded.InboxTasks()))
	}
}

func TestTodayWIPLimitEnforced(t *testing.T) {
	m, _ := newTestModel(t)

	var ids []string
	for _, title := range []string{"One", "Two", "Three", "Four"} {
		task, err := m.AddInboxTask(title)
		if err != nil {
			t.Fatalf("AddInboxTask(%q) failed: %v", title, err)
		}
		ids = append(ids, task.ID)
	}

	for i := 0; i < MaxTodayTasks; i++ {
		if err := m.PromoteToToday(ids[i]); err != nil {
			t.Fatalf("PromoteToToday(%d) failed: %v", i, err)
		}
	}

	if got := len(m.TodayTasks()); got != MaxTodayTasks {
		t.Fatalf("expected %d today tasks, got %d", MaxTodayTasks, got)
	}

	err := m.PromoteToToday(ids[3])
	if !errors.Is(err, ErrTodayFull) {
		t.Fatalf("expected ErrTodayFull when promoting 4th task, got %v", err)
	}
	if got := len(m.TodayTasks()); got != MaxTodayTasks {
		t.Fatalf("expected today count to remain %d, got %d", MaxTodayTasks, got)
	}
	if got := len(m.InboxTasks()); got != 1 {
		t.Fatalf("expected 4th task to remain in inbox, got %d inbox tasks", got)
	}
}

func TestCompleteTaskFreesSlotAndRetainsHistory(t *testing.T) {
	m, path := newTestModel(t)

	var ids []string
	for _, title := range []string{"One", "Two", "Three", "Four"} {
		task, err := m.AddInboxTask(title)
		if err != nil {
			t.Fatalf("AddInboxTask(%q) failed: %v", title, err)
		}
		ids = append(ids, task.ID)
	}

	for i := 0; i < 3; i++ {
		if err := m.PromoteToToday(ids[i]); err != nil {
			t.Fatalf("PromoteToToday(%d) failed: %v", i, err)
		}
	}

	if err := m.CompleteTask(ids[0]); err != nil {
		t.Fatalf("CompleteTask failed: %v", err)
	}
	if got := len(m.TodayTasks()); got != 2 {
		t.Fatalf("expected 2 today tasks after completion, got %d", got)
	}
	if got := len(m.DoneTasks()); got != 1 {
		t.Fatalf("expected 1 done task, got %d", got)
	}
	if m.DoneTasks()[0].CompletedAt == nil {
		t.Fatal("expected CompletedAt to be set on completed task")
	}

	// Promoting the 4th task should now succeed.
	if err := m.PromoteToToday(ids[3]); err != nil {
		t.Fatalf("expected PromoteToToday to succeed after slot freed, got %v", err)
	}

	reloaded, err := NewModel(path)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if got := len(reloaded.TodayTasks()); got != 3 {
		t.Fatalf("expected 3 today tasks after reload, got %d", got)
	}
	if got := len(reloaded.DoneTasks()); got != 1 {
		t.Fatalf("expected 1 done task retained after reload, got %d", got)
	}
}

func TestDemoteToInboxFreesSlot(t *testing.T) {
	m, _ := newTestModel(t)

	t1, _ := m.AddInboxTask("One")
	t2, _ := m.AddInboxTask("Two")
	t3, _ := m.AddInboxTask("Three")
	t4, _ := m.AddInboxTask("Four")

	_ = m.MoveTask(t1.ID)
	_ = m.MoveTask(t2.ID)
	_ = m.MoveTask(t3.ID)

	if err := m.MoveTask(t1.ID); err != nil {
		t.Fatalf("MoveTask demote failed: %v", err)
	}
	if got := len(m.TodayTasks()); got != 2 {
		t.Fatalf("expected 2 today tasks after demote, got %d", got)
	}
	if err := m.MoveTask(t4.ID); err != nil {
		t.Fatalf("MoveTask promote after demote failed: %v", err)
	}
	if got := len(m.TodayTasks()); got != 3 {
		t.Fatalf("expected 3 today tasks, got %d", got)
	}
}

func TestUpdateTaskTitleAndTimeSpan(t *testing.T) {
	m, path := newTestModel(t)

	task, err := m.AddInboxTask("Draft spec")
	if err != nil {
		t.Fatalf("AddInboxTask failed: %v", err)
	}

	if err := m.UpdateTask(task.ID, "   ", "25m"); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("expected ErrEmptyTitle, got %v", err)
	}

	if err := m.UpdateTask(task.ID, "  Finalize spec  ", "  25m  "); err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}

	reloaded, err := NewModel(path)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	inbox := reloaded.InboxTasks()
	if len(inbox) != 1 {
		t.Fatalf("expected 1 inbox task, got %d", len(inbox))
	}
	if inbox[0].Title != "Finalize spec" || inbox[0].TimeSpan != "25m" {
		t.Fatalf("unexpected updated task: %+v", inbox[0])
	}

	if err := reloaded.UpdateTask(task.ID, inbox[0].Title, "  "); err != nil {
		t.Fatalf("clearing time span failed: %v", err)
	}
	if got := reloaded.InboxTasks()[0].TimeSpan; got != "" {
		t.Fatalf("expected empty time span after clear, got %q", got)
	}
}

func TestV01BackwardsCompatibilityDefaultsCompletedPomos(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	v01JSON := `[{"id":"1","title":"Legacy task","status":"today","created_at":"2026-12-31T10:00:00Z"}]`
	if err := os.WriteFile(path, []byte(v01JSON), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	m, err := NewModel(path)
	if err != nil {
		t.Fatalf("NewModel failed: %v", err)
	}
	today := m.TodayTasks()
	if len(today) != 1 {
		t.Fatalf("expected 1 today task, got %d", len(today))
	}
	if today[0].CompletedPomos != 0 {
		t.Fatalf("expected CompletedPomos=0 for legacy v0.1 task, got %d", today[0].CompletedPomos)
	}
}

func TestPomodoroFocusAndBreakLifecycle(t *testing.T) {
	m, path := newTestModel(t)

	task, err := m.AddInboxTask("Fix auth token bug")
	if err != nil {
		t.Fatalf("AddInboxTask failed: %v", err)
	}
	if err := m.PromoteToToday(task.ID); err != nil {
		t.Fatalf("PromoteToToday failed: %v", err)
	}

	m.activeTaskID = task.ID
	m.timerActive = true
	m.timerMode = timerModeFocus

	nextModel, cmd := m.handleTimerTimeout()
	if cmd == nil {
		t.Fatal("expected bell command on timer timeout")
	}
	m = nextModel.(Model)

	if m.timerActive {
		t.Fatal("expected timer to pause after focus timeout")
	}
	if m.timerMode != timerModeBreak {
		t.Fatalf("expected BREAK mode after focus timeout, got %q", m.timerMode)
	}
	if m.focusTimer.Timeout != breakDuration {
		t.Fatalf("expected %v break duration, got %v", breakDuration, m.focusTimer.Timeout)
	}

	reloaded, err := NewModel(path)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if got := reloaded.TodayTasks()[0].CompletedPomos; got != 1 {
		t.Fatalf("expected CompletedPomos=1 persisted, got %d", got)
	}

	// Break timeout returns to FOCUS mode.
	nextModel, _ = m.handleTimerTimeout()
	m = nextModel.(Model)
	if m.timerMode != timerModeFocus {
		t.Fatalf("expected FOCUS mode after break timeout, got %q", m.timerMode)
	}
	if m.focusTimer.Timeout != focusDuration {
		t.Fatalf("expected %v focus duration, got %v", focusDuration, m.focusTimer.Timeout)
	}
}

func TestTimerToggleModeAndReset(t *testing.T) {
	m, _ := newTestModel(t)

	m.toggleTimerMode()
	if m.timerMode != timerModeBreak || m.focusTimer.Timeout != 5*time.Minute {
		t.Fatalf("expected BREAK mode with 5m, got %q (%v)", m.timerMode, m.focusTimer.Timeout)
	}

	m.toggleTimerMode()
	if m.timerMode != timerModeFocus || m.focusTimer.Timeout != 25*time.Minute {
		t.Fatalf("expected FOCUS mode with 25m, got %q (%v)", m.timerMode, m.focusTimer.Timeout)
	}
}

func TestMorningRitualTriageAndDatePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	err := SaveStore(path, StoreData{
		LastOpenedDate: "2026-12-30",
		Tasks: []Task{
			{ID: "1", Title: "Keep me", Status: StatusToday},
			{ID: "2", Title: "Defer me", Status: StatusToday},
			{ID: "3", Title: "Drop me", Status: StatusToday},
		},
	})
	if err != nil {
		t.Fatalf("SaveStore failed: %v", err)
	}

	m, err := newModelWithDate(path, "2026-12-31")
	if err != nil {
		t.Fatalf("newModelWithDate failed: %v", err)
	}
	if m.Mode != modeMorningRitual {
		t.Fatalf("expected modeMorningRitual on new day, got %v", m.Mode)
	}
	if len(m.ritualQueue) != 3 {
		t.Fatalf("expected 3 tasks in ritualQueue, got %d", len(m.ritualQueue))
	}

	// 1. Keep first task
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = next.(Model)
	// 2. Send second task to inbox/backlog
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	m = next.(Model)
	// 3. Drop third task
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = next.(Model)

	if m.Mode != modeNone {
		t.Fatalf("expected modeNone after ritual completes, got %v", m.Mode)
	}
	if m.LastOpenedDate != "2026-12-31" {
		t.Fatalf("expected LastOpenedDate updated to 2026-12-31, got %q", m.LastOpenedDate)
	}

	reloaded, err := newModelWithDate(path, "2026-12-31")
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if reloaded.Mode != modeNone {
		t.Fatalf("expected no ritual on same day reload, got %v", reloaded.Mode)
	}
	if got := len(reloaded.TodayTasks()); got != 1 {
		t.Fatalf("expected 1 today task, got %d", got)
	}
	if got := len(reloaded.InboxTasks()); got != 1 || reloaded.InboxTasks()[0].RolloverCount != 1 {
		t.Fatalf("expected 1 inbox task with RolloverCount=1, got %+v", reloaded.InboxTasks())
	}
}

func TestMorningRitualSwapWhenTodayFull(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	err := SaveStore(path, StoreData{
		LastOpenedDate: "2026-12-30",
		Tasks: []Task{
			{ID: "1", Title: "One", Status: StatusToday},
			{ID: "2", Title: "Two", Status: StatusToday},
			{ID: "3", Title: "Three", Status: StatusToday},
			{ID: "4", Title: "Four", Status: StatusToday},
		},
	})
	if err != nil {
		t.Fatalf("SaveStore failed: %v", err)
	}

	m, err := newModelWithDate(path, "2026-12-31")
	if err != nil {
		t.Fatalf("newModelWithDate failed: %v", err)
	}

	// Keep first 3 tasks.
	for i := 0; i < 3; i++ {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
		m = next.(Model)
	}

	// 4th task triggers swap prompt when pressing 't'.
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = next.(Model)
	if !m.ritualSwapping {
		t.Fatal("expected ritualSwapping=true when TODAY already has 3 confirmed tasks")
	}

	// Confirm swap of first confirmed task ('One') to inbox.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)

	if m.Mode != modeNone {
		t.Fatalf("expected ritual to finish after swap, got %v", m.Mode)
	}
	if got := len(m.TodayTasks()); got != 3 {
		t.Fatalf("expected 3 today tasks after swap, got %d", got)
	}
	if got := len(m.InboxTasks()); got != 1 || m.InboxTasks()[0].Title != "One" {
		t.Fatalf("expected 'One' demoted to inbox, got %+v", m.InboxTasks())
	}
}

func TestConfigLoadSaveAndSettingsModal(t *testing.T) {
	dir := t.TempDir()
	tasksPath := filepath.Join(dir, "tasks.json")
	cfgPath := filepath.Join(dir, "config.json")

	// Missing config returns defaults.
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if cfg.FocusMinutes != 25 || cfg.BreakMinutes != 5 || cfg.MaxTodayTasks != 3 {
		t.Fatalf("unexpected default config: %+v", cfg)
	}

	m, err := newModelWithOptions(tasksPath, cfgPath, "2026-12-31")
	if err != nil {
		t.Fatalf("newModelWithOptions failed: %v", err)
	}

	// Open settings with 's', increase focus duration to 30m, save with enter.
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = next.(Model)
	if m.Mode != modeSettings {
		t.Fatalf("expected modeSettings, got %v", m.Mode)
	}

	for i := 0; i < 5; i++ {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
		m = next.(Model)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)

	if m.Mode != modeNone {
		t.Fatalf("expected modeNone after saving settings, got %v", m.Mode)
	}
	if m.focusTimer.Timeout != 30*time.Minute {
		t.Fatalf("expected focusTimer reset to 30m, got %v", m.focusTimer.Timeout)
	}

	reloadedCfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig after save failed: %v", err)
	}
	if reloadedCfg.FocusMinutes != 30 {
		t.Fatalf("expected FocusMinutes=30 persisted, got %d", reloadedCfg.FocusMinutes)
	}
}

func TestCommandPaletteNavigation(t *testing.T) {
	dir := t.TempDir()
	m, err := newModelWithOptions(filepath.Join(dir, "tasks.json"), filepath.Join(dir, "config.json"), "2026-12-31")
	if err != nil {
		t.Fatalf("newModelWithOptions failed: %v", err)
	}

	// Open command palette with ':'.
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{':'}})
	m = next.(Model)
	if m.Mode != modeCommand {
		t.Fatalf("expected modeCommand, got %v", m.Mode)
	}

	// Type "settings" and press Enter.
	for _, r := range "settings" {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.Mode != modeSettings {
		t.Fatalf("expected modeSettings after :settings, got %v", m.Mode)
	}

	// From settings, open ':' and run "tasks" to return to main view.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{':'}})
	m = next.(Model)
	for _, r := range "tasks" {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.Mode != modeNone {
		t.Fatalf("expected modeNone after :tasks, got %v", m.Mode)
	}
}

func TestArchiveViewRestoreToInbox(t *testing.T) {
	dir := t.TempDir()
	tasksPath := filepath.Join(dir, "tasks.json")
	err := SaveStore(tasksPath, StoreData{
		LastOpenedDate: "2026-12-31",
		Tasks: []Task{
			{ID: "1", Title: "Completed task", Status: StatusDone},
			{ID: "2", Title: "Dropped task", Status: StatusDropped},
		},
	})
	if err != nil {
		t.Fatalf("SaveStore failed: %v", err)
	}

	m, err := newModelWithOptions(tasksPath, filepath.Join(dir, "config.json"), "2026-12-31")
	if err != nil {
		t.Fatalf("newModelWithOptions failed: %v", err)
	}

	// Open :archive via command palette.
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{':'}})
	m = next.(Model)
	for _, r := range "archive" {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.Mode != modeArchive {
		t.Fatalf("expected modeArchive after :archive, got %v", m.Mode)
	}

	// Restore first archived task back to Inbox with 'm'.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = next.(Model)
	if got := len(m.InboxTasks()); got != 1 || m.InboxTasks()[0].Title != "Completed task" {
		t.Fatalf("expected 'Completed task' restored to Inbox, got %+v", m.InboxTasks())
	}
	if got := len(m.ArchivedTasks()); got != 1 {
		t.Fatalf("expected 1 archived task remaining, got %d", got)
	}

	// Restore second archived task with Enter and return to tasks with Esc.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if got := len(m.InboxTasks()); got != 2 {
		t.Fatalf("expected 2 tasks in Inbox after restoring both, got %d", got)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.Mode != modeNone {
		t.Fatalf("expected modeNone after Esc, got %v", m.Mode)
	}
}

func TestParseStartTimeAndTaskStartReminder(t *testing.T) {
	now := time.Date(2026, 12, 31, 14, 2, 0, 0, time.Local)

	if _, ok := parseStartTime("25m", now); ok {
		t.Fatal("expected duration '25m' not to parse as clock time")
	}
	start, ok := parseStartTime("14:00-15:00", now)
	if !ok {
		t.Fatal("expected '14:00-15:00' to parse")
	}
	if start.Hour() != 14 || start.Minute() != 0 {
		t.Fatalf("expected 14:00, got %v", start)
	}

	m, _ := newTestModel(t)
	task, _ := m.AddInboxTask("Deep work block")
	_ = m.PromoteToToday(task.ID)
	_ = m.UpdateTask(task.ID, task.Title, "14:00-15:00")

	// First check at 14:02 triggers alert command and status message.
	cmd := m.checkTaskReminders(now)
	if cmd == nil {
		t.Fatal("expected alert command when scheduled start time arrives")
	}
	if m.StatusMsg == "" {
		t.Fatal("expected StatusMsg to be set on reminder")
	}

	// Second check does not re-alert for the same task start.
	m.StatusMsg = ""
	if cmd := m.checkTaskReminders(now.Add(1 * time.Minute)); cmd != nil {
		t.Fatal("expected no duplicate alert for already-alerted task start")
	}

	// End of time block (15:00) triggers wrap-up alert once.
	endNow := time.Date(2026, 12, 31, 15, 0, 0, 0, time.Local)
	if cmd := m.checkTaskReminders(endNow); cmd == nil {
		t.Fatal("expected alert command when scheduled time block ends")
	}
	if cmd := m.checkTaskReminders(endNow.Add(1 * time.Minute)); cmd != nil {
		t.Fatal("expected no duplicate alert for already-alerted task end")
	}
}

func TestStartingPomodoroEmitsAlert(t *testing.T) {
	m, _ := newTestModel(t)
	task, _ := m.AddInboxTask("Write tests")
	_ = m.PromoteToToday(task.ID)

	next, cmd := m.toggleTimer()
	m = next.(Model)
	if !m.timerActive {
		t.Fatal("expected timerActive=true")
	}
	if cmd == nil {
		t.Fatal("expected batched timer start + alert command")
	}
}
