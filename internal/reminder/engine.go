package reminder

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/emmyoop/standup/internal/config"
	"github.com/emmyoop/standup/internal/macos"
)

type Snapshot struct {
	MeetingActive bool            `json:"meeting_active"`
	MeetingTitle  string          `json:"meeting_title"`
	Reminders     []ReminderState `json:"reminders"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type ReminderState struct {
	ID                     string    `json:"id"`
	Label                  string    `json:"label"`
	Phase                  string    `json:"phase"`
	CompletedStandSessions int       `json:"completed_stand_sessions"`
	LastTransition         time.Time `json:"last_transition"`
	NextPromptAt           time.Time `json:"next_prompt_at"`
}

type Engine struct {
	mu             sync.RWMutex
	cfg            config.Config
	state          map[string]*cycleState
	lastMilestones map[string]int
	snapshot       Snapshot
}

type cycleState struct {
	Phase                  string
	LastTransition         time.Time
	CompletedStandSessions int
}

func New(cfg config.Config) *Engine {
	now := time.Now()
	state := make(map[string]*cycleState, len(cfg.TimedReminders))
	for _, reminder := range cfg.TimedReminders {
		state[reminder.ID] = &cycleState{
			Phase:          "work",
			LastTransition: now,
		}
	}
	return &Engine{
		cfg:            cfg,
		state:          state,
		lastMilestones: map[string]int{},
	}
}

func (e *Engine) ReplaceConfig(cfg config.Config) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.cfg = cfg
	now := time.Now()
	for _, reminder := range cfg.TimedReminders {
		if _, ok := e.state[reminder.ID]; !ok {
			e.state[reminder.ID] = &cycleState{Phase: "work", LastTransition: now}
		}
	}
	e.rebuildSnapshotLocked(false, "")
}

func (e *Engine) Snapshot() Snapshot {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.snapshot
}

func (e *Engine) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(e.cfg.PollIntervalSeconds) * time.Second)
	defer ticker.Stop()

	e.tick()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.tick()
		}
	}
}

func (e *Engine) tick() {
	e.mu.Lock()
	defer e.mu.Unlock()

	meetingActive, meetingTitle, err := macos.MeetingInProgress(e.cfg.Calendar)
	if err != nil {
		log.Printf("calendar check error: %v", err)
		meetingActive = false
		meetingTitle = ""
	}

	now := time.Now()
	for _, reminder := range e.cfg.TimedReminders {
		if !reminder.Enabled {
			continue
		}
		state := e.state[reminder.ID]
		if state == nil {
			state = &cycleState{Phase: "work", LastTransition: now}
			e.state[reminder.ID] = state
		}

		switch state.Phase {
		case "work":
			if now.Sub(state.LastTransition) < time.Duration(reminder.WorkSeconds)*time.Second {
				continue
			}
			if reminder.SkipDuringMeetings && meetingActive {
				continue
			}
			if err := macos.Notify(reminder.Label, reminder.StandMessage); err != nil {
				log.Printf("stand notification failed for %s: %v", reminder.ID, err)
			}
			state.Phase = "stand"
			state.LastTransition = now
		case "stand":
			if now.Sub(state.LastTransition) < time.Duration(reminder.StandSeconds)*time.Second {
				continue
			}
			if err := macos.Notify(reminder.Label, reminder.SitMessage); err != nil {
				log.Printf("sit notification failed for %s: %v", reminder.ID, err)
			}
			state.Phase = "work"
			state.LastTransition = now
			state.CompletedStandSessions++
			e.fireMilestones(reminder, state.CompletedStandSessions)
		}
	}

	e.rebuildSnapshotLocked(meetingActive, meetingTitle)
}

func (e *Engine) fireMilestones(reminder config.TimedReminder, completed int) {
	for _, milestone := range e.cfg.MilestoneReminders {
		if !milestone.Enabled || milestone.AfterCompletedStandSessions <= 0 {
			continue
		}
		if completed%milestone.AfterCompletedStandSessions != 0 {
			continue
		}
		if last, ok := e.lastMilestones[milestone.ID]; ok && completed-last < milestone.CooldownSessions {
			continue
		}
		if err := macos.Notify(milestone.Label, fmt.Sprintf("%s After %d completed stand sessions.", milestone.Message, completed)); err != nil {
			log.Printf("milestone notification failed for %s: %v", milestone.ID, err)
			continue
		}
		e.lastMilestones[milestone.ID] = completed
	}
	_ = reminder
}

func (e *Engine) rebuildSnapshotLocked(meetingActive bool, meetingTitle string) {
	reminders := make([]ReminderState, 0, len(e.cfg.TimedReminders))
	now := time.Now()
	for _, reminder := range e.cfg.TimedReminders {
		state := e.state[reminder.ID]
		if state == nil {
			continue
		}
		next := state.LastTransition
		if state.Phase == "work" {
			next = next.Add(time.Duration(reminder.WorkSeconds) * time.Second)
		} else {
			next = next.Add(time.Duration(reminder.StandSeconds) * time.Second)
		}
		reminders = append(reminders, ReminderState{
			ID:                     reminder.ID,
			Label:                  reminder.Label,
			Phase:                  state.Phase,
			CompletedStandSessions: state.CompletedStandSessions,
			LastTransition:         state.LastTransition,
			NextPromptAt:           next,
		})
	}
	e.snapshot = Snapshot{
		MeetingActive: meetingActive,
		MeetingTitle:  meetingTitle,
		Reminders:     reminders,
		UpdatedAt:     now,
	}
}
