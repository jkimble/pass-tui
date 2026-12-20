package ui

import (
	"os/exec"
	"runtime"
)

// loginScript runs `pass-cli login` and, if it fails, waits for enter before
// returning, so its error message stays on screen instead of being redrawn
// over by the TUI. The terminal is passed straight through, so the login flow
// behaves exactly as it does when run by hand.
const loginScript = `pass-cli login
status=$?
if [ $status -ne 0 ]; then
  printf '\nLogin failed (exit %d). Press enter to return to Pass TUI...' "$status"
  read _
fi
exit $status`

// execLogin builds the login command. tea.ExecProcess hands it the terminal,
// then restores the TUI when it exits.
func execLogin() *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("pass-cli", "login")
	}
	return exec.Command("sh", "-c", loginScript)
}
