package ui

import "os/exec"

// execLogin runs `pass-cli login` with the inherited TTY so the user can
// complete the interactive OAuth/web flow. tea.ExecProcess pauses the program,
// hands over the terminal, then restores Bubble Tea afterwards.
func execLogin() *exec.Cmd {
	return exec.Command("pass-cli", "login")
}
