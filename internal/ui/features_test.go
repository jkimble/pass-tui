package ui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/config"
	"github.com/jkimble/pass-tui/internal/pass"
)

// Fake data only. Commands that would run pass-cli are checked for being
// returned, never run.

func key(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+s":
		return tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
}

func press(t *testing.T, m Model, keys ...string) (Model, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, k := range keys {
		var next tea.Model
		next, cmd = m.Update(key(k))
		m = next.(Model)
	}
	return m, cmd
}

func itemsWithUse() []pass.Item {
	mk := func(id, title, used string) pass.Item {
		it := pass.Item{ItemID: id, Title: title, Type: "Login", LastUseTime: used}
		it.Content.Title = title
		return it
	}
	return []pass.Item{
		mk("a", "banana", "2026-01-01T00:00:00Z"),
		mk("b", "Apple", ""),
		mk("c", "cherry", "2026-06-01T00:00:00Z"),
	}
}

func listOrder(m Model) string {
	out := ""
	for _, i := range m.itemsFiltered {
		out += m.items[i].ItemID
	}
	return out
}

func TestSortByNameAndRecent(t *testing.T) {
	m := NewModelWithOptions(WithConfig(config.Config{}, func(config.Config) error { return nil }))
	m.screen = screenItemList
	m.items = itemsWithUse()
	m.applyItemFilter()
	if got := listOrder(m); got != "bac" {
		t.Errorf("name order = %q, want bac (Apple, banana, cherry)", got)
	}

	m.itemsCursor = 1 // banana
	m, _ = press(t, m, "s")
	if got := listOrder(m); got != "cab" {
		t.Errorf("recent order = %q, want cab (never-used last)", got)
	}
	if it, _ := m.selectedItem(); it.ItemID != "a" {
		t.Errorf("sorting should keep banana selected, got %q", it.ItemID)
	}
	if m.cfg.Sort != config.SortRecent {
		t.Error("the sort choice should be saved")
	}
}

