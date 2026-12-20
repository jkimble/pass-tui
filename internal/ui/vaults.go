package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/pass"
)

func (m Model) viewVaultList() string {
	if len(m.vaults) == 0 {
		return DimStyle.Render("No vaults found.") + "\n" + HelpStyle.Render("esc back to home")
	}
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Select a vault") + "\n\n")
	for i, v := range m.vaults {
		line := v.Name
		if v.Count > 0 {
			line += DimStyle.Render(fmt.Sprintf("  (%d)", v.Count))
		}
		b.WriteString(m.menuLine(screenVaultList, i, line, i == m.vaultsCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ • enter open • esc home • ? help"))
	return b.String()
}

func (m Model) keyVaultList(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.vaultsCursor > 0 {
			m.vaultsCursor--
		}
	case "down", "j":
		if m.vaultsCursor < len(m.vaults)-1 {
			m.vaultsCursor++
		}
	case "esc", "q":
		m.screen = screenHome
	case "enter":
		if len(m.vaults) == 0 {
			return m, nil
		}
		v := m.vaults[m.vaultsCursor]
		m.currentVault = v
		m.screen = screenLoading
		m.loadingMsg = "Loading items from " + v.Name + "..."
		return m, loadItemsCmd(v)
	}
	return m, nil
}

// setVaults stores a freshly loaded vault list, keeping the cursor on the
// same vault if it's still there.
func (m *Model) setVaults(vaults []pass.Vault) {
	selected := ""
	if m.vaultsCursor < len(m.vaults) {
		selected = m.vaults[m.vaultsCursor].Name
	}
	m.vaults = vaults
	m.vaultsCursor = 0
	for i, v := range vaults {
		if v.Name == selected {
			m.vaultsCursor = i
			break
		}
	}
}
