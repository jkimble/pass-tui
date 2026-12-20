package ui

import (
	"testing"

	"github.com/jkimble/pass-tui/internal/pass"
)

// Fake data only.
func TestVaultsShowFromCache(t *testing.T) {
	m := NewModel()
	m.setVaults([]pass.Vault{{Name: "Personal"}, {Name: "Social"}})

	next, cmd := homeOptions[0].setup(m) // "List Vaults"
	if next.screen != screenVaultList {
		t.Errorf("screen = %v, want the vault list straight away", next.screen)
	}
	if cmd == nil {
		t.Error("expected a background refresh")
	}
}

func TestVaultRefreshKeepsScreenAndCursor(t *testing.T) {
	m := NewModel()
	m.setVaults([]pass.Vault{{Name: "Personal"}, {Name: "Social"}, {Name: "Work"}})
	m.vaultsCursor = 1 // Social
	m.screen = screenItemList

	// The refresh finishes after the user has opened a vault, and a new
	// vault has appeared at the top.
	next, _ := m.Update(vaultsLoadedMsg{vaults: []pass.Vault{{Name: "Archive"}, {Name: "Personal"}, {Name: "Social"}, {Name: "Work"}}})
	m = next.(Model)

	if m.screen != screenItemList {
		t.Errorf("screen = %v; a background refresh shouldn't change screens", m.screen)
	}
	if m.vaults[m.vaultsCursor].Name != "Social" {
		t.Errorf("cursor on %q, want Social", m.vaults[m.vaultsCursor].Name)
	}
}
