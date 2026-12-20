package ui

import (
	"image/color"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// Colours and styles. They start with the dark-background theme, then
// applyTheme switches to the light one if the terminal reports a light
// background (see the tea.BackgroundColorMsg case in Update). Bubble Tea
// turns colours off when NO_COLOR is set.
var (
	themeIsDark = true

	ColorPrimary   color.Color // indigo/purple
	ColorAccent    color.Color // pink
	ColorMuted     color.Color
	ColorSubtle    color.Color
	ColorText      color.Color
	ColorStrong    color.Color
	ColorOnPrimary color.Color // text on the primary colour
	ColorSuccess   color.Color
	ColorWarn      color.Color
	ColorDanger    color.Color
	ColorInfo      color.Color

	HeaderStyle       lipgloss.Style
	BreadcrumbStyle   lipgloss.Style
	BoxStyle          lipgloss.Style
	SubtleBoxStyle    lipgloss.Style
	TitleStyle        lipgloss.Style
	LabelStyle        lipgloss.Style
	ValueStyle        lipgloss.Style
	StrongStyle       lipgloss.Style
	SelectedItemStyle lipgloss.Style
	ItemStyle         lipgloss.Style
	HelpStyle         lipgloss.Style
	ErrorStyle        lipgloss.Style
	SuccessStyle      lipgloss.Style
	WarnStyle         lipgloss.Style
	DimStyle          lipgloss.Style
)

func init() {
	applyTheme(true)
}

// applyTheme sets every colour and style for a dark or light background.
func applyTheme(isDark bool) {
	themeIsDark = isDark
	pick := lipgloss.LightDark(isDark)
	c := func(light, dark string) color.Color {
		return pick(lipgloss.Color(light), lipgloss.Color(dark))
	}

	ColorPrimary = c("56", "99")
	ColorAccent = c("162", "212")
	ColorMuted = c("246", "240")
	ColorSubtle = c("242", "245")
	ColorText = c("236", "252")
	ColorStrong = c("232", "231")
	ColorOnPrimary = c("231", "231")
	ColorSuccess = c("28", "42")
	ColorWarn = c("130", "214")
	ColorDanger = c("160", "203")
	ColorInfo = c("25", "39")

	HeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(ColorOnPrimary).Background(ColorPrimary).Padding(0, 2)
	BreadcrumbStyle = lipgloss.NewStyle().Foreground(ColorSubtle).Padding(0, 1)
	BoxStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ColorPrimary).Padding(0, 1)
	SubtleBoxStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ColorMuted).Padding(0, 1)
	TitleStyle = lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).MarginTop(1)
	LabelStyle = lipgloss.NewStyle().Foreground(ColorSubtle)
	ValueStyle = lipgloss.NewStyle().Foreground(ColorText)
	StrongStyle = lipgloss.NewStyle().Foreground(ColorStrong).Bold(true)
	SelectedItemStyle = lipgloss.NewStyle().Foreground(ColorOnPrimary).Background(ColorPrimary).Bold(true).Padding(0, 1)
	ItemStyle = lipgloss.NewStyle().Foreground(ColorText).Padding(0, 1)
	HelpStyle = lipgloss.NewStyle().Foreground(ColorMuted).MarginTop(1)
	ErrorStyle = lipgloss.NewStyle().Foreground(ColorDanger).Bold(true).MarginTop(1)
	SuccessStyle = lipgloss.NewStyle().Foreground(ColorSuccess).Bold(true)
	WarnStyle = lipgloss.NewStyle().Foreground(ColorWarn)
	DimStyle = lipgloss.NewStyle().Foreground(ColorMuted)
}

// newTextInput makes a text box styled for the current theme.
func newTextInput() textinput.Model {
	ti := textinput.New()
	ti.SetStyles(textinput.DefaultStyles(themeIsDark))
	return ti
}

// restyleInputs updates the text boxes that live for the whole session after
// the theme changes. Forms build their boxes when opened, so they're current.
func (m *Model) restyleInputs() {
	s := textinput.DefaultStyles(themeIsDark)
	m.itemFilter.SetStyles(s)
	m.searchInput.SetStyles(s)
	m.spinner.Style = m.spinner.Style.Foreground(ColorPrimary)
}

func Header(title string) string {
	return HeaderStyle.Render(" " + title + " ")
}

func Crumb(parts ...string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += DimStyle.Render(" › ")
		}
		out += BreadcrumbStyle.Render(p)
	}
	return out
}
