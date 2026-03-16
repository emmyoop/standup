package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const defaultJSON = `{
  "poll_interval_seconds": 30,
  "dashboard_port": 9842,
  "calendar": {
    "enabled": true,
    "app": "Calendar",
    "calendars": [],
    "busy_event_keywords": ["meeting", "call", "sync", "1:1", "zoom", "teams"]
  },
  "timed_reminders": [
    {
      "id": "stand-cycle",
      "label": "Stand cycle",
      "enabled": true,
      "skip_during_meetings": true,
      "work_seconds": 3000,
      "stand_seconds": 600,
      "stand_message": "Time to stand up.",
      "sit_message": "You can sit down again."
    }
  ],
  "milestone_reminders": [
    {
      "id": "drink-water",
      "label": "Drink water",
      "enabled": true,
      "message": "Drink some water.",
      "after_completed_stand_sessions": 2,
      "cooldown_sessions": 2
    }
  ]
}`

type Config struct {
	PollIntervalSeconds int                 `json:"poll_interval_seconds"`
	DashboardPort       int                 `json:"dashboard_port"`
	Calendar            CalendarConfig      `json:"calendar"`
	TimedReminders      []TimedReminder     `json:"timed_reminders"`
	MilestoneReminders  []MilestoneReminder `json:"milestone_reminders"`
}

type CalendarConfig struct {
	Enabled           bool     `json:"enabled"`
	App               string   `json:"app"`
	Calendars         []string `json:"calendars"`
	BusyEventKeywords []string `json:"busy_event_keywords"`
}

type TimedReminder struct {
	ID                 string `json:"id"`
	Label              string `json:"label"`
	Enabled            bool   `json:"enabled"`
	SkipDuringMeetings bool   `json:"skip_during_meetings"`
	WorkSeconds        int    `json:"work_seconds"`
	StandSeconds       int    `json:"stand_seconds"`
	StandMessage       string `json:"stand_message"`
	SitMessage         string `json:"sit_message"`
}

type MilestoneReminder struct {
	ID                          string `json:"id"`
	Label                       string `json:"label"`
	Enabled                     bool   `json:"enabled"`
	Message                     string `json:"message"`
	AfterCompletedStandSessions int    `json:"after_completed_stand_sessions"`
	CooldownSessions            int    `json:"cooldown_sessions"`
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "standup", "config.json"), nil
}

func Ensure(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(defaultJSON), 0o644)
}

func Load(path string) (Config, []byte, error) {
	var cfg Config
	body, err := os.ReadFile(path)
	if err != nil {
		return cfg, nil, err
	}
	if err := json.Unmarshal(body, &cfg); err != nil {
		return cfg, body, err
	}
	cfg.applyDefaults()
	return cfg, body, nil
}

func Save(path string, body []byte) (Config, error) {
	var cfg Config
	if err := json.Unmarshal(body, &cfg); err != nil {
		return cfg, err
	}
	cfg.applyDefaults()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return cfg, err
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.PollIntervalSeconds <= 0 {
		c.PollIntervalSeconds = 30
	}
	if c.DashboardPort <= 0 {
		c.DashboardPort = 9842
	}
	if c.Calendar.App == "" {
		c.Calendar.App = "Calendar"
	}
	for i := range c.TimedReminders {
		if c.TimedReminders[i].ID == "" {
			c.TimedReminders[i].ID = c.TimedReminders[i].Label
		}
		if c.TimedReminders[i].WorkSeconds <= 0 {
			c.TimedReminders[i].WorkSeconds = 3000
		}
		if c.TimedReminders[i].StandSeconds <= 0 {
			c.TimedReminders[i].StandSeconds = 600
		}
	}
	for i := range c.MilestoneReminders {
		if c.MilestoneReminders[i].ID == "" {
			c.MilestoneReminders[i].ID = c.MilestoneReminders[i].Label
		}
		if c.MilestoneReminders[i].CooldownSessions <= 0 {
			c.MilestoneReminders[i].CooldownSessions = c.MilestoneReminders[i].AfterCompletedStandSessions
		}
	}
}
