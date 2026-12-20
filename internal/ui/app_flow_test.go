package ui

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/jkimble/pass-tui/internal/config"
)

// These tests run the whole program in a fake terminal, the way a person
// would use it. pass-cli is a fake shell script serving made-up vaults and
// items: PATH is replaced so the real pass-cli can't be found, and every
// test checks that before it starts.

// fakePassCLI answers the commands Pass TUI runs with fake data, logs every
// call, and fails on anything it doesn't expect.
const fakePassCLI = `#!/bin/sh
echo "$*" >> "$FAKE_LOG"
case "$*" in
info)
	echo "Fake User" ;;
"vault list --output json")
	echo '{"vaults":[{"name":"Personal","vault_id":"v1","share_id":"s1","items_count":2},{"name":"Work","vault_id":"v2","share_id":"s2","items_count":1}]}' ;;
"item list Personal --filter-state=active --output json")
	echo '{"items":[{"id":"i1","share_id":"s1","vault_id":"v1","state":"Active","flags":[],"title":"Example Site","item_type":"Login","last_use_time":"2026-06-01T00:00:00Z"},{"id":"i2","share_id":"s1","vault_id":"v1","state":"Active","flags":[],"title":"Other Site","item_type":"Login","last_use_time":""}]}' ;;
"item list Work --filter-state=active --output json")
	echo '{"items":[{"id":"i3","share_id":"s2","vault_id":"v2","state":"Active","flags":[],"title":"Work Wiki","item_type":"Login","last_use_time":""}]}' ;;
"item view --share-id=s1 --item-id=i1 --output json")
	echo '{"item":{"id":"i1","share_id":"s1","vault_id":"v1","content":{"title":"Example Site","note":"","item_uuid":"u1","content":{"Login":{"email":"someone@example.com","username":"someone","password":"not-a-real-password","urls":["https://example.com"],"totp_uri":"","passkeys":[],"autofill_urls":[]}},"extra_fields":[]},"state":"Active","flags":[],"pinned":false},"attachments":[]}' ;;
"item trash --share-id=s1 --item-id=i1")
	exit 0 ;;
*)
	echo "fake pass-cli: unexpected command: $*" >&2
	exit 1 ;;
esac
`

// startApp runs Pass TUI against the fake pass-cli and returns it with the
// path of the call log.
func startApp(t *testing.T) (*teatest.TestModel, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pass-cli"), []byte(fakePassCLI), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "calls.log")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+"/usr/bin:/bin")
	t.Setenv("FAKE_LOG", log)
	if got, err := exec.LookPath("pass-cli"); err != nil || got != filepath.Join(dir, "pass-cli") {
		t.Fatalf("pass-cli resolves to %q (%v), not the fake; refusing to run", got, err)
	}

	// Never touch the real clipboard.
	oldWrite := clipboardWrite
	t.Cleanup(func() { clipboardWrite = oldWrite })

	off := false
	m := NewModelWithOptions(WithConfig(config.Config{Mouse: &off}, func(config.Config) error { return nil }))
	tm := teatest.NewTestModel(t, m,
		teatest.WithInitialTermSize(100, 30),
		teatest.WithProgramOptions(tea.WithColorProfile(colorprofile.Ascii)),
	)
	t.Cleanup(func() { _ = tm.Quit() })
	return tm, log
}

var escapes = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// waitFor waits until the screen has shown text. The renderer only redraws
// what changed, so wait for text that's new on the screen.
func waitFor(t *testing.T, tm *teatest.TestModel, text string) {
	t.Helper()
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(escapes.ReplaceAll(b, nil), []byte(text))
	}, teatest.WithDuration(5*time.Second), teatest.WithCheckInterval(20*time.Millisecond))
}

func sendKeys(tm *teatest.TestModel, keys ...string) {
	for _, k := range keys {
		tm.Send(key(k))
	}
}

func finish(t *testing.T, tm *teatest.TestModel) Model {
	t.Helper()
	tm.Send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	return tm.FinalModel(t, teatest.WithFinalTimeout(5*time.Second)).(Model)
}

func calls(t *testing.T, log string) []string {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestAppBrowseOpenAndCopy(t *testing.T) {
	var copied []string
	tm, log := startApp(t)
	clipboardWrite = func(s string) error { copied = append(copied, s); return nil }

	waitFor(t, tm, "List Vaults")
	sendKeys(tm, "enter") // List Vaults
	waitFor(t, tm, "Select a vault")
	sendKeys(tm, "enter") // Personal
	waitFor(t, tm, "Other Site")
	sendKeys(tm, "enter") // Example Site
	waitFor(t, tm, "someone@example.com")
	sendKeys(tm, "c")
	waitFor(t, tm, "copied")

	m := finish(t, tm)
	if m.screen != screenItemDetail {
		t.Errorf("screen = %v, want the details screen", m.screen)
	}
	if len(copied) != 1 || copied[0] != "not-a-real-password" {
		t.Errorf("clipboard got %q", copied)
	}
	want := []string{
		"info",
		"vault list --output json",
		"item list Personal --filter-state=active --output json",
		"item view --share-id=s1 --item-id=i1 --output json",
	}
	if got := calls(t, log); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("pass-cli calls:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestAppTrashAnItem(t *testing.T) {
	tm, log := startApp(t)
	waitFor(t, tm, "List Vaults")
	sendKeys(tm, "enter")
	waitFor(t, tm, "Select a vault")
	sendKeys(tm, "enter")
	waitFor(t, tm, "Other Site")
	sendKeys(tm, "d")
	waitFor(t, tm, "Move this item to trash?")
	sendKeys(tm, "y")
	waitFor(t, tm, "Item moved to trash")
	m := finish(t, tm)

	got := calls(t, log)
	if !contains(got, "item trash --share-id=s1 --item-id=i1") {
		t.Errorf("the item wasn't trashed; calls:\n%s", strings.Join(got, "\n"))
	}
	if n := count(got, "item list Personal --filter-state=active --output json"); n != 2 {
		t.Errorf("the list should reload after trashing; listed %d times", n)
	}
	if m.screen != screenItemList {
		t.Errorf("screen = %v, want the item list", m.screen)
	}
}

func TestAppSearchAcrossVaults(t *testing.T) {
	tm, log := startApp(t)
	waitFor(t, tm, "List Vaults")
	sendKeys(tm, "down", "enter") // Search
	waitFor(t, tm, "Work Wiki")   // results from every vault once loaded
	// Keys are handled in order, so the final model has seen all of
	// "wiki" before the quit key. (Waiting for the typed text on screen
	// doesn't work: it's drawn a letter or two at a time.)
	tm.Type("wiki")
	m := finish(t, tm)

	if len(m.searchResults) != 1 || m.searchResults[0].Item.Content.Title != "Work Wiki" {
		t.Errorf("results = %+v", m.searchResults)
	}
	got := calls(t, log)
	for _, c := range []string{"item list Personal --filter-state=active --output json", "item list Work --filter-state=active --output json"} {
		if !contains(got, c) {
			t.Errorf("search didn't run %q; calls:\n%s", c, strings.Join(got, "\n"))
		}
	}
}

func contains(list []string, s string) bool { return count(list, s) > 0 }

func count(list []string, s string) int {
	n := 0
	for _, x := range list {
		if x == s {
			n++
		}
	}
	return n
}
