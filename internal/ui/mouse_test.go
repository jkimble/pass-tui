package ui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/jkimble/pass-tui/internal/config"
	"github.com/jkimble/pass-tui/internal/pass"
)

// Fake data only. Saving settings goes to a fake, never the real file.

func TestFirstRunAsksAboutMouse(t *testing.T) {
	var saved []config.Config
	save := func(c config.Config) error { saved = append(saved, c); return nil }
	m := NewModelWithOptions(WithConfig(config.Config{}, save))
	if m.screen != screenMousePrompt {
		t.Fatalf("screen = %v, want the mouse question", m.screen)
	}

	// The login check finishes while the question is showing: it must wait.
	next, _ := m.Update(loginCheckedMsg{loggedIn: true})
	m = next.(Model)
	if m.screen != screenMousePrompt {
		t.Fatal("the login check shouldn't skip the question")
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // "Yes"
	m = next.(Model)
	if !m.mouseOn || len(saved) != 1 || saved[0].Mouse == nil || !*saved[0].Mouse {
		t.Fatalf("mouse on = %v, saved = %v", m.mouseOn, saved)
	}
	if m.screen != screenHome {
		t.Errorf("screen = %v, want Home after answering", m.screen)
	}
}

func TestNoQuestionOnceAnswered(t *testing.T) {
	off := false
	m := NewModelWithOptions(WithConfig(config.Config{Mouse: &off}, nil))
	if m.screen == screenMousePrompt {
		t.Error("shouldn't ask again once answered")
	}
}

func TestSettingsTogglesMouse(t *testing.T) {
	off := false
	var saved config.Config
	m := NewModelWithOptions(WithConfig(config.Config{Mouse: &off}, func(c config.Config) error { saved = c; return nil }))
	m.screen = screenSettings
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if !m.mouseOn || saved.Mouse == nil || !*saved.Mouse {
		t.Errorf("mouse on = %v, saved = %v", m.mouseOn, saved.Mouse)
	}
	if cmd == nil {
		t.Error("expected a command to turn mouse capture on")
	}
}

func TestHelpOpensAndCloses(t *testing.T) {
	m := NewModel()
	m.screen = screenHome
	next, _ := m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	m = next.(Model)
	if !m.showHelp {
		t.Fatal("? should open help")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = next.(Model)
	if m.showHelp || m.homeCursor != 0 {
		t.Errorf("any key should only close help; help = %v, cursor = %d", m.showHelp, m.homeCursor)
	}
}

func TestQuestionMarkIsTypedInSearch(t *testing.T) {
	m := NewModel()
	m.screen = screenSearch
	m.searchLoaded = true
	m.searchInput.Focus()
	next, _ := m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	m = next.(Model)
	if m.showHelp || m.searchInput.Value() != "?" {
		t.Errorf("? should be typed into search; help = %v, value = %q", m.showHelp, m.searchInput.Value())
	}
}

// waitForZone waits for bubblezone to record a row's position after a render.
func waitForZone(t *testing.T, id string) *zone.ZoneInfo {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if z := zone.Get(id); z != nil && !z.IsZero() {
			return z
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("zone %q never appeared", id)
	return nil
}

func clickAt(m Model, z *zone.ZoneInfo) Model {
	next, _ := m.Update(tea.MouseClickMsg{X: z.StartX + 1, Y: z.StartY, Button: tea.MouseLeft})
	return next.(Model)
}

func TestClickSelectsThenOpens(t *testing.T) {
	m := NewModel()
	m.mouseOn = true
	m.width, m.height = 80, 30
	m.screen = screenHome
	m.View() // records where each row is

	z := waitForZone(t, rowID(screenHome, 2)) // "Generate Password"
	m = clickAt(m, z)
	if m.homeCursor != 2 || m.screen != screenHome {
		t.Fatalf("first click should select; cursor = %d, screen = %v", m.homeCursor, m.screen)
	}
	m = clickAt(m, z)
	if m.screen != screenGenerateChoose {
		t.Errorf("clicking the selected row should open it; screen = %v", m.screen)
	}
}

func TestWheelMovesAndMouseOffIgnored(t *testing.T) {
	m := NewModel()
	m.screen = screenHome
	wheel := tea.MouseWheelMsg{Button: tea.MouseWheelDown}

	next, _ := m.Update(wheel)
	if next.(Model).homeCursor != 0 {
		t.Error("mouse input should be ignored while mouse support is off")
	}
	m.mouseOn = true
	next, _ = m.Update(wheel)
	if next.(Model).homeCursor != 1 {
		t.Errorf("wheel down should move down; cursor = %d", next.(Model).homeCursor)
	}
}

func TestPreviewLoadsAfterSelectionRests(t *testing.T) {
	m := NewModel()
	m.width, m.height = 140, 30
	m.screen = screenItemList
	m.currentVault = pass.Vault{Name: "Social"}
	m.items = fakeItems("social", 3)
	m.applyItemFilter()

	m, cmd := m.schedulePreview()
	if cmd == nil || m.previewID != "social-0" {
		t.Fatalf("expected a preview for the first item, got id %q", m.previewID)
	}
	if _, again := m.schedulePreview(); again != nil {
		t.Error("the same selection shouldn't schedule a second preview")
	}
	// The cursor moved on before the timer fired: no pass-cli call.
	m.itemsCursor = 2
	if _, load := m.loadPreview(previewMsg{itemID: "social-0"}); load != nil {
		t.Error("a stale preview shouldn't load anything")
	}
	// Narrow terminals have no pane.
	m.width = 90
	if _, c := m.schedulePreview(); c != nil {
		t.Error("no preview without the side pane")
	}
}

func TestPasteGoesIntoFilterOnly(t *testing.T) {
	m := NewModel()
	m.screen = screenItemList
	m.items = fakeItems("social", 3)
	m.applyItemFilter()

	// Not filtering: a paste of "d" mustn't act as the delete key.
	next, _ := m.Update(tea.PasteMsg{Content: "d"})
	if next.(Model).screen != screenItemList {
		t.Fatal("a paste outside a text box shouldn't do anything")
	}

	m.filterMode = true
	m.itemFilter.Focus()
	next, _ = m.Update(tea.PasteMsg{Content: "Site 01"})
	m = next.(Model)
	if m.itemFilter.Value() != "Site 01" || len(m.itemsFiltered) != 1 {
		t.Errorf("filter = %q, matches = %d", m.itemFilter.Value(), len(m.itemsFiltered))
	}
}

func TestLightBackgroundSwitchesTheme(t *testing.T) {
	defer applyTheme(true)
	m := NewModel()
	m.Update(tea.BackgroundColorMsg{Color: lipgloss.Color("#ffffff")})
	if themeIsDark {
		t.Error("a white background should switch to the light colours")
	}
}
