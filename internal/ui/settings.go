package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/config"
)

// WithConfig gives the TUI its saved settings and a way to save changes.
// If the mouse question hasn't been answered yet, the TUI asks it first.
func WithConfig(c config.Config, save func(config.Config) error) Option {
	return func(m *Model) {
		m.cfg = c
		m.saveConfig = save
		m.mouseOn = c.Mouse != nil && *c.Mouse
		if c.Mouse == nil {
			m.screen = screenMousePrompt
		}
	}
}

// ----- First-run mouse question -----

var mousePromptOptions = []string{"Yes, turn on mouse support", "No, keyboard only"}

func (m Model) viewMousePrompt() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Turn on mouse support?") + "\n\n")
	b.WriteString(ValueStyle.Render("Click a row to select it, click it again to open it, and scroll with the wheel.") + "\n")
	b.WriteString(DimStyle.Render("While it's on, hold Option (or Shift in some terminals) to select text.") + "\n")
	b.WriteString(DimStyle.Render("You can change this any time in Settings.") + "\n\n")
	for i, opt := range mousePromptOptions {
		b.WriteString(m.menuLine(screenMousePrompt, i, opt, i == m.promptCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ select • enter confirm"))
	return b.String()
}

func (m Model) keyMousePrompt(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.promptCursor > 0 {
			m.promptCursor--
		}
	case "down", "j":
		if m.promptCursor < len(mousePromptOptions)-1 {
			m.promptCursor++
		}
	case "y":
		return m.answerMousePrompt(true)
	case "n":
		return m.answerMousePrompt(false)
	case "enter":
		return m.answerMousePrompt(m.promptCursor == 0)
	}
	return m, nil
}

// answerMousePrompt saves the answer, then carries on to where the TUI was
// heading: the login check may have finished while the question was showing.
func (m Model) answerMousePrompt(on bool) (tea.Model, tea.Cmd) {
	m, cmd := m.setMouse(on)
	if m.pendingLogin == nil {
		m.screen = screenLoading
		return m, cmd
	}
	login := *m.pendingLogin
	m.pendingLogin = nil
	m.screen = screenLoading
	next, loginCmd := m.Update(login)
	return next, tea.Batch(cmd, loginCmd)
}

// setMouse turns mouse support on or off and saves the choice. View picks
// up the change, so the terminal switches straight away.
func (m Model) setMouse(on bool) (Model, tea.Cmd) {
	m.mouseOn = on
	m.cfg.Mouse = &on
	if m.saveConfig != nil {
		if err := m.saveConfig(m.cfg); err != nil {
			m.errMsg = "Couldn't save settings: " + err.Error()
		}
	}
	return m, nil
}

// ----- Settings -----

func (m Model) settingsOptions() []string {
	mouse := "Mouse support: off"
	if m.mouseOn {
		mouse = "Mouse support: on"
	}
	return []string{mouse, "Back"}
}

func (m Model) viewSettings() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Settings") + "\n\n")
	for i, opt := range m.settingsOptions() {
		b.WriteString(m.menuLine(screenSettings, i, opt, i == m.settingsCursor))
	}
	if path, err := config.Path(); err == nil {
		b.WriteString("\n" + DimStyle.Render("Saved in "+path) + "\n")
	}
	b.WriteString(HelpStyle.Render("↑/↓ select • enter change • esc home • ? help"))
	return b.String()
}

func (m Model) keySettings(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.settingsCursor > 0 {
			m.settingsCursor--
		}
	case "down", "j":
		if m.settingsCursor < len(m.settingsOptions())-1 {
			m.settingsCursor++
		}
	case "esc", "q":
		m.screen = screenHome
	case "enter", "space":
		if m.settingsCursor == 0 {
			next, cmd := m.setMouse(!m.mouseOn)
			if next.errMsg == "" {
				next.flashStyle = SuccessStyle
				next.flashMsg = "Saved"
				return next, tea.Batch(cmd, flashClearCmd(2*time.Second))
			}
			return next, cmd
		}
		m.screen = screenHome
	}
	return m, nil
}
