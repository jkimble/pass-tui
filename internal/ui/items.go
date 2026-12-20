package ui

// The item list: filtering, sorting and opening a vault's items.

import (
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jkimble/pass-tui/internal/config"
	"github.com/jkimble/pass-tui/internal/pass"
)

func (m *Model) applyItemFilter() {
	q := strings.ToLower(strings.TrimSpace(m.itemFilter.Value()))
	m.itemsFiltered = m.itemsFiltered[:0]
	for i, it := range m.items {
		if q == "" || itemMatches(it, q) {
			m.itemsFiltered = append(m.itemsFiltered, i)
		}
	}
	sortItems(m.items, m.itemsFiltered, m.cfg.SortOrder())
	if m.itemsCursor >= len(m.itemsFiltered) {
		m.itemsCursor = 0
	}
}

// sortItems orders idx, a list of positions in items, by name or by last use.
// Ties, and items never used, fall back to name order.
func sortItems(items []pass.Item, idx []int, order string) {
	byName := func(a, b pass.Item) int {
		return strings.Compare(strings.ToLower(a.Content.Title), strings.ToLower(b.Content.Title))
	}
	slices.SortStableFunc(idx, func(i, j int) int {
		a, b := items[i], items[j]
		if order == config.SortRecent {
			ta, okA := parseTime(a.LastUseTime)
			tb, okB := parseTime(b.LastUseTime)
			switch {
			case okA && okB && !ta.Equal(tb):
				return tb.Compare(ta) // newest first
			case okA && !okB:
				return -1
			case okB && !okA:
				return 1
			}
		}
		return byName(a, b)
	})
}

// cycleSort switches the item list between name and last-used order, keeping
// the same item selected, and saves the choice.
func (m Model) cycleSort() (tea.Model, tea.Cmd) {
	prev, hadPrev := m.selectedItemOnList()
	if m.cfg.SortOrder() == config.SortName {
		m.cfg.Sort = config.SortRecent
	} else {
		m.cfg.Sort = config.SortName
	}
	m.applyItemFilter()
	if hadPrev {
		m.selectItem(prev.ItemID)
	}
	m.saveSettings()
	m.flashStyle = SuccessStyle
	m.flashMsg = "Sorted by " + sortLabel(m.cfg.SortOrder())
	return m, flashClearCmd(2 * time.Second)
}

func sortLabel(order string) string {
	if order == config.SortRecent {
		return "last used"
	}
	return "name"
}

func itemMatches(it pass.Item, q string) bool {
	t := strings.ToLower(it.Content.Title)
	if strings.Contains(t, q) {
		return true
	}
	if l := it.Content.Content.Login; l != nil {
		if strings.Contains(strings.ToLower(l.Username), q) ||
			strings.Contains(strings.ToLower(l.Email), q) ||
			strings.Contains(strings.ToLower(strings.Join(l.URLs, " ")), q) {
			return true
		}
	}
	if strings.Contains(strings.ToLower(it.Content.Note), q) {
		return true
	}
	return false
}

func (m Model) viewItemList() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render(m.currentVault.Name) + "\n")

	// Filter line.
	if m.filterMode || m.itemFilter.Value() != "" {
		b.WriteString(LabelStyle.Render("filter: ") + m.itemFilter.View() + "\n")
	}

	if len(m.items) == 0 {
		b.WriteString("\n" + WarnStyle.Render("⚠ This vault is empty.") + "\n")
		b.WriteString(HelpStyle.Render("n new • t trash • esc back"))
		return b.String()
	}

	// Column widths. On wide terminals the list shares the screen with a
	// details pane, so the "Last used" column is dropped.
	twoPane := m.twoPane()
	titleW := 36
	listW := 0
	if twoPane {
		listW = m.width * 11 / 20
		titleW = listW - 2 - 2 - 12 - 3
	} else if m.width > 100 {
		titleW = m.width / 2
	}

	var list strings.Builder
	header := "  " + pad("Title", titleW) + "  " + pad("Type", 12)
	if !twoPane {
		header += "  Last used"
	}
	list.WriteString(DimStyle.Render(" "+header) + "\n")

	start, end := m.visibleWindow(m.itemsCursor, len(m.itemsFiltered), m.itemListReserved())
	for visIdx := start; visIdx < end; visIdx++ {
		it := m.items[m.itemsFiltered[visIdx]]
		row := pad(truncate(it.Content.Title, titleW), titleW) + "  " + pad(truncate(it.Type, 12), 12)
		if !twoPane {
			row += "  " + formatTime(it.LastUseTime)
		}
		list.WriteString(m.menuLine(screenItemList, visIdx, row, visIdx == m.itemsCursor))
	}
	if twoPane {
		paneW := m.width - listW - 2
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(listW).Render(list.String()), "  ", m.previewPane(paneW)) + "\n")
	} else {
		b.WriteString(list.String())
	}

	help := "enter open • / filter • s sort • c/u copy • o url • n new • e edit • d delete • t trash • ? help"
	b.WriteString(HelpStyle.Render(help))
	return b.String()
}

