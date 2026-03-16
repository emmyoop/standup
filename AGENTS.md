# Agent Notes (standup)

These notes are for coding agents (Codex, Claude, etc.) working in this repo. Keep changes small, verify locally, and avoid introducing heavyweight desktop frameworks unless explicitly requested.

## Repo Goal

`standup` is a macOS-first Go app that:

- Reminds you when to stand up and when to sit down again (timed cycle).
- Suppresses stand prompts while you are in a meeting (Calendar-aware).
- Supports additional reminders that are not time-based (milestones triggered by completed stand sessions), e.g. drink water, do pushups.

## Quick Start

- Install toolchain: `asdf install`
- Run: `go run ./cmd/standup`
- Config (default): `~/Library/Application Support/standup/config.json` (or whatever Go returns from `os.UserConfigDir()` on this system)
- Dashboard: `http://127.0.0.1:9842`

If your environment cannot bind ports (some sandboxes), the reminder engine still runs but the dashboard will fail to listen.

## Dev Environment Conventions

### Go version

- Go is pinned via `.tool-versions` (asdf).
- In restricted environments, keep `GOCACHE` inside the repo: `export GOCACHE="$PWD/.gocache"`.

### GitHub auth (token vs `gh auth`)

If `GITHUB_TOKEN` or `GH_TOKEN` is exported in the shell, GitHub CLI (`gh`) will prefer it and may ignore stored credentials from `gh auth login`.

This repo includes a `.envrc` intended to be used with `direnv` to scope those variables:

- Unsets `GITHUB_TOKEN` and `GH_TOKEN` in this repo only.
- Pins `GOROOT` and `GOCACHE` for predictable builds.

If you do not want `direnv`, use per-command unsetting instead:

- `env -u GITHUB_TOKEN -u GH_TOKEN gh auth status`
- `env -u GITHUB_TOKEN -u GH_TOKEN gh repo create ...`

## Architecture Overview

Entry point:

- `cmd/standup/main.go`: loads config, starts the app, handles SIGINT/SIGTERM.

Core runtime:

- `internal/app/app.go`: wires reminder engine + local dashboard and supports config reload.
- `internal/reminder/engine.go`: polling loop, phase transitions, milestone triggers, snapshot state.

macOS integrations:

- `internal/macos/notify.go`: sends notifications via `osascript`.
- `internal/macos/calendar.go`: checks Apple Calendar for an active event "now" and returns its title.

Dashboard/config:

- `internal/web/server.go`: serves a local HTML dashboard and a JSON config editor (`POST /api/config`).

## Key Behaviors

### Stand/sit cycle

Each timed reminder has:

- `work_seconds`: time seated/working before stand prompt
- `stand_seconds`: time standing before sit prompt
- `skip_during_meetings`: if true, stand prompts wait until the meeting ends

### Meeting detection (Calendar)

- Uses AppleScript against the macOS Calendar app (default `Calendar`).
- "Meeting" is defined by an event active around now (a small +/- window).
- Optional filters:
  - `calendar.calendars`: allow-list of calendar names
  - `calendar.busy_event_keywords`: event title keyword match (case-insensitive)

Notes:

- The first time this runs on a machine, macOS may prompt for Calendar access.
- If the Calendar check fails, the engine logs and treats it as "not in meeting" (fail-open).

### Milestone reminders (non-time-based)

Milestones are triggered off the count of completed stand sessions for the timed reminder cycle:

- `after_completed_stand_sessions`: fire every N completed stand sessions
- `cooldown_sessions`: minimum sessions before the same milestone can fire again

## Extending the App

Common additions and the likely touch points:

- Add new reminder type: add config schema in `internal/config/config.go`, update engine in `internal/reminder/engine.go`.
- Add more meeting-awareness rules: adjust AppleScript generation in `internal/macos/calendar.go`.
- Add a tray/menu bar UI: would be a new package; keep it optional and macOS-first unless cross-platform is explicitly required.

## Verification Checklist

- Format: `gofmt -w ./...` (or list files explicitly)
- Build: `go build ./...`
- Run: `go run ./cmd/standup`

In restricted environments, set:

- `GOROOT="$HOME/.asdf/installs/golang/<version>/go"`
- `GOCACHE="$PWD/.gocache"`

## Publishing to GitHub

This repo is intended to live at `github.com/emmyoop/standup`.

Typical sequence:

- `git init -b main` (if needed)
- `git add . && git commit -m "Initial commit"`
- `env -u GITHUB_TOKEN -u GH_TOKEN gh repo create emmyoop/standup --private --source=. --remote=origin --push`

