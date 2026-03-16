package macos

import (
	"fmt"
	"os/exec"
	"strings"
)

func Notify(title, message string) error {
	title = escapeAppleScript(title)
	message = escapeAppleScript(message)
	cmd := exec.Command("osascript", "-e", fmt.Sprintf(`display notification "%s" with title "%s"`, message, title))
	return cmd.Run()
}

func escapeAppleScript(value string) string {
	return strings.ReplaceAll(value, `"`, `\"`)
}
