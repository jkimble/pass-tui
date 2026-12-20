package ui

// The details screen for one item, and confirming its move to the trash.

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jkimble/pass-tui/internal/pass"
)

func (m Model) viewItemDetail() string {
	it, ok := m.selectedItem()
	if !ok {
		return DimStyle.Render("No item selected.")
	}
	var b strings.Builder
	b.WriteString(TitleStyle.Render(it.Content.Title) + "\n\n")
	b.WriteString(itemFields(it, m.revealDetail, m.totpRow(), 0))
	help := "r reveal • c/u copy • o url • t/y TOTP • e edit • d delete • esc back • ? help"
	if it.Content.Content.Login == nil {
		help = "r reveal • c copy • d delete • esc back • ? help"
	}
	b.WriteString("\n" + HelpStyle.Render(help))
	return b.String()
}

// itemFields draws an item's details as label/value rows. totp is what to
// show on the TOTP row. If maxW is above 0, values are cut to fit that width.
func itemFields(it pass.Item, reveal bool, totp string, maxW int) string {
	rows := [][2]string{}
	rows = append(rows, [2]string{"Type", it.Type})
	if l := it.Content.Content.Login; l != nil {
		if l.Email != "" {
			rows = append(rows, [2]string{"Email", l.Email})
		}
		if l.Username != "" {
			rows = append(rows, [2]string{"Username", l.Username})
		}
		if l.Password != "" {
			pw := "••••••••"
			if reveal {
				pw = l.Password
			}
			rows = append(rows, [2]string{"Password", pw})
		}
		for i, u := range l.URLs {
			label := "URL"
			if i > 0 {
				label = ""
			}
			rows = append(rows, [2]string{label, u})
		}
		if l.TotpURI != "" {
			rows = append(rows, [2]string{"TOTP", totp})
		}
	}
	// Other item types, and custom fields on any item.
	fields := append(append([]pass.Field{}, it.Content.Content.Fields...), it.Content.ExtraFields...)
	for _, f := range fields {
		v := f.Value
		if f.Secret && !reveal {
			v = "••••••••"
		}
		rows = append(rows, [2]string{f.Label, v})
	}
	if it.Content.Note != "" {
		rows = append(rows, [2]string{"Note", it.Content.Note})
	}

	labelW := 10
	for _, r := range rows {
		labelW = max(labelW, min(lipgloss.Width(r[0]), 24))
	}
	var b strings.Builder
	for _, r := range rows {
		label := LabelStyle.Render(fmt.Sprintf("%-*s", labelW, truncate(r[0], labelW)))
		// Values with several lines, like notes and keys, line up under
		// the first. The narrow details pane shows only the first line.
		lines := strings.Split(strings.TrimRight(r[1], "\n"), "\n")
		if maxW > 0 {
			first := lines[0]
			if len(lines) > 1 {
				first += " …"
			}
			lines = []string{truncate(first, maxW-labelW-2)}
		}
		for i, line := range lines {
			if i > 0 {
				label = strings.Repeat(" ", labelW)
			}
			b.WriteString(label + "  " + ValueStyle.Render(line) + "\n")
		}
	}
	return b.String()
}

// copySecretFor copies an item's main secret: a login's password, or the
// card number, Wi-Fi password, private key or other secret of other types.
func (m Model) copySecretFor(it pass.Item) (Model, tea.Cmd) {
	if l := it.Content.Content.Login; l != nil {
		if l.Password == "" {
			m.errMsg = "This item has no password"
			return m, nil
		}
		return m, copySecretCmd("Password", l.Password)
	}
	if f, ok := it.Content.Content.PrimarySecret(); ok {
		return m, copySecretCmd(f.Label, f.Value)
	}
	m.errMsg = "This item has nothing secret to copy"
	return m, nil
}

func (m Model) keyItemDetail(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.screen = screenItemList
	case "r":
		return m.toggleReveal()
	case "c":
		if it, ok := m.selectedItem(); ok {
			return m.copySecretFor(it)
		}
	case "u":
		if it, ok := m.selectedItem(); ok {
			if l := it.Content.Content.Login; l != nil {
				v := l.Email
				if v == "" {
					v = l.Username
				}
				if v != "" {
					return m, copyToClipboardCmd("Username", v)
				}
			}
		}
	case "t":
		if it, ok := m.selectedItem(); ok {
			if l := it.Content.Content.Login; l != nil && l.TotpURI != "" {
				return m.refreshTOTP(it)
			}
		}
	case "o":
		if it, ok := m.selectedItem(); ok {
			return m.openItemURL(it)
		}
	case "y":
		if it, ok := m.selectedItem(); ok && m.totpCode != "" {
			_ = it
			return m, copySecretCmd("TOTP code", m.totpCode)
		}
	case "e":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewEdit)
		}
	case "d":
		if it, ok := m.selectedItem(); ok {
			m.editingItem = it
			m.screen = screenItemDeleteConfirm
		}
	}
	return m, nil
}

func (m Model) viewItemDeleteConfirm() string {
	var b strings.Builder
	b.WriteString(ErrorStyle.Render("Move this item to trash?") + "\n\n")
	b.WriteString(LabelStyle.Render("Title: ") + ValueStyle.Render(m.editingItem.Content.Title) + "\n")
	b.WriteString(LabelStyle.Render("Vault: ") + ValueStyle.Render(m.currentVault.Name) + "\n\n")
	b.WriteString(HelpStyle.Render("y confirm • n / esc cancel"))
	return b.String()
}

func (m Model) keyItemDeleteConfirm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		m.screen = screenLoading
		m.loadingMsg = "Trashing item..."
		return m, trashItemCmd(m.editingItem, m.currentVault.Name)
	case "n", "esc", "q":
		m.screen = screenItemDetail
	}
	return m, nil
}
