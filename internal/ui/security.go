package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
)

const (
	// revealHideAfter is how long a revealed password stays visible.
	revealHideAfter = 15 * time.Second
)

// Clipboard access, swappable in tests so they never touch the real clipboard.
var (
	clipboardWrite = clipboard.WriteAll
	clipboardRead  = clipboard.ReadAll
)

// clipboardClearMsg fires clipboardClearAfter() after a secret was copied.
type clipboardClearMsg struct {
	hash string
}

// revealHideMsg fires revealHideAfter a password was revealed.
type revealHideMsg struct {
	gen int
}

// hashSecret identifies a copied value without keeping it in memory.
func hashSecret(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// copySecretCmd copies a password or TOTP code. Unlike copyToClipboardCmd,
// the clipboard is cleared again after clipboardClearAfter().
func copySecretCmd(label, value string) tea.Cmd {
	return func() tea.Msg {
		return clipboardCopiedMsg{label: label, err: clipboardWrite(value), secretHash: hashSecret(value)}
	}
}

// clipboardClearAfter is how long a copied password or TOTP code stays on
// the clipboard, from the settings (30 seconds by default).
func (m Model) clipboardClearAfter() time.Duration {
	return time.Duration(m.cfg.ClipboardSecs()) * time.Second
}

// onSecretCopied remembers what was copied and schedules clearing it.
func (m Model) onSecretCopied(msg clipboardCopiedMsg) (Model, tea.Cmd) {
	m.clipHash = msg.secretHash
	m.flashStyle = SuccessStyle
	m.flashMsg = fmt.Sprintf("%s copied, clears in %ds", msg.label, m.cfg.ClipboardSecs())
	hash := msg.secretHash
	return m, tea.Batch(
		flashClearCmd(2*time.Second),
		tea.Tick(m.clipboardClearAfter(), func(time.Time) tea.Msg { return clipboardClearMsg{hash: hash} }),
	)
}

// onClipboardClear clears the clipboard, unless something newer was copied
// since: by Pass TUI (which scheduled its own clear) or by you elsewhere.
func (m Model) onClipboardClear(msg clipboardClearMsg) (Model, tea.Cmd) {
	if msg.hash != m.clipHash {
		return m, nil
	}
	m.clipHash = ""
	return m, func() tea.Msg {
		clearClipboardIfUnchanged(msg.hash)
		return nil
	}
}

// clearClipboardIfUnchanged empties the clipboard if it still holds the
// value with this hash.
func clearClipboardIfUnchanged(hash string) {
	if hash == "" {
		return
	}
	current, err := clipboardRead()
	if err == nil && hashSecret(current) == hash {
		_ = clipboardWrite("")
	}
}

// ClearClipboardOnExit clears a password or TOTP code that's still waiting
// to be cleared when Pass TUI quits, so quitting early doesn't leave it on
// the clipboard.
func (m Model) ClearClipboardOnExit() {
	clearClipboardIfUnchanged(m.clipHash)
}

// toggleReveal shows or hides the password on the details screen. A shown
// password hides itself again after revealHideAfter.
func (m Model) toggleReveal() (Model, tea.Cmd) {
	m.revealDetail = !m.revealDetail
	m.revealGen++
	if !m.revealDetail {
		return m, nil
	}
	gen := m.revealGen
	return m, tea.Tick(revealHideAfter, func(time.Time) tea.Msg { return revealHideMsg{gen: gen} })
}

// onRevealHide hides the password, unless it was hidden and shown again
// since, which started a new timer.
func (m Model) onRevealHide(msg revealHideMsg) Model {
	if msg.gen == m.revealGen {
		m.revealDetail = false
	}
	return m
}
