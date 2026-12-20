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
	names    []string // pass-cli field name for each field
	original []string // values the form opened with
}

// newLoginForm builds the create form (it is empty) or the edit form.
// The edit form has no password field: pass-cli can only change a password
// through a command-line argument, which other users could see in the
// process list. Creating a login sends the password on stdin instead.
func newLoginForm(it pass.Item, isEdit bool) loginForm {
	type spec struct{ label, name, value string }
	var l pass.LoginContent
	if it.Content.Content.Login != nil {
		l = *it.Content.Content.Login
	}
	specs := []spec{
		{"Title", "title", it.Content.Title},
		{"Username", "username", l.Username},
		{"Email", "email", l.Email},
	}
	if !isEdit {
		specs = append(specs, spec{"Password", "password", ""})
	}
	specs = append(specs, spec{"URL", "url", l.URL()})

	f := loginForm{}
	for _, s := range specs {
		ti := textinput.New()
		ti.Placeholder = s.label
		ti.CharLimit = 256
		ti.Width = 48
		if s.name == "password" {
			ti.EchoMode = textinput.EchoPassword
			ti.EchoCharacter = '•'
		}
		ti.SetValue(s.value)
		f.fields = append(f.fields, ti)
		f.labels = append(f.labels, s.label)
		f.names = append(f.names, s.name)
		f.original = append(f.original, s.value)
	}
	return f
}

// value returns the current value of the field with the given pass-cli name.
func (f loginForm) value(name string) string {
	for i, n := range f.names {
		if n == name {
			return f.fields[i].Value()
		}
	}
	return ""
}

// changed returns the fields whose value differs from what the form opened
// with, keyed by pass-cli field name. Blank fields are never sent, so a field
// the form couldn't prefill can't be wiped by saving.
func (f loginForm) changed() map[string]string {
	out := map[string]string{}
	for i, name := range f.names {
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
		b.WriteString("\n" + DimStyle.Render("To change the password, use the Proton Pass app.") + "\n")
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
	title := strings.TrimSpace(m.form.value("title"))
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
		Username:  m.form.value("username"),
		Email:     m.form.value("email"),
		Password:  m.form.value("password"),
		URL:       m.form.value("url"),
	}
	m.screen = screenLoading
	m.loadingMsg = "Creating login..."
	return m, createLoginCmd(opts)
}
