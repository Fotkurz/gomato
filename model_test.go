package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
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
