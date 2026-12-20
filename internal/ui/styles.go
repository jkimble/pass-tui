package ui

import "github.com/charmbracelet/lipgloss"

// Colours adapt to the terminal's background: the Dark value is used on dark
// backgrounds and the Light value on light ones. Lip Gloss turns colours off
// when NO_COLOR is set.
var (
	ColorPrimary   = lipgloss.AdaptiveColor{Light: "56", Dark: "99"}   // indigo/purple
	ColorAccent    = lipgloss.AdaptiveColor{Light: "162", Dark: "212"} // pink
	ColorMuted     = lipgloss.AdaptiveColor{Light: "246", Dark: "240"}
	ColorSubtle    = lipgloss.AdaptiveColor{Light: "242", Dark: "245"}
	ColorText      = lipgloss.AdaptiveColor{Light: "236", Dark: "252"}
	ColorStrong    = lipgloss.AdaptiveColor{Light: "232", Dark: "231"}
	ColorOnPrimary = lipgloss.AdaptiveColor{Light: "231", Dark: "231"} // text on the primary colour
	ColorSuccess   = lipgloss.AdaptiveColor{Light: "28", Dark: "42"}
	ColorWarn      = lipgloss.AdaptiveColor{Light: "130", Dark: "214"}
	ColorDanger    = lipgloss.AdaptiveColor{Light: "160", Dark: "203"}
	ColorInfo      = lipgloss.AdaptiveColor{Light: "25", Dark: "39"}

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorOnPrimary).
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

	LabelStyle  = lipgloss.NewStyle().Foreground(ColorSubtle)
	ValueStyle  = lipgloss.NewStyle().Foreground(ColorText)
	StrongStyle = lipgloss.NewStyle().Foreground(ColorStrong).Bold(true)

	SelectedItemStyle = lipgloss.NewStyle().
				Foreground(ColorOnPrimary).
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
