package ui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/pass"
)

var generateOptions = []string{"Random Password", "Passphrase", "Back"}

func (m Model) viewGenerateChoose() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Generate Password") + "\n\n")
	for i, opt := range generateOptions {
		b.WriteString(m.menuLine(screenGenerateChoose, i, opt, i == m.genChooseCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ • enter • esc home • ? help"))
	return b.String()
}

func (m Model) keyGenerateChoose(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.genChooseCursor > 0 {
			m.genChooseCursor--
		}
	case "down", "j":
		if m.genChooseCursor < len(generateOptions)-1 {
			m.genChooseCursor++
		}
	case "esc", "q":
		m.screen = screenHome
	case "enter":
		switch generateOptions[m.genChooseCursor] {
		case "Random Password":
			m.genRandom = newGenRandomForm(m.cfg.PasswordLen())
			m.screen = screenGenerateRandom
			return m, m.genRandom.Focus()
		case "Passphrase":
			m.genPassphrase = newGenPassphraseForm()
			m.screen = screenGeneratePassphrase
			return m, m.genPassphrase.Focus()
		case "Back":
			m.screen = screenHome
		}
	}
	return m, nil
}

func (m Model) viewGenerateResult() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Generated Password") + "\n\n")
	b.WriteString(BoxStyle.Render(StrongStyle.Render(m.genPassword)) + "\n")
	if m.genScore != "" {
		style := WarnStyle
		switch {
		case strings.HasPrefix(m.genScore, "Strong"):
			style = SuccessStyle
		case strings.HasPrefix(m.genScore, "Weak"):
			style = ErrorStyle
		}
		b.WriteString("\n" + LabelStyle.Render("Strength: ") + style.Render(m.genScore) + "\n")
	}
	b.WriteString("\n" + HelpStyle.Render("c copy • r generate again • esc back • ? help"))
	return b.String()
}

func (m Model) keyGenerateResult(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "c", "y":
		return m, copySecretCmd("Password", m.genPassword)
	case "r":
		m.screen = screenGenerateChoose
	case "esc", "q":
		m.screen = screenHome
	}
	return m, nil
}

// ----- Random -----

type genRandomForm struct {
	length    textinput.Model
	numbers   bool
	symbols   bool
	uppercase bool
	cursor    int // 0 length, 1 numbers, 2 symbols, 3 uppercase, 4 submit, 5 cancel
}

func newGenRandomForm(length int) genRandomForm {
	ti := newTextInput()
	ti.Placeholder = strconv.Itoa(length)
	ti.SetValue(strconv.Itoa(length))
	ti.CharLimit = 4
	ti.SetWidth(8)
	return genRandomForm{
		length:    ti,
		numbers:   true,
		symbols:   true,
		uppercase: true,
	}
}

func (f genRandomForm) Focus() tea.Cmd { return f.length.Focus() }