func (m Model) selectedItem() (pass.Item, bool) {
	if m.screen == screenItemDetail || m.screen == screenItemList || m.screen == screenItemDeleteConfirm || m.screen == screenItemEdit {
		if len(m.itemsFiltered) == 0 || m.itemsCursor >= len(m.itemsFiltered) {
			return pass.Item{}, false
		}
		idx := m.itemsFiltered[m.itemsCursor]
		if idx >= len(m.items) {
			return pass.Item{}, false
		}
		return m.items[idx], true
	}
	return pass.Item{}, false
}

func (m Model) keyItemList(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// Filter input mode.
	if m.filterMode {
		switch msg.String() {
		case "esc":
			m.filterMode = false
			m.itemFilter.Blur()
			m.itemFilter.SetValue("")
			m.applyItemFilter()
			return m, nil
		case "enter":
			m.filterMode = false
			m.itemFilter.Blur()
			return m, nil
		}
		var cmd tea.Cmd
		m.itemFilter, cmd = m.itemFilter.Update(msg)
		m.applyItemFilter()
		return m, cmd
	}

	switch msg.String() {
	case "up", "k":
		if m.itemsCursor > 0 {
			m.itemsCursor--
		}
	case "down", "j":
		if m.itemsCursor < len(m.itemsFiltered)-1 {
			m.itemsCursor++
		}
	case "/":
		m.filterMode = true
		m.itemFilter.Focus()
		return m, textinput.Blink
	case "n":
		m.newItemCursor = 0
		m.screen = screenNewItemChoose
	case "t":
		return m.openTrash()
	case "e":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewEdit)
		}
	case "d":
		if it, ok := m.selectedItem(); ok {
			m.editingItem = it
			m.screen = screenItemDeleteConfirm
		}
	case "c":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewCopyPassword)
		}
	case "u":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewCopyUser)
		}
	case "o":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewOpenURL)
		}
	case "s":
		return m.cycleSort()
	case "enter":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewDetail)
		}
	case "esc", "q":
		m.screen = screenVaultList
	}
	return m, nil
}

// withDetails runs then on it, first fetching its details with
// `pass-cli item view` if they haven't been loaded yet.
func (m Model) withDetails(it pass.Item, then viewAction) (tea.Model, tea.Cmd) {
	if it.Loaded {
		return m.afterView(it, then)
	}
	if then == viewDetail || then == viewEdit {
		m.screen = screenLoading
		m.loadingMsg = "Loading " + it.Content.Title + "..."
	}
	return m, viewItemCmd(it, then)
}

// afterView carries out then once it's details are available.
func (m Model) afterView(it pass.Item, then viewAction) (tea.Model, tea.Cmd) {
	l := it.Content.Content.Login
	switch then {
	case viewDetail:
		m.screen = screenItemDetail
		m.revealDetail = false
		m.totpCode = ""
		return m.startTOTP(it, true)
	case viewEdit:
		if l == nil {
			m.screen = screenItemList
			m.errMsg = "Only logins can be edited"
			return m, nil
		}
		m.editingItem = it
		m.form = newLoginForm(it, true)
		m.screen = screenItemEdit
		return m, m.form.Focus()
	case viewCopyPassword:
		return m.copySecretFor(it)
	case viewCopyUser:
		v := ""
		if l != nil {
			v = l.Email
			if v == "" {
				v = l.Username
			}
		}
		if v == "" {
			m.errMsg = "This item has no username or email"
			return m, nil
		}
		return m, copyToClipboardCmd("Username", v)
	case viewOpenURL:
		return m.openItemURL(it)
	}
	return m, nil
}

// selectItem moves the item-list cursor to the item with the given ID, if
// it's among the visible items. It reports whether it was found.
func (m *Model) selectItem(itemID string) bool {
	for visIdx, idx := range m.itemsFiltered {
		if m.items[idx].ItemID == itemID {
			m.itemsCursor = visIdx
			return true
		}
	}
	return false
}

// selectedItemOnList returns the item under the list cursor, whatever screen
// is showing.
func (m Model) selectedItemOnList() (pass.Item, bool) {
	if m.itemsCursor >= len(m.itemsFiltered) {
		return pass.Item{}, false
	}
	return m.items[m.itemsFiltered[m.itemsCursor]], true
}

// itemListReserved is how many screen lines the item list's header, footer
// and other text take up, leaving the rest for rows.
func (m Model) itemListReserved() int {
	if m.filterMode || m.itemFilter.Value() != "" {
		return 11
	}
	return 10
}
