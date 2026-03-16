# standup

`standup` is a macOS-first Go app that runs in the background and reminds you when to stand up, when to sit back down, and when to trigger milestone reminders such as water or pushups. It checks your Apple Calendar before sending stand prompts so it can wait until meetings end.

## What it does

- Runs a configurable stand/sit cycle.
- Delays stand reminders while a matching calendar event is active.
- Supports milestone reminders that are not tied to wall-clock time.
  - Example: remind me to drink water every 2 completed stand sessions.
  - Example: remind me to do pushups every 4 completed stand sessions.
- Exposes a local dashboard at `http://127.0.0.1:9842` where you can edit the JSON config.

## Why this shape

This first version avoids heavyweight desktop dependencies and uses native macOS facilities:

- Notifications are sent via `osascript`.
- Meeting detection is read from the macOS Calendar app.
- The app itself is a single Go process with a local dashboard.

That keeps the core logic easy to extend while leaving room for a fuller tray app later if you want one.

## Run locally

1. Make sure `asdf` is available.
2. In this repo, install or activate the pinned Go version:

```bash
asdf install
```

3. Run the app:

```bash
go run ./cmd/standup
```

4. Open the dashboard:

```text
http://127.0.0.1:9842
```

The app creates its config at `~/Library/Application Support/standup/config.json` or the platform-specific user config directory returned by Go.

### Optional: direnv (recommended)

If you export a work `GITHUB_TOKEN` globally, `gh` will prefer that token everywhere and ignore your `gh auth login` credentials. This repo includes a per-repo `.envrc` that unsets `GITHUB_TOKEN`/`GH_TOKEN` so `gh` uses your personal login here, and it also pins `GOROOT` and `GOCACHE` for this project.

This requires `direnv` installed and its zsh hook enabled (typically `eval "$(direnv hook zsh)"` in `~/.zshrc`).

`direnv allow` is the explicit trust step that enables `.envrc` for this directory.

```bash
direnv allow
```

No `direnv` fallback:

```bash
env -u GITHUB_TOKEN -u GH_TOKEN gh auth status
env -u GITHUB_TOKEN -u GH_TOKEN gh auth login -h github.com
```

## Config model

Timed reminders:

- `work_seconds`: how long you stay seated before a stand prompt.
- `stand_seconds`: how long you stay standing before a sit prompt.
- `skip_during_meetings`: if `true`, the app waits while a calendar event is active.

Milestone reminders:

- `after_completed_stand_sessions`: trigger after every N completed stand sessions.
- `cooldown_sessions`: minimum stand sessions before the same milestone can fire again.

Calendar filtering:

- `calendars`: optional allow-list of calendar names.
- `busy_event_keywords`: optional event-title filters used to decide which events count as meetings.

## GitHub

The module and repo are named for `github.com/emmyoop/standup`. I have not created the remote GitHub repository from this environment yet.

For this repo only, `direnv` can keep `gh` on your personal auth while your other repos continue using a token-based workflow (or use the `env -u GITHUB_TOKEN -u GH_TOKEN gh ...` fallback).