func (m Model) viewGenerateRandomForm() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Random Password") + "\n\n")
	f := m.genRandom
	rows := []string{
		LabelStyle.Render("Length    : ") + f.length.View(),
		boolRow("Numbers   : ", f.numbers),
		boolRow("Symbols   : ", f.symbols),
		boolRow("Uppercase : ", f.uppercase),
	}
	for i, row := range rows {
		if i == f.cursor && i != 0 {
			b.WriteString(SelectedItemStyle.Render("› "+stripStyles(row)) + "\n")
		} else if i == f.cursor {
			b.WriteString(LabelStyle.Render("› ") + row + "\n")
		} else {
			b.WriteString("  " + row + "\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(menuRow("Generate", f.cursor == 4))
	b.WriteString(menuRow("Cancel", f.cursor == 5))
	b.WriteString("\n" + HelpStyle.Render("tab/↓ next • space toggles • enter submits"))
	return b.String()
}

func boolRow(label string, v bool) string {
	mark := "[ ]"
	if v {
		mark = "[✓]"
	}
	return LabelStyle.Render(label) + ValueStyle.Render(mark)
}

func stripStyles(s string) string { return s } // already styled strings; passthrough

func menuRow(label string, selected bool) string {
	if selected {
		return SelectedItemStyle.Render("› "+label) + "\n"
	}
	return ItemStyle.Render("  "+label) + "\n"
}

func (m Model) keyGenerateRandomForm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	f := &m.genRandom
	total := 6
	switch msg.String() {
	case "esc":
		m.screen = screenGenerateChoose
		return m, nil
	case "tab", "down":
		f.length.Blur()
		f.cursor = (f.cursor + 1) % total
		if f.cursor == 0 {
			return m, f.length.Focus()
		}
		return m, nil
	case "shift+tab", "up":
		f.length.Blur()
		f.cursor = (f.cursor - 1 + total) % total
		if f.cursor == 0 {
			return m, f.length.Focus()
		}
		return m, nil
	case "space":
		switch f.cursor {
		case 1:
			f.numbers = !f.numbers
		case 2:
			f.symbols = !f.symbols
		case 3:
			f.uppercase = !f.uppercase
		}
		return m, nil
	case "enter":
		switch f.cursor {
		case 5:
			m.screen = screenGenerateChoose
			return m, nil
		case 4:
			length, err := strconv.Atoi(strings.TrimSpace(f.length.Value()))
			if err != nil || length < 4 {
				m.errMsg = "Length must be at least 4"
				return m, nil
			}
			m.screen = screenLoading
			m.loadingMsg = "Generating password..."
			return m, generateRandomCmd(pass.GenerateRandomOpts{
				Length: length, Numbers: f.numbers, Symbols: f.symbols, Uppercase: f.uppercase,
			})
		default:
			// move to next field
			f.length.Blur()
			f.cursor = (f.cursor + 1) % total
			if f.cursor == 0 {
				return m, f.length.Focus()
			}
			return m, nil
		}
	}
	if f.cursor == 0 {
		var cmd tea.Cmd
		f.length, cmd = f.length.Update(msg)
		return m, cmd
	}
	return m, nil
}

// ----- Passphrase -----

// passphraseSeparators are the values pass-cli accepts for --separator,
// with a label showing what each one looks like.
var passphraseSeparators = []struct{ value, label string }{
	{"hyphens", "hyphens (word-word)"},
	{"spaces", "spaces (word word)"},
	{"periods", "periods (word.word)"},
	{"commas", "commas (word,word)"},
	{"underscores", "underscores (word_word)"},
	{"numbers", "numbers (word4word)"},
	{"numbers-and-symbols", "numbers and symbols (word4!word)"},
}

type genPassphraseForm struct {
	count      textinput.Model
	separator  int // index into passphraseSeparators
	capitalize bool
	numbers    bool
	cursor     int // 0 count, 1 separator, 2 capitalize, 3 numbers, 4 submit, 5 cancel
}

func newGenPassphraseForm() genPassphraseForm {
	c := newTextInput()
	c.Placeholder = "5"
	c.SetValue("5")
	c.CharLimit = 2
	c.SetWidth(6)

	// Same defaults as pass-cli: hyphens, capitalised words, with numbers.
	return genPassphraseForm{count: c, separator: 0, capitalize: true, numbers: true}
}

func (f genPassphraseForm) Focus() tea.Cmd { return f.count.Focus() }

func (m Model) viewGeneratePassphraseForm() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Passphrase") + "\n\n")
	f := m.genPassphrase
	rows := []string{
		LabelStyle.Render("Words      : ") + f.count.View(),
		LabelStyle.Render("Separator  : ") + ValueStyle.Render("‹ "+passphraseSeparators[f.separator].label+" ›"),
		boolRow("Capitalize : ", f.capitalize),
		boolRow("Numbers    : ", f.numbers),
	}
	for i, row := range rows {
		marker := "  "
		if i == f.cursor {
			marker = LabelStyle.Render("› ")
		}
		b.WriteString(marker + row + "\n")
	}
	b.WriteString("\n")
	b.WriteString(menuRow("Generate", f.cursor == 4))
	b.WriteString(menuRow("Cancel", f.cursor == 5))
	b.WriteString("\n" + HelpStyle.Render("tab/↓ next • ←/→ or space changes • enter submits"))
	return b.String()
}

func (f *genPassphraseForm) cycleSeparator(dir int) {
	n := len(passphraseSeparators)
	f.separator = (f.separator + dir + n) % n
}

func (m Model) keyGeneratePassphraseForm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	f := &m.genPassphrase
	total := 6
	blur := func() {
		f.count.Blur()
	}
	focusCurrent := func() tea.Cmd {
		if f.cursor == 0 {
			return f.count.Focus()
		}
		return nil
	}
	switch msg.String() {
	case "esc":
		m.screen = screenGenerateChoose
		return m, nil
	case "tab", "down":
		blur()
		f.cursor = (f.cursor + 1) % total
		return m, focusCurrent()
	case "shift+tab", "up":
		blur()
		f.cursor = (f.cursor - 1 + total) % total
		return m, focusCurrent()
	case "left", "right":
		if f.cursor == 1 {
			dir := 1
			if msg.String() == "left" {
				dir = -1
			}
			f.cycleSeparator(dir)
			return m, nil
		}
	case "space":
		switch f.cursor {
		case 1:
			f.cycleSeparator(1)
		case 2:
			f.capitalize = !f.capitalize
		case 3:
			f.numbers = !f.numbers
		default:
			// space in text field — pass through.
			return m.passphraseTextInput(msg)
		}
		return m, nil
	case "enter":
		switch f.cursor {
		case 5:
			m.screen = screenGenerateChoose
			return m, nil
		case 4:
			count, err := strconv.Atoi(strings.TrimSpace(f.count.Value()))
			if err != nil || count < 2 {
				m.errMsg = "Word count must be at least 2"
				return m, nil
			}
			sep := passphraseSeparators[f.separator].value
			m.screen = screenLoading
			m.loadingMsg = "Generating passphrase..."
			return m, generatePassphraseCmd(pass.GeneratePassphraseOpts{
				Count: count, Separator: sep, Capitalize: f.capitalize, Numbers: f.numbers,
			})
		default:
			blur()
			f.cursor = (f.cursor + 1) % total
			return m, focusCurrent()
		}
	}
	return m.passphraseTextInput(msg)
}

func (m Model) passphraseTextInput(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.genPassphrase.cursor {
	case 0:
		m.genPassphrase.count, cmd = m.genPassphrase.count.Update(msg)
	}
	return m, cmd
}

// keep fmt imported so go vet is happy when fields toggle
var _ = fmt.Sprintf
