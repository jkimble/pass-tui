package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/config"
	"github.com/jkimble/pass-tui/internal/pass"
)

// The trash view lists a vault's trashed items and can restore them. It
// never deletes anything for good: emptying the trash is left to the
// Proton Pass app.

type trashLoadedMsg struct {
	vault string
	items []pass.Item
	err   error
}

type itemRestoredMsg struct {
	title string
	err   error
}

func loadTrashCmd(vault string) tea.Cmd {
	return func() tea.Msg {
		items, err := pass.FetchTrashedItems(vault)
		return trashLoadedMsg{vault: vault, items: items, err: err}
	}
}

func restoreItemCmd(it pass.Item) tea.Cmd {
	return func() tea.Msg {
		return itemRestoredMsg{title: it.Content.Title, err: pass.UntrashItem(it.ShareID, it.ItemID)}
	}
}

// openTrash shows the current vault's trash.
func (m Model) openTrash() (tea.Model, tea.Cmd) {
	m.screen = screenLoading
	m.loadingMsg = "Loading the trash..."
	m.trashRestored = false
	return m, loadTrashCmd(m.currentVault.Name)
}

func (m Model) onTrashLoaded(msg trashLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.vault != m.currentVault.Name {
		return m, nil // the user moved on to another vault
	}
	if msg.err != nil {
		m.errMsg = "Couldn't load the trash: " + msg.err.Error()
		m.screen = screenItemList
		return m, nil
	}
	m.trashItems = sortedByName(msg.items)
	if m.trashCursor >= len(m.trashItems) {
		m.trashCursor = max(0, len(m.trashItems)-1)
	}
	m.screen = screenTrash
	return m, nil
}

// sortedByName returns items in A to Z order.
func sortedByName(items []pass.Item) []pass.Item {
	idx := make([]int, len(items))
	for i := range idx {
		idx[i] = i
	}
	sortItems(items, idx, config.SortName)
	out := make([]pass.Item, len(idx))
	for i, j := range idx {
		out[i] = items[j]
	}
	return out
}

func (m Model) onItemRestored(msg itemRestoredMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.errMsg = "Restore failed: " + msg.err.Error()
		m.screen = screenTrash
		return m, nil
	}
	m.trashRestored = true
	m.searchLoaded = false // search reloads next time it opens
	m.flashStyle = SuccessStyle
	m.flashMsg = "Restored " + msg.title
	return m, tea.Batch(flashClearCmd(2*time.Second), loadTrashCmd(m.currentVault.Name))
}

func (m Model) viewTrash() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Trash in "+m.currentVault.Name) + "\n")
	if len(m.trashItems) == 0 {
		b.WriteString("\n" + DimStyle.Render("The trash is empty.") + "\n")
		b.WriteString(HelpStyle.Render("esc back • ? help"))
		return b.String()
	}
	titleW := 40
	if m.width > 100 {
		titleW = m.width / 2
	}
	b.WriteString(DimStyle.Render(fmt.Sprintf("   %s  %s", pad("Title", titleW), "Type")) + "\n")
	start, end := m.visibleWindow(m.trashCursor, len(m.trashItems), 10)
	for i := start; i < end; i++ {
		it := m.trashItems[i]
		row := pad(truncate(it.Content.Title, titleW), titleW) + "  " + truncate(it.Type, 12)
		b.WriteString(m.menuLine(screenTrash, i, row, i == m.trashCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ • r restore • esc back • ? help"))
	return b.String()
}

func (m Model) keyTrash(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.trashCursor > 0 {
			m.trashCursor--
		}
	case "down", "j":
		if m.trashCursor < len(m.trashItems)-1 {
			m.trashCursor++
		}
	case "r":
		if m.trashCursor < len(m.trashItems) {
			it := m.trashItems[m.trashCursor]
			m.screen = screenLoading
			m.loadingMsg = "Restoring " + it.Content.Title + "..."
			return m, restoreItemCmd(it)
		}
	case "esc", "q":
		if m.trashRestored {
			// Restored items belong in the list again.
			m.screen = screenLoading
			m.loadingMsg = "Refreshing items..."
			return m, loadItemsCmd(m.currentVault)
		}
		m.screen = screenItemList
	}
	return m, nil
}
