package ui

// Screens reached from Home that need little state: the login prompt, the
// Home menu itself, user info and logging out.

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m Model) viewLoading() string {
	return "\n  " + m.spinner.View() + " " + m.loadingMsg + "\n"
}

var loginPromptOptions = []string{"Log In", "Exit"}

func (m Model) viewLoginPrompt() string {
	var b strings.Builder
	b.WriteString(WarnStyle.Render("⚠ You are not logged in to Proton Pass CLI.") + "\n\n")
	for i, opt := range loginPromptOptions {
		b.WriteString(m.menuLine(screenLoginPrompt, i, opt, i == m.homeCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ select • enter confirm • q quit"))
	return b.String()
}

func (m Model) keyLoginPrompt(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.homeCursor > 0 {
			m.homeCursor--
		}
	case "down", "j":
		if m.homeCursor < len(loginPromptOptions)-1 {
			m.homeCursor++
		}
	case "q", "esc":
		return m, tea.Quit
	case "enter":
		switch loginPromptOptions[m.homeCursor] {
		case "Log In":
			return m, tea.ExecProcess(execLogin(), func(err error) tea.Msg {
				return loginFinishedMsg{err: err}
			})
		case "Exit":
			return m, tea.Quit
		}
	}
	return m, nil
}

var homeOptions = []struct {
	label  string
	screen screen
	setup  func(Model) (Model, tea.Cmd)
}{
	{label: "List Vaults", screen: screenLoading, setup: func(m Model) (Model, tea.Cmd) {
		if len(m.vaults) > 0 {
			// Show the vaults we already have right away, and refresh them
			// in the background.
			m.screen = screenVaultList
			return m, loadVaultsCmd()
		}
		m.screen = screenLoading
		m.loadingMsg = "Loading vaults..."
		return m, loadVaultsCmd()
	}},
	{label: "Search", screen: screenSearch, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenSearch
		m.searchInput.Focus()
		var cmds []tea.Cmd
		if !m.searchLoaded {
			m.loadingMsg = "Loading items..."
			cmds = append(cmds, loadAllItemsCmd())
		}
		return m, tea.Batch(cmds...)
	}},
	{label: "Generate Password", screen: screenGenerateChoose, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenGenerateChoose
		m.genChooseCursor = 0
		return m, nil
	}},
	{label: "Show User Info", screen: screenLoading, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenLoading
		m.loadingMsg = "Loading user info..."
		return m, loadUserInfoCmd()
	}},
	{label: "Settings", screen: screenSettings, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenSettings
		m.settingsCursor = 0
		return m, nil
	}},
	{label: "Log Out", screen: screenLogoutConfirm, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenLogoutConfirm
		m.logoutCursor = 1
		return m, nil
	}},
	{label: "Exit", screen: screenHome, setup: func(m Model) (Model, tea.Cmd) {
		return m, tea.Quit
	}},
}

func (m Model) viewHome() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("What would you like to do?") + "\n\n")
	for i, opt := range homeOptions {
		b.WriteString(m.menuLine(screenHome, i, opt.label, i == m.homeCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ navigate • enter select • q quit • ? help"))
	return b.String()
}

func (m Model) keyHome(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.homeCursor > 0 {
			m.homeCursor--
		}
	case "down", "j":
		if m.homeCursor < len(homeOptions)-1 {
			m.homeCursor++
		}
	case "q":
		return m, tea.Quit
	case "enter":
		opt := homeOptions[m.homeCursor]
		return opt.setup(m)
	}
	return m, nil
}

func (m Model) viewUserInfo() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Proton Pass User Info") + "\n\n")
	if len(m.userInfo) == 0 {
		b.WriteString(DimStyle.Render("(no information)") + "\n")
	} else {
		keys := make([]string, 0, len(m.userInfo))
		for k := range m.userInfo {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		labelW := 4
		for _, k := range keys {
			if len(k) > labelW {
				labelW = len(k)
			}
		}
		for _, k := range keys {
			v := m.userInfo[k]
			b.WriteString(LabelStyle.Render(fmt.Sprintf("%-*s", labelW, k)) + "  " + ValueStyle.Render(formatValue(v)) + "\n")
		}
	}
	b.WriteString("\n" + HelpStyle.Render("esc back • ? help"))
	return b.String()
}

func formatValue(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%v", t)
	case bool:
		if t {
			return "yes"
		}
		return "no"
	case nil:
		return "—"
	default:
		return fmt.Sprintf("%v", t)
	}
}

func (m Model) keyUserInfo(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "enter":
		m.screen = screenHome
	}
	return m, nil
}

var logoutOptions = []string{"Yes, log out", "Cancel"}

func (m Model) viewLogoutConfirm() string {
	var b strings.Builder
	b.WriteString(WarnStyle.Render("Log out of Proton Pass CLI?") + "\n\n")
	for i, opt := range logoutOptions {
		b.WriteString(m.menuLine(screenLogoutConfirm, i, opt, i == m.logoutCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ • enter • esc cancel"))
	return b.String()
}

func (m Model) keyLogoutConfirm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.logoutCursor > 0 {
			m.logoutCursor--
		}
	case "down", "j":
		if m.logoutCursor < len(logoutOptions)-1 {
			m.logoutCursor++
		}
	case "esc", "n", "q":
		m.screen = screenHome
	case "enter":
		if logoutOptions[m.logoutCursor] == "Yes, log out" {
			m.screen = screenLoading
			m.loadingMsg = "Logging out..."
			return m, logoutCmd()
		}
		m.screen = screenHome
	}
	return m, nil
}
