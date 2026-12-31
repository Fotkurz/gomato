package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const reminderCheckInterval = 30 * time.Second
const reminderWindow = 15 * time.Minute

type reminderTickMsg time.Time

func reminderTickCmd() tea.Cmd {
	return tea.Tick(reminderCheckInterval, func(t time.Time) tea.Msg {
		return reminderTickMsg(t)
	})
}

// parseStartTime extracts a local HH:MM / H:MM start time from a task's TimeSpan
// (e.g. "09:30", "9:30-10:30", "14:00 - 15:00"). Durations like "25m" return false.
func parseStartTime(timeSpan string, now time.Time) (time.Time, bool) {
	start, hasStart, _, _ := parseTimeSpanWindow(timeSpan, now)
	return start, hasStart
}

func parseTimeSpanWindow(timeSpan string, now time.Time) (time.Time, bool, time.Time, bool) {
	s := strings.TrimSpace(timeSpan)
	if s == "" || !strings.Contains(s, ":") {
		return time.Time{}, false, time.Time{}, false
	}

	parts := strings.SplitN(s, "-", 2)
	start, okStart := parseClockTime(parts[0], now)
	if !okStart {
		return time.Time{}, false, time.Time{}, false
	}

	if len(parts) == 2 {
		end, okEnd := parseClockTime(parts[1], now)
		if okEnd {
			return start, true, end, true
		}
	}
	return start, true, time.Time{}, false
}

func parseClockTime(raw string, now time.Time) (time.Time, bool) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 2 {
		return time.Time{}, false
	}

	hour, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || hour < 0 || hour > 23 {
		return time.Time{}, false
	}
	minute, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || minute < 0 || minute > 59 {
		return time.Time{}, false
	}

	return time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location()), true
}

func (m *Model) checkTaskReminders(now time.Time) tea.Cmd {
	if m.alertedTasks == nil {
		m.alertedTasks = make(map[string]bool)
	}

	for _, t := range m.TodayTasks() {
		start, hasStart, end, hasEnd := parseTimeSpanWindow(t.TimeSpan, now)
		if !hasStart {
			continue
		}

		startKey := "start:" + t.ID
		if !m.alertedTasks[startKey] {
			if m.timerActive && t.ID == m.activeTaskID {
				m.alertedTasks[startKey] = true
			} else if !now.Before(start) && now.Sub(start) <= reminderWindow {
				m.alertedTasks[startKey] = true
				m.StatusMsg = fmt.Sprintf("Time to start: %s (%s)", t.Title, t.TimeSpan)
				return sendAlertCmd("gomato — Time to start!", fmt.Sprintf("%s (%s)", t.Title, t.TimeSpan))
			}
		}

		endKey := "end:" + t.ID
		if hasEnd && !m.alertedTasks[endKey] && !now.Before(end) && now.Sub(end) <= reminderWindow {
			m.alertedTasks[endKey] = true
			m.StatusMsg = fmt.Sprintf("Time block ended: %s (%s)", t.Title, t.TimeSpan)
			return sendAlertCmd("gomato — Time block ended!", fmt.Sprintf("%s (%s) — wrap up or take a break", t.Title, t.TimeSpan))
		}
	}

	return nil
}

// isWSL reports whether gomato is running inside Windows Subsystem for Linux.
func isWSL() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" || os.Getenv("WSL_INTEROP") != "" {
		return true
	}
	data, err := os.ReadFile("/proc/version")
	if err != nil {
		return false
	}
	lower := strings.ToLower(string(data))
	return strings.Contains(lower, "microsoft") || strings.Contains(lower, "wsl")
}

// sendAlertCmd rings the terminal bell and triggers a desktop/WSL alert asynchronously.
func sendAlertCmd(title, message string) tea.Cmd {
	return func() tea.Msg {
		_, _ = os.Stdout.WriteString("\a")

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		switch {
		case isWSL():
			sendWSLAlert(ctx, title, message)
		case runtime.GOOS == "linux":
			if path, err := exec.LookPath("notify-send"); err == nil {
				_ = exec.CommandContext(ctx, path, title, message).Run()
			}
		case runtime.GOOS == "darwin":
			if path, err := exec.LookPath("osascript"); err == nil {
				script := fmt.Sprintf(`display notification %q with title %q`, message, title)
				_ = exec.CommandContext(ctx, path, "-e", script).Run()
			}
		}
		return nil
	}
}

func sendWSLAlert(ctx context.Context, title, message string) {
	psPath, err := exec.LookPath("powershell.exe")
	if err != nil {
		return
	}

	safeTitle := escapeXML(title)
	safeMsg := escapeXML(message)
	script := fmt.Sprintf(`
[System.Media.SystemSounds]::Exclamation.Play()
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml('<toast><visual><binding template="ToastText02"><text id="1">%s</text><text id="2">%s</text></binding></visual></toast>')
$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('gomato').Show($toast)
`, safeTitle, safeMsg)

	_ = exec.CommandContext(ctx, psPath, "-NoProfile", "-NonInteractive", "-Command", script).Run()
}

func escapeXML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}
