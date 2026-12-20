package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/jkimble/pass-tui/internal/pass"
)

type loginForm struct {
	fields   []textinput.Model
	cursor   int
	labels   []string
	original []string // values the form opened with
	// "Title", "Username", "Email", "Password", "URL"
}

func newLoginForm(it pass.Item) loginForm {
	labels := []string{"Title", "Username", "Email", "Password", "URL"}
	fields := make([]textinput.Model, len(labels))
	for i, label := range labels {
		ti := textinput.New()
		ti.Placeholder = label
		ti.CharLimit = 256
		ti.Width = 48
		if label == "Password" {
			ti.EchoMode = textinput.EchoPassword
			ti.EchoCharacter = '•'
		}
		fields[i] = ti
	}
	if it.Content.Title != "" {
		fields[0].SetValue(it.Content.Title)
	}
	if l := it.Content.Content.Login; l != nil {
		fields[1].SetValue(l.Username)
		fields[2].SetValue(l.Email)
		fields[3].SetValue(l.Password)
		fields[4].SetValue(l.URL())
	}
	original := make([]string, len(fields))
	for i := range fields {
		original[i] = fields[i].Value()
	}
	return loginForm{fields: fields, labels: labels, original: original}
}

// changed returns the fields whose value differs from what the form opened
// with, keyed by pass-cli field name. Blank fields are never sent, so a field
// the form couldn't prefill can't be wiped by saving.
func (f loginForm) changed() map[string]string {
	names := []string{"title", "username", "email", "password", "url"}
	out := map[string]string{}
	for i, name := range names {
		v := f.fields[i].Value()
		if v != "" && v != f.original[i] {
			out[name] = v
		}
	}
	return out
}

func (f loginForm) Focus() tea.Cmd {
	return f.fields[f.cursor].Focus()
}

func (f *loginForm) blurAll() {
	for i := range f.fields {
		f.fields[i].Blur()
	}
}

func (f loginForm) view(submitLabel string) string {
	var b strings.Builder
	labelW := 0
	for _, l := range f.labels {
		if len(l) > labelW {
			labelW = len(l)
		}
	}
	for i, ti := range f.fields {
		label := LabelStyle.Render(strings.Repeat(" ", labelW-len(f.labels[i])) + f.labels[i] + ":")
		b.WriteString(label + " " + ti.View() + "\n")
	}
	b.WriteString("\n")
	if f.cursor == len(f.fields) {
		b.WriteString(SelectedItemStyle.Render("› "+submitLabel) + "\n")
	} else {
		b.WriteString(ItemStyle.Render("  "+submitLabel) + "\n")
	}
	if f.cursor == len(f.fields)+1 {
		b.WriteString(SelectedItemStyle.Render("› Cancel") + "\n")
	} else {
		b.WriteString(ItemStyle.Render("  Cancel") + "\n")
	}
	return b.String()
}

func (f *loginForm) advance(dir int) tea.Cmd {
	total := len(f.fields) + 2 // submit + cancel
	f.blurAll()
	f.cursor = (f.cursor + dir + total) % total
	if f.cursor < len(f.fields) {
		return f.fields[f.cursor].Focus()
	}
	return nil
}

func (m Model) viewLoginForm() string {
	var b strings.Builder
	if m.screen == screenItemCreate {
		b.WriteString(TitleStyle.Render("Create login in "+m.currentVault.Name) + "\n\n")
		b.WriteString(m.form.view("Create"))
	} else {
		b.WriteString(TitleStyle.Render("Edit login: "+m.editingItem.Content.Title) + "\n\n")
		b.WriteString(m.form.view("Save changes"))
	}
	b.WriteString("\n" + HelpStyle.Render("tab/↓ next • shift+tab/↑ prev • enter submit • esc cancel"))
	return b.String()
}

func (m Model) keyLoginForm(msg tea.KeyMsg, isEdit bool) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		if isEdit {
			m.screen = screenItemDetail
		} else {
			m.screen = screenItemList
		}
		return m, nil
	case "tab", "down":
		cmd := m.form.advance(1)
		return m, cmd
	case "shift+tab", "up":
		cmd := m.form.advance(-1)
		return m, cmd
	case "enter":
		// If a field is focused, advance unless we're on submit/cancel.
		switch m.form.cursor {
		case len(m.form.fields): // submit
			return m.submitLoginForm(isEdit)
		case len(m.form.fields) + 1: // cancel
			if isEdit {
				m.screen = screenItemDetail
			} else {
				m.screen = screenItemList
			}
			return m, nil
		default:
			cmd := m.form.advance(1)
			return m, cmd
		}
	}
	var cmd tea.Cmd
	if m.form.cursor < len(m.form.fields) {
		m.form.fields[m.form.cursor], cmd = m.form.fields[m.form.cursor].Update(msg)
	}
	return m, cmd
}

func (m Model) submitLoginForm(isEdit bool) (tea.Model, tea.Cmd) {
	title := strings.TrimSpace(m.form.fields[0].Value())
	if title == "" {
		m.errMsg = "Title is required"
		return m, nil
	}
	if isEdit {
		fields := m.form.changed()
		if len(fields) == 0 {
			m.errMsg = "Nothing changed"
			return m, nil
		}
		m.screen = screenLoading
		m.loadingMsg = "Saving changes..."
		return m, updateLoginCmd(m.editingItem.ShareID, m.editingItem.ItemID, fields)
	}
	opts := pass.CreateLoginOpts{
		VaultName: m.currentVault.Name,
		Title:     title,
		Username:  m.form.fields[1].Value(),
		Email:     m.form.fields[2].Value(),
		Password:  m.form.fields[3].Value(),
		URL:       m.form.fields[4].Value(),
	}
	m.screen = screenLoading
	m.loadingMsg = "Creating login..."
	return m, createLoginCmd(opts)
}
