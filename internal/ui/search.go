package ui

// Search across every vault.

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/pass"
)

type searchHit struct {
	VaultName string
	Item      pass.Item
}

func (m *Model) refreshSearch() {
	q := strings.ToLower(strings.TrimSpace(m.searchInput.Value()))
	m.searchResults = m.searchResults[:0]
	for vname, items := range m.searchAll {
		for _, it := range items {
			if q == "" || itemMatches(it, q) {
				m.searchResults = append(m.searchResults, searchHit{VaultName: vname, Item: it})
			}
		}
	}
	sort.Slice(m.searchResults, func(i, j int) bool {
		if m.searchResults[i].VaultName != m.searchResults[j].VaultName {
			return m.searchResults[i].VaultName < m.searchResults[j].VaultName
		}
		return m.searchResults[i].Item.Content.Title < m.searchResults[j].Item.Content.Title
	})
	if m.searchCursor >= len(m.searchResults) {
		m.searchCursor = 0
	}
}

func (m Model) viewSearch() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Search across all vaults") + "\n")
	b.WriteString(m.searchInput.View() + "\n\n")
	if !m.searchLoaded {
		b.WriteString("  " + m.spinner.View() + " Loading items...\n")
		return b.String()
	}
	if m.searchErr != "" {
		b.WriteString(ErrorStyle.Render("✖ Couldn't load your vaults: "+m.searchErr) + "\n")
		b.WriteString(HelpStyle.Render("esc home"))
		return b.String()
	}
	if len(m.searchFailed) > 0 {
		b.WriteString(WarnStyle.Render("⚠ Couldn't load, so not searched: "+strings.Join(m.searchFailed, ", ")) + "\n\n")
	}
	if len(m.searchResults) == 0 {
		b.WriteString(DimStyle.Render("  (no matches)") + "\n")
	} else {
		start, end := m.visibleWindow(m.searchCursor, len(m.searchResults), 12)
		vaultW, titleW := 20, 36
		if m.width > 100 {
			titleW = m.width / 2
		}
		header := "  " + pad("Vault", vaultW) + "  " + pad("Title", titleW) + "  Type"
		b.WriteString(DimStyle.Render(" "+header) + "\n")
		for i := start; i < end; i++ {
			hit := m.searchResults[i]
			line := pad(truncate(hit.VaultName, vaultW), vaultW) + "  " +
				pad(truncate(hit.Item.Content.Title, titleW), titleW) + "  " +
				truncate(hit.Item.Type, 12)
			b.WriteString(m.menuLine(screenSearch, i, line, i == m.searchCursor))
		}
		b.WriteString(DimStyle.Render(fmt.Sprintf("\n  %d match(es)", len(m.searchResults))) + "\n")
	}
	b.WriteString(HelpStyle.Render("type to filter • ↑/↓ • enter open • c copy password • esc home"))
	return b.String()
}

// openSearchHit shows a search result in its vault: the vault's item list
// (already loaded by search) with the item selected, then the item's details.
// esc from the details goes back to that list.
func (m Model) openSearchHit(hit searchHit) (tea.Model, tea.Cmd) {
	m.searchInput.Blur()
	m.currentVault = pass.Vault{Name: hit.VaultName}
	for _, v := range m.searchVaults {
		if v.Name == hit.VaultName {
			m.currentVault = v
			break
		}
	}
	m.items = m.searchAll[hit.VaultName]
	m.filterMode = false
	m.itemFilter.Blur()
	m.itemFilter.SetValue("")
	m.applyItemFilter()
	m.selectItem(hit.Item.ItemID)
	if it, ok := m.selectedItemOnList(); ok {
		return m.withDetails(it, viewDetail)
	}
	m.screen = screenItemList
	return m, nil
}

func (m Model) keySearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenHome
		m.searchInput.Blur()
		return m, nil
	case "up":
		if m.searchCursor > 0 {
			m.searchCursor--
		}
		return m, nil
	case "down":
		if m.searchCursor < len(m.searchResults)-1 {
			m.searchCursor++
		}
		return m, nil
	case "enter":
		if m.searchCursor < len(m.searchResults) {
			return m.openSearchHit(m.searchResults[m.searchCursor])
		}
		return m, nil
	case "c":
		if m.searchCursor < len(m.searchResults) {
			return m.withDetails(m.searchResults[m.searchCursor].Item, viewCopyPassword)
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	m.refreshSearch()
	return m, cmd
}
