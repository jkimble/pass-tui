package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	// twoPaneMinWidth is the terminal width at which the item list gets a
	// details pane beside it.
	twoPaneMinWidth = 110

	// previewDelay is how long the cursor has to rest on an item before its
	// details are loaded, so scrolling past items doesn't run pass-cli for
	// each one.
	previewDelay = 250 * time.Millisecond
)

// previewMsg fires previewDelay after the selection changed.
type previewMsg struct {
	itemID string
}

// twoPane reports whether the item list is shown beside a details pane.
func (m Model) twoPane() bool {
	return m.screen == screenItemList && m.width >= twoPaneMinWidth
}

// schedulePreview starts the timer to load the selected item's details for
// the pane, once per selection.
func (m Model) schedulePreview() (Model, tea.Cmd) {
	if !m.twoPane() {
		return m, nil
	}
	it, ok := m.selectedItemOnList()
	if !ok || it.Loaded || it.ItemID == m.previewID {
		return m, nil
	}
	m.previewID = it.ItemID
	m.previewErr = ""
	id := it.ItemID
	return m, tea.Tick(previewDelay, func(time.Time) tea.Msg { return previewMsg{itemID: id} })
}

// loadPreview loads the details if the cursor is still on the same item.
func (m Model) loadPreview(msg previewMsg) (tea.Model, tea.Cmd) {
	if !m.twoPane() {
		return m, nil
	}
	it, ok := m.selectedItemOnList()
	if !ok || it.ItemID != msg.itemID || it.Loaded {
		return m, nil
	}
	return m, viewItemCmd(it, viewPreview)
}

// previewPane draws the selected item's details for the right-hand pane.
// The password stays hidden and the TOTP code isn't fetched here; open the
// item for those.
func (m Model) previewPane(width int) string {
	box := SubtleBoxStyle.Width(width - 2) // the border takes 2 columns
	inner := width - 4                     // border and padding

	it, ok := m.selectedItemOnList()
	if !ok {
		return box.Render(DimStyle.Render("No item selected"))
	}
	var b strings.Builder
	b.WriteString(StrongStyle.Render(truncate(it.Content.Title, inner)) + "\n\n")
	switch {
	case it.Loaded:
		b.WriteString(itemFields(it, false, DimStyle.Render("press enter to see the code"), inner))
		b.WriteString("\n" + DimStyle.Render("enter to open, reveal and copy"))
	case m.previewErr != "" && m.previewID == it.ItemID:
		b.WriteString(ErrorStyle.UnsetMarginTop().Render(truncate("✖ "+m.previewErr, inner)))
	default:
		b.WriteString(m.spinner.View() + " Loading details...")
	}
	return box.Render(strings.TrimRight(b.String(), "\n"))
}
