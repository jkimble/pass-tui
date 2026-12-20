package ui

import (
	"fmt"
	"testing"

	"github.com/jkimble/pass-tui/internal/pass"
)

// Fake data only.
func fakeItems(vault string, n int) []pass.Item {
	var items []pass.Item
	for i := 0; i < n; i++ {
		it := pass.Item{ItemID: fmt.Sprintf("%s-%d", vault, i), Title: fmt.Sprintf("Site %02d", i), Type: "Login"}
		it.Content.Title = it.Title
		items = append(items, it)
	}
	return items
}

func TestOpenSearchHitSelectsItem(t *testing.T) {
	m := NewModel()
	m.height = 20
	m.searchAll = map[string][]pass.Item{"Social": fakeItems("social", 40), "Work": fakeItems("work", 3)}
	m.searchVaults = []pass.Vault{{Name: "Social", VaultID: "v-social"}, {Name: "Work", VaultID: "v-work"}}
	m.itemFilter.SetValue("leftover filter from another vault")

	target := m.searchAll["Social"][33]
	target.Loaded = true // skip the pass-cli item view call
	m.searchAll["Social"][33] = target

	next, _ := m.openSearchHit(searchHit{VaultName: "Social", Item: target})
	m = next.(Model)

	if m.screen != screenItemDetail {
		t.Fatalf("screen = %v, want item details", m.screen)
	}
	if m.currentVault.VaultID != "v-social" {
		t.Errorf("current vault = %+v, want the full Social vault", m.currentVault)
	}
	if m.itemFilter.Value() != "" {
		t.Error("the old filter should be cleared")
	}
	it, ok := m.selectedItemOnList()
	if !ok || it.ItemID != "social-33" {
		t.Fatalf("selected = %q, want social-33", it.ItemID)
	}

	// esc goes back to the list, which must scroll to show the item.
	m.screen = screenItemList
	start, end := m.visibleWindow(m.itemsCursor, len(m.itemsFiltered), 10)
	if m.itemsCursor < start || m.itemsCursor >= end {
		t.Errorf("cursor %d isn't in the visible rows %d-%d", m.itemsCursor, start, end)
	}
}

func TestVisibleWindow(t *testing.T) {
	m := NewModel()
	m.height = 20
	if s, e := m.visibleWindow(0, 100, 10); s != 0 || e != 10 {
		t.Errorf("top: got %d-%d", s, e)
	}
	if s, e := m.visibleWindow(50, 100, 10); s != 41 || e != 51 {
		t.Errorf("middle: got %d-%d", s, e)
	}
	if s, e := m.visibleWindow(2, 3, 10); s != 0 || e != 3 {
		t.Errorf("short list: got %d-%d", s, e)
	}
}
