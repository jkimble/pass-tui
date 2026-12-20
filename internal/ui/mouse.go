package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

// bubblezone tags clickable rows as they're drawn, so a click can be matched
// to a row wherever it ended up on screen.
func init() {
	zone.NewGlobal()
}

// rowID names a clickable row: which screen, and which row on it.
func rowID(s screen, i int) string {
	return fmt.Sprintf("row-%d-%d", s, i)
}

// markRow tags a rendered row so it can be clicked.
func markRow(s screen, i int, rendered string) string {
	return zone.Mark(rowID(s, i), rendered)
}

// menuLine draws one option of a simple menu, highlighted when selected,
// and clickable.
func (m Model) menuLine(s screen, i int, label string, selected bool) string {
	if selected {
		return markRow(s, i, SelectedItemStyle.Render("› "+label)) + "\n"
	}
	return markRow(s, i, ItemStyle.Render("  "+label)) + "\n"
}

// listCursor returns the cursor for the current screen's list, and the
// range of rows [start, end) that are on screen. ok is false on screens
// without a clickable list.
func (m *Model) listCursor() (cursor *int, start, end int, ok bool) {
	switch m.screen {
	case screenMousePrompt:
		return &m.promptCursor, 0, len(mousePromptOptions), true
	case screenLoginPrompt:
		return &m.homeCursor, 0, len(loginPromptOptions), true
	case screenHome:
		return &m.homeCursor, 0, len(homeOptions), true
	case screenSettings:
		return &m.settingsCursor, 0, len(m.settingsOptions()), true
	case screenVaultList:
		return &m.vaultsCursor, 0, len(m.vaults), true
	case screenItemList:
		s, e := m.visibleWindow(m.itemsCursor, len(m.itemsFiltered), m.itemListReserved())
		return &m.itemsCursor, s, e, true
	case screenSearch:
		s, e := m.visibleWindow(m.searchCursor, len(m.searchResults), 12)
		return &m.searchCursor, s, e, true
	case screenGenerateChoose:
		return &m.genChooseCursor, 0, len(generateOptions), true
	case screenLogoutConfirm:
		return &m.logoutCursor, 0, len(logoutOptions), true
	case screenNewItemChoose:
		return &m.newItemCursor, 0, len(newItemOptions), true
	case screenTrash:
		s, e := m.visibleWindow(m.trashCursor, len(m.trashItems), 10)
		return &m.trashCursor, s, e, true
	}
	return nil, 0, 0, false
}

// handleMouse turns mouse input into the same actions as the keyboard:
// the wheel moves up and down, a click selects a row, and clicking the
// row that's already selected opens it, like pressing enter.
func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if !m.mouseOn {
		return m, nil
	}
	if m.showHelp {
		if _, ok := msg.(tea.MouseClickMsg); ok {
			m.showHelp = false
		}
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			return m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
		case tea.MouseWheelDown:
			return m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		}
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		cursor, start, end, ok := m.listCursor()
		if !ok {
			return m, nil
		}
		for i := start; i < end; i++ {
			if !zone.Get(rowID(m.screen, i)).InBounds(msg) {
				continue
			}
			if *cursor == i {
				return m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			*cursor = i
			return m, nil
		}
	}
	return m, nil
}
