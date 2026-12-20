package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// fakeClipboard replaces the system clipboard for a test. Fake data only.
func fakeClipboard(t *testing.T) *string {
	t.Helper()
	var board string
	oldW, oldR := clipboardWrite, clipboardRead
	clipboardWrite = func(s string) error { board = s; return nil }
	clipboardRead = func() (string, error) { return board, nil }
	t.Cleanup(func() { clipboardWrite, clipboardRead = oldW, oldR })
	return &board
}

// copySecret runs copySecretCmd and feeds the result to the model.
func copySecret(t *testing.T, m Model, value string) Model {
	t.Helper()
	next, _ := m.Update(copySecretCmd("Password", value)())
	return next.(Model)
}

func runCmd(cmd tea.Cmd) {
	if cmd != nil {
		cmd()
	}
}

func TestSecretIsClearedLater(t *testing.T) {
	board := fakeClipboard(t)
	m := copySecret(t, NewModel(), "not-a-real-password")
	if *board != "not-a-real-password" {
		t.Fatalf("clipboard = %q", *board)
	}
	if !strings.Contains(m.flashMsg, "clears in 30s") {
		t.Errorf("flash = %q, want it to say when it clears", m.flashMsg)
	}
	next, cmd := m.Update(clipboardClearMsg{hash: hashSecret("not-a-real-password")})
	runCmd(cmd)
	if *board != "" {
		t.Errorf("clipboard = %q, want it cleared", *board)
	}
	if next.(Model).clipHash != "" {
		t.Error("nothing should be waiting to be cleared any more")
	}
}

func TestClearSkipsSomethingYouCopiedSince(t *testing.T) {
	board := fakeClipboard(t)
	m := copySecret(t, NewModel(), "not-a-real-password")
	*board = "something you copied in another app"
	_, cmd := m.Update(clipboardClearMsg{hash: hashSecret("not-a-real-password")})
	runCmd(cmd)
	if *board != "something you copied in another app" {
		t.Errorf("clipboard = %q; your own copy shouldn't be wiped", *board)
	}
}

func TestOlderClearIsIgnoredAfterNewerCopy(t *testing.T) {
	board := fakeClipboard(t)
	m := copySecret(t, NewModel(), "first-fake")
	m = copySecret(t, m, "second-fake")
	// The first copy's timer fires; the second copy has its own.
	_, cmd := m.Update(clipboardClearMsg{hash: hashSecret("first-fake")})
	runCmd(cmd)
	if *board != "second-fake" {
		t.Errorf("clipboard = %q; the newer copy should stay until its own timer", *board)
	}
}

func TestUsernameIsNotCleared(t *testing.T) {
	fakeClipboard(t)
	next, _ := NewModel().Update(copyToClipboardCmd("Username", "someone")())
	if next.(Model).clipHash != "" {
		t.Error("copying a username shouldn't schedule a clear")
	}
}

func TestClipboardClearedOnExit(t *testing.T) {
	board := fakeClipboard(t)
	m := copySecret(t, NewModel(), "not-a-real-password")
	m.ClearClipboardOnExit()
	if *board != "" {
		t.Errorf("clipboard = %q, want it cleared on exit", *board)
	}
}

func TestRevealedPasswordHidesItself(t *testing.T) {
	m := NewModel()
	m.screen = screenItemDetail
	m, _ = m.toggleReveal()
	if !m.revealDetail {
		t.Fatal("password should be shown")
	}
	gen := m.revealGen

	// Hidden and shown again: the first timer must not hide the second reveal.
	m, _ = m.toggleReveal()
	m, _ = m.toggleReveal()
	m = m.onRevealHide(revealHideMsg{gen: gen})
	if !m.revealDetail {
		t.Error("an old timer hid a newer reveal")
	}
	m = m.onRevealHide(revealHideMsg{gen: m.revealGen})
	if m.revealDetail {
		t.Error("password should hide when its timer fires")
	}
}

func TestLeavingDetailsHidesPassword(t *testing.T) {
	m := NewModel()
	m.screen = screenItemDetail
	m.revealDetail = true
	next, _ := m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if next.(Model).revealDetail {
		t.Error("password should hide when leaving the details screen")
	}
}
