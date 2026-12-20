package ui

import "github.com/charmbracelet/lipgloss"

var (
	ColorPrimary   = lipgloss.Color("99")  // indigo/purple
	ColorAccent    = lipgloss.Color("212") // pink
	ColorMuted     = lipgloss.Color("240")
	ColorSubtle    = lipgloss.Color("245")
	ColorText      = lipgloss.Color("252")
	ColorBright    = lipgloss.Color("231")
	ColorSuccess   = lipgloss.Color("42")
	ColorWarn      = lipgloss.Color("214")
	ColorDanger    = lipgloss.Color("203")
	ColorInfo      = lipgloss.Color("39")

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorBright).
			Background(ColorPrimary).
			Padding(0, 2)

	BreadcrumbStyle = lipgloss.NewStyle().
			Foreground(ColorSubtle).
			Padding(0, 1)

	BoxStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(0, 1)

	SubtleBoxStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorMuted).
			Padding(0, 1)

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorAccent).
			MarginTop(1)

	LabelStyle = lipgloss.NewStyle().Foreground(ColorSubtle)
	ValueStyle = lipgloss.NewStyle().Foreground(ColorText)
	StrongStyle = lipgloss.NewStyle().Foreground(ColorBright).Bold(true)

	SelectedItemStyle = lipgloss.NewStyle().
				Foreground(ColorBright).
				Background(ColorPrimary).
				Bold(true).
				Padding(0, 1)

	ItemStyle = lipgloss.NewStyle().
			Foreground(ColorText).
			Padding(0, 1)

	HelpStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			MarginTop(1)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorDanger).
			Bold(true).
			MarginTop(1)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorSuccess).
			Bold(true)

	WarnStyle = lipgloss.NewStyle().
			Foreground(ColorWarn)

	DimStyle = lipgloss.NewStyle().Foreground(ColorMuted)
)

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
