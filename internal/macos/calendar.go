package macos

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/emmyoop/standup/internal/config"
)

func MeetingInProgress(cfg config.CalendarConfig) (bool, string, error) {
	if !cfg.Enabled {
		return false, "", nil
	}

	script := buildCalendarScript(cfg)
	cmd := exec.Command("osascript", "-e", script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return false, "", fmt.Errorf("calendar check failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	title := strings.TrimSpace(stdout.String())
	if title == "" || title == "__NO_MEETING__" {
		return false, "", nil
	}
	return true, title, nil
}

func buildCalendarScript(cfg config.CalendarConfig) string {
	calClause := ""
	if len(cfg.Calendars) > 0 {
		quoted := make([]string, 0, len(cfg.Calendars))
		for _, name := range cfg.Calendars {
			quoted = append(quoted, fmt.Sprintf("%q", name))
		}
		calClause = fmt.Sprintf(`
		set allowedCalendars to {%s}
		if allowedCalendars does not contain calendarName then
			set shouldInspect to false
		end if`, strings.Join(quoted, ", "))
	}

	keywordClause := ""
	if len(cfg.BusyEventKeywords) > 0 {
		quoted := make([]string, 0, len(cfg.BusyEventKeywords))
		for _, keyword := range cfg.BusyEventKeywords {
			quoted = append(quoted, fmt.Sprintf("%q", strings.ToLower(keyword)))
		}
		keywordClause = fmt.Sprintf(`
		set matchingKeywords to {%s}
		set loweredTitle to (summaryText as text)
		set loweredTitle to do shell script "printf %%s " & quoted form of loweredTitle & " | tr '[:upper:]' '[:lower:]'"
		set keywordMatch to false
		repeat with candidate in matchingKeywords
			if loweredTitle contains candidate then
				set keywordMatch to true
				exit repeat
			end if
		end repeat
		if keywordMatch is false then
			set shouldInspect to false
		end if`, strings.Join(quoted, ", "))
	}

	return fmt.Sprintf(`
tell application %q
	set nowDate to current date
	set windowStart to nowDate - 60
	set windowEnd to nowDate + 60
	repeat with cal in calendars
		set calendarName to (name of cal) as text
		set shouldInspect to true%s
		if shouldInspect is true then
			set currentEvents to (every event of cal whose start date <= windowEnd and end date >= windowStart)
			repeat with evt in currentEvents
				set summaryText to summary of evt
				set shouldInspect to true%s
				if shouldInspect is true then
					return summaryText
				end if
			end repeat
		end if
	end repeat
end tell
return "__NO_MEETING__"`, cfg.App, calClause, keywordClause)
}