func TestWebURL(t *testing.T) {
	good := map[string]string{
		"https://example.com/login": "https://example.com/login",
		"example.com":               "https://example.com",
		" http://example.com ":      "http://example.com",
	}
	for in, want := range good {
		if got, err := webURL(in); err != nil || got != want {
			t.Errorf("webURL(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "javascript:alert(1)", "file:///etc/passwd", "ftp://example.com", "https://"} {
		if _, err := webURL(bad); err == nil {
			t.Errorf("webURL(%q) should be refused", bad)
		}
	}
}

func TestOpenURLUsesFakeBrowser(t *testing.T) {
	var opened []string
	old := startBrowser
	startBrowser = func(u string) error { opened = append(opened, u); return nil }
	defer func() { startBrowser = old }()

	m := NewModel()
	m.screen = screenItemList
	m.items = []pass.Item{fakeLogin()} // details already loaded
	m.applyItemFilter()
	if _, cmd := press(t, m, "o"); cmd == nil {
		t.Fatal("o should return a command to open the URL")
	}

	if msg := openURLCmd("https://example.com")().(urlOpenedMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	if msg := openURLCmd("javascript:alert(1)")().(urlOpenedMsg); msg.err == nil {
		t.Error("a non-web URL should never reach the browser")
	}
	if len(opened) != 1 || opened[0] != "https://example.com" {
		t.Errorf("opened = %v", opened)
	}
}

func TestOpenURLError(t *testing.T) {
	m := NewModel()
	next, _ := m.Update(urlOpenedMsg{err: errors.New("no browser")})
	if next.(Model).errMsg == "" {
		t.Error("a failed open should show an error")
	}
}

func TestTrashFlow(t *testing.T) {
	m := NewModel()
	m.screen = screenItemList
	m.currentVault = pass.Vault{Name: "Social"}
	m.items = fakeItems("social", 2)
	m.applyItemFilter()

	m, cmd := press(t, m, "t")
	if m.screen != screenLoading || cmd == nil {
		t.Fatalf("t should start loading the trash; screen = %v", m.screen)
	}

	trashed := fakeItems("old", 2)
	trashed[0].Content.Title, trashed[1].Content.Title = "Zebra", "aardvark"
	next, _ := m.Update(trashLoadedMsg{vault: "Social", items: trashed})
	m = next.(Model)
	if m.screen != screenTrash || m.trashItems[0].Content.Title != "aardvark" {
		t.Fatalf("trash should show, sorted; screen = %v", m.screen)
	}

	// Enter must not restore: only r does.
	if m2, c := press(t, m, "enter"); c != nil || m2.screen != screenTrash {
		t.Error("enter shouldn't restore")
	}
	m, cmd = press(t, m, "r")
	if m.screen != screenLoading || cmd == nil {
		t.Fatal("r should restore the selected item")
	}
	next, _ = m.Update(itemRestoredMsg{title: "aardvark"})
	m = next.(Model)
	if !m.trashRestored || m.searchLoaded {
		t.Error("a restore should mark the list and search for reloading")
	}
	next, _ = m.Update(trashLoadedMsg{vault: "Social", items: trashed[1:]})
	m = next.(Model)
	m, cmd = press(t, m, "esc")
	if m.screen != screenLoading || cmd == nil {
		t.Error("leaving the trash after a restore should reload the items")
	}
}

func TestStaleTrashIgnored(t *testing.T) {
	m := NewModel()
	m.screen = screenItemList
	m.currentVault = pass.Vault{Name: "Work"}
	next, _ := m.Update(trashLoadedMsg{vault: "Social", items: fakeItems("x", 1)})
	if next.(Model).screen == screenTrash {
		t.Error("trash for another vault shouldn't show")
	}
}

func TestNewNote(t *testing.T) {
	m := NewModel()
	m.screen = screenItemList
	m.currentVault = pass.Vault{Name: "Social"}
	m, _ = press(t, m, "n")
	if m.screen != screenNewItemChoose {
		t.Fatalf("n should ask what to create; screen = %v", m.screen)
	}
	m, _ = press(t, m, "n")
	if m.screen != screenNoteCreate {
		t.Fatalf("n again should open the note form; screen = %v", m.screen)
	}

	// No title: refused without calling pass-cli.
	m, cmd := press(t, m, "ctrl+s")
	if cmd != nil || m.errMsg == "" {
		t.Error("a note without a title should be refused")
	}

	m, _ = press(t, m, "H", "i", "tab", "a", "enter", "b")
	if m.noteForm.title.Value() != "Hi" || m.noteForm.body.Value() != "a\nb" {
		t.Errorf("title = %q, note = %q", m.noteForm.title.Value(), m.noteForm.body.Value())
	}
	next, _ := m.Update(tea.PasteMsg{Content: "c"})
	m = next.(Model)
	if m.noteForm.body.Value() != "a\nbc" {
		t.Errorf("paste should go into the note, got %q", m.noteForm.body.Value())
	}
	m, cmd = press(t, m, "ctrl+s")
	if m.screen != screenLoading || cmd == nil {
		t.Error("ctrl+s should create the note")
	}
}

func TestSettingsChangeDefaults(t *testing.T) {
	var saved config.Config
	off := false
	m := NewModelWithOptions(WithConfig(config.Config{Mouse: &off}, func(c config.Config) error { saved = c; return nil }))
	m.screen = screenSettings

	m.settingsCursor = settingPasswordLength
	m, _ = press(t, m, "right")
	if saved.PasswordLength != 32 || m.genRandom.length.Value() != "32" {
		t.Errorf("length = %d, generator starts at %q", saved.PasswordLength, m.genRandom.length.Value())
	}
	m, _ = press(t, m, "left", "left")
	if saved.PasswordLength != 20 {
		t.Errorf("length after going back twice = %d, want 20", saved.PasswordLength)
	}

	m.settingsCursor = settingClipboard
	m, _ = press(t, m, "enter")
	if saved.ClipboardSeconds != 45 || m.clipboardClearAfter().Seconds() != 45 {
		t.Errorf("clipboard = %d", saved.ClipboardSeconds)
	}

	m.settingsCursor = settingSort
	m, _ = press(t, m, "enter")
	if saved.Sort != config.SortRecent {
		t.Errorf("sort = %q", saved.Sort)
	}
}

func TestParseTimeFormats(t *testing.T) {
	for _, s := range []string{
		"2026-06-01T10:00:00Z", "2026-06-01T10:00:00", "2026-06-01 10:00:00",
		"2026-06-01 10:00:00 UTC", "2026-06-01 10:00:00.123 +0000 UTC",
		"1780308000", "1780308000000",
	} {
		got, ok := parseTime(s)
		if !ok || got.UTC().Format("2006-01-02") != "2026-06-01" {
			t.Errorf("parseTime(%q) = %v, %v", s, got, ok)
		}
	}
	for _, s := range []string{"", "0", "-1", "1970-01-01T00:00:00Z", "never"} {
		if _, ok := parseTime(s); ok {
			t.Errorf("parseTime(%q) should mean never used", s)
		}
	}
}
