package ui

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/pass"
)

// ----- Choosing what to create -----

var newItemOptions = []string{"Login", "Note", "Credit card", "Wi-Fi network", "Identity", "SSH key", "Cancel"}

// newItemKinds are the kinds made with itemForm, by position in
// newItemOptions.
var newItemKinds = map[int]itemKind{2: creditCardKind, 3: wifiKind, 4: identityKind, 5: sshKeyKind}

func (m Model) viewNewItemChoose() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Create in "+m.currentVault.Name) + "\n\n")
	for i, opt := range newItemOptions {
		b.WriteString(m.menuLine(screenNewItemChoose, i, opt, i == m.newItemCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ select • enter choose • l login • n note • esc cancel • ? help"))
	return b.String()
}

func (m Model) keyNewItemChoose(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.newItemCursor > 0 {
			m.newItemCursor--
		}
	case "down", "j":
		if m.newItemCursor < len(newItemOptions)-1 {
			m.newItemCursor++
		}
	case "l":
		return m.startCreate(0)
	case "n":
		return m.startCreate(1)
	case "enter":
		return m.startCreate(m.newItemCursor)
	case "esc", "q":
		m.screen = screenItemList
	}
	return m, nil
}

// startCreate opens the form for newItemOptions[choice].
func (m Model) startCreate(choice int) (tea.Model, tea.Cmd) {
	switch choice {
	case 0:
		m.form = newLoginForm(pass.Item{}, false)
		m.screen = screenItemCreate
		return m, m.form.Focus()
	case 1:
		m.noteForm = newNoteForm()
		m.screen = screenNoteCreate
		return m, m.noteForm.focus()
	}
	if k, ok := newItemKinds[choice]; ok {
		m.itemForm = newItemForm(k)
		m.screen = screenItemFormCreate
		return m, m.itemForm.focus()
	}
	m.screen = screenItemList
	return m, nil
}

// ----- Note form -----

// noteForm has a one-line title, a multi-line note, then Create and Cancel.
type noteForm struct {
	title  textinput.Model
	body   textarea.Model
	cursor int // 0 title, 1 note, 2 create, 3 cancel
}

const (
	noteTitle = iota
	noteBody
	noteCreate
	noteCancel
	noteFormSize
)

func newNoteForm() noteForm {
	title := newTextInput()
	title.Placeholder = "Title"
	title.CharLimit = 256
	title.SetWidth(48)

	body := textarea.New()
	body.SetStyles(textarea.DefaultStyles(themeIsDark))
	body.Placeholder = "Note"
	body.ShowLineNumbers = false
	body.CharLimit = 0 // no limit
	body.SetWidth(56)
	body.SetHeight(8)
	return noteForm{title: title, body: body}
}

func (f *noteForm) focus() tea.Cmd {
	f.title.Blur()
	f.body.Blur()
	switch f.cursor {
	case noteTitle:
		return f.title.Focus()
	case noteBody:
		return f.body.Focus()
	}
	return nil
}

func (f *noteForm) move(dir int) tea.Cmd {
	f.cursor = (f.cursor + dir + noteFormSize) % noteFormSize
	return f.focus()
}

func (m Model) viewNoteForm() string {
	f := m.noteForm
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Create note in "+m.currentVault.Name) + "\n\n")
	b.WriteString(LabelStyle.Render("Title:") + " " + f.title.View() + "\n\n")
	b.WriteString(LabelStyle.Render("Note:") + "\n" + f.body.View() + "\n\n")
	for i, label := range []string{"Create", "Cancel"} {
		if f.cursor == noteCreate+i {
			b.WriteString(SelectedItemStyle.Render("› "+label) + "\n")
		} else {
			b.WriteString(ItemStyle.Render("  "+label) + "\n")
		}
	}
	b.WriteString("\n" + HelpStyle.Render("tab next • shift+tab prev • enter new line in the note • ctrl+s create • esc cancel"))
	return b.String()
}

func (m Model) keyNoteForm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	f := &m.noteForm
	switch msg.String() {
	case "esc":
		m.screen = screenItemList
		return m, nil
	case "ctrl+s":
		return m.submitNoteForm()
	case "tab":
		return m, f.move(1)
	case "shift+tab":
		return m, f.move(-1)
	}

	var cmd tea.Cmd
	switch f.cursor {
	case noteTitle:
		switch msg.String() {
		case "enter", "down":
			return m, f.move(1)
		case "up":
			return m, f.move(-1)
		}
		f.title, cmd = f.title.Update(msg)
	case noteBody:
		// Enter and the arrows belong to the note; tab leaves it.
		f.body, cmd = f.body.Update(msg)
	default:
		switch msg.String() {
		case "up", "k":
			return m, f.move(-1)
		case "down", "j":
			return m, f.move(1)
		case "enter":
			if f.cursor == noteCreate {
				return m.submitNoteForm()
			}
			m.screen = screenItemList
		}
	}
	return m, cmd
}

// pasteIntoNote handles a paste while the note form is open.
func (m Model) pasteIntoNote(msg tea.PasteMsg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.noteForm.cursor {
	case noteTitle:
		m.noteForm.title, cmd = m.noteForm.title.Update(msg)
	case noteBody:
		m.noteForm.body, cmd = m.noteForm.body.Update(msg)
	}
	return m, cmd
}

func (m Model) submitNoteForm() (tea.Model, tea.Cmd) {
	title := strings.TrimSpace(m.noteForm.title.Value())
	if title == "" {
		m.errMsg = "Title is required"
		return m, nil
	}
	m.screen = screenLoading
	m.loadingMsg = "Creating note..."
	vault, note := m.currentVault.Name, m.noteForm.body.Value()
	return m, func() tea.Msg {
		return itemCreatedMsg{err: pass.CreateNote(vault, title, note)}
	}
}
