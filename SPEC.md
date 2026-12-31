# gomato — v0.1 Specification

`gomato` is a terminal task manager built in Go with Bubble Tea, Lip Gloss, and Bubbles.

## Core Concepts

- **TODAY'S FOCUS (3-Task WIP Limit)**: Holds at most **3 active tasks** at a time. Attempting to promote a 4th task from the Inbox is blocked until a slot is freed.
- **INBOX**: Captures incoming tasks quickly. Can be collapsed/expanded in the UI.
- **Done / Review**: Marking a task Done sets its status to `done` with a completion timestamp. This frees up its `TODAY` slot immediately while keeping the task in `tasks.json` for later review.
- **Persistence**: Tasks are stored in `./tasks.json` in the current working directory and saved after every mutation.

## Keybindings (v0.1)

| Key | Action |
| --- | --- |
| `i` | Capture a new task into Inbox |
| `e` | Edit the selected task's title |
| `t` | Set or clear the selected task's time span (e.g. `25m`, `09:00-10:00`) |
| `m` | Move task (promote Inbox → Today if `< 3` active, or demote Today → Inbox) |
| `Space` | Mark selected task Done (frees Today slot, retained in `tasks.json`) |
| `p` | Start / pause Pomodoro timer for selected `TODAY` task |
| `r` | Reset current timer session |
| `b` | Toggle between Focus (25m) and Break (5m) mode |
| `t` / `b` / `d` | Morning Ritual triage: Keep Today / Send to Inbox / Drop |
| `Tab` | Switch active pane (`TODAY` / `INBOX`) |
| `q` | Quit |

## Guardrails

- **Scope**: Build v0.1 only (JSON persistence, Inbox capture, and hard-enforced 3-task WIP limit for TODAY). Do not add timers, SQLite, or calendar sync yet.
- **Stack**: `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/lipgloss`, and `github.com/charmbracelet/bubbles`.
- **Structure**: Keep files small and idiomatic (`main.go`, `model.go`, `storage.go`, `view.go`).
