package ui

import (
	"strings"
)

type keyHelp struct{ key, desc string }

// screenKeys lists every key that works on a screen, for the ? help screen.
func (m Model) screenKeys() (title string, keys []keyHelp) {
	nav := []keyHelp{{"↑ ↓ (or k j)", "Move"}, {"enter", "Select"}}
	switch m.screen {
	case screenHome:
		return "Home", append(nav, keyHelp{"q", "Quit"})
	case screenVaultList:
		return "Vaults", append(nav, keyHelp{"esc", "Back to Home"})
	case screenItemList:
		return "Items in a vault", append(nav,
			keyHelp{"/", "Filter the items"},
			keyHelp{"c", "Copy the password (clears after 30s)"},
			keyHelp{"u", "Copy the username or email"},
			keyHelp{"n", "Create a login"},
			keyHelp{"e", "Edit the selected login"},
			keyHelp{"d", "Move the selected item to the trash"},
			keyHelp{"esc", "Back to Vaults"},
		)
	case screenItemDetail:
		return "Item details", []keyHelp{
			{"r", "Show or hide the password (hides after 15s)"},
			{"c", "Copy the password (clears after 30s)"},
			{"u", "Copy the username or email"},
			{"t", "Refresh the TOTP code"},
			{"y", "Copy the TOTP code (clears after 30s)"},
			{"e", "Edit this login"},
			{"d", "Move this item to the trash"},
			{"esc", "Back to the list"},
		}
	case screenGenerateChoose:
		return "Generate a password", append(nav, keyHelp{"esc", "Back to Home"})
	case screenGenerateResult:
		return "Generated password", []keyHelp{
			{"c", "Copy it (clears after 30s)"},
			{"r", "Generate another"},
			{"esc", "Back to Home"},
		}
	case screenSettings:
		return "Settings", append(nav, keyHelp{"esc", "Back to Home"})
	case screenUserInfo:
		return "User info", []keyHelp{{"esc", "Back to Home"}}
	}
	return "Keys", nav
}

// helpAvailable is false on screens where ? would be typed into a text box.
func (m Model) helpAvailable() bool {
	if m.filterMode {
		return false
	}
	switch m.screen {
	case screenSearch, screenItemCreate, screenItemEdit,
		screenGenerateRandom, screenGeneratePassphrase,
		screenLoading, screenMousePrompt:
		return false
	}
	return true
}

func (m Model) viewHelp() string {
	title, keys := m.screenKeys()
	everywhere := []keyHelp{{"?", "Show or hide this help"}, {"ctrl+c", "Quit from anywhere"}}
	if m.mouseOn {
		everywhere = append(everywhere,
			keyHelp{"click", "Select a row, click again to open it"},
			keyHelp{"wheel", "Move up and down"},
		)
	}

	keyW := 0
	for _, k := range append(keys, everywhere...) {
		if w := len([]rune(k.key)); w > keyW {
			keyW = w
		}
	}
	section := func(b *strings.Builder, name string, ks []keyHelp) {
		b.WriteString(TitleStyle.Render(name) + "\n")
		for _, k := range ks {
			b.WriteString("  " + StrongStyle.Render(pad(k.key, keyW)) + "  " + ValueStyle.Render(k.desc) + "\n")
		}
	}

	var b strings.Builder
	section(&b, title, keys)
	section(&b, "Everywhere", everywhere)
	b.WriteString(HelpStyle.Render("press any key to close"))
	return b.String()
}
