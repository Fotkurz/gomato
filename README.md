# Gomato

A minimalist terminal task manager and Pomodoro focus timer built in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), and [Bubbles](https://github.com/charmbracelet/bubbles).

Made for my own use, making it public in case anyone else needs something like this.

<div align="center">
  <img width="240" height="240" alt="gomato" src="https://github.com/user-attachments/assets/fb2b55bf-8388-4251-b8e6-a004b495df4f" />
</div>

## Features

- **TODAY'S FOCUS (3-Task WIP Limit)**: Hard-capped at 3 active tasks at a time so you stay focused on what matters now.
- **Collapsible INBOX**: Quickly capture incoming tasks (`i`) and promote them to `TODAY` (`m`) when a slot is open.
- **Task Editing & Time Spans**: Edit task titles (`e`) and attach optional time spans (`t`, e.g. `25m`, `1h`, `09:00-10:00`).
- **Start-Time Alerts & WSL Support**: Automatically alerts you when a `TODAY` task's scheduled start time arrives (e.g. `14:00-15:00`) and on Pomodoro transitions—using terminal bell (`\a`), Windows Toast + sound via `powershell.exe` in WSL, `notify-send` on Linux, or `osascript` on macOS.
- **Integrated Pomodoro Timer**: 25-minute Focus / 5-minute Break timer (`p`) locked to a task in `TODAY`, with terminal bell alerts (`\a`) and persistent `completed_pomos` counts.
- **Morning Ritual (Rollover Triage)**: On a new calendar day with unfinished `TODAY` tasks, prompts you to keep (`t`, with swap if full), defer to Inbox (`b`, increments `rollover_count`), or drop (`d`).
- **k9s-Style Command Palette (`:`)**: Press `:` and type commands like `:settings`, `:tasks`, `:timer`, `:capture`, or `:quit` with live filtering and `Tab` autocomplete.
- **Local JSON Persistence**: Automatically saves tasks to `./tasks.json` in the current working directory. Completed tasks (`Space`) free up their `TODAY` slot immediately while remaining in `tasks.json` for later review.

<img width="1253" height="196" alt="image" src="https://github.com/user-attachments/assets/19b70300-212f-4916-b1e3-888885866c34" />

## Requirements

- Go 1.27+ (or compatible Go toolchain)

## Getting Started

```bash
go mod tidy
go run .
```

Run tests:

```bash
go test -v ./...
```

## Keybindings

| Key | Action |
| --- | --- |
| `i` | Capture a new task into Inbox |
| `e` | Edit the selected task's title |
| `t` | Set or clear the selected task's time span |
| `m` | Move task (Inbox → Today if `< 3` active, or Today → Inbox) |
| `Space` | Mark selected task Done (frees Today slot, retained in `tasks.json`) |
| `p` | Start / pause Pomodoro timer for the selected `TODAY` task |
| `r` | Reset current timer session |
| `b` | Toggle between Focus (25m) and Break (5m) mode |
| `s` | Open Settings (`config.json`: focus/break minutes, WIP limit) |
| `:` | Open command palette (`:tasks`, `:settings`, `:archive`, `:timer`, `:capture`, `:quit`, ...) |
| `Tab` | Switch active pane (`TODAY` / `INBOX`) |
| `c` | Collapse / expand `INBOX` |
| `↑` / `k`, `↓` / `j` | Move cursor |
| `q` / `Ctrl+C` | Quit |

## Project Structure

- `main.go` — Bubble Tea program entrypoint
- `model.go` — Core `Model` state and `NewModel` constructor
- `task.go` — `Task` struct, 3-task WIP limit, and task CRUD/queries
- `timer.go` — Pomodoro timer transitions and terminal bell command
- `update.go` — Bubble Tea `Init`, `Update`, keybindings, and cursor navigation
- `ritual.go` — Morning Ritual rollover triage state machine
- `palette.go` — k9s-style `:` command palette with live filtering & autocomplete
- `alerts.go` — Scheduled task start-time reminders & WSL/Linux/macOS desktop alerts
- `view.go` — Lip Gloss split-pane layout, timer bar, and Morning Ritual modal rendering
- `storage.go` — Atomic JSON load/save for `./tasks.json`
- `config.go` — Load/save `./config.json` (Pomodoro durations, WIP limit, storage path)
- `model_test.go` — Unit tests for WIP limits, persistence, editing, Pomodoro, Morning Ritual, and config
