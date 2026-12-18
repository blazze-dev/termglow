package ui

import "github.com/charmbracelet/lipgloss"

type Theme struct {
	Frame, Accent, Quiet, Good, Bad, Warn lipgloss.Style
	Spinner []string
}

func Lookup(name string) (Theme, bool) {
	if name != "minimal" {
		return Theme{}, false
	}
	color := func(n string) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(n))
	}
	return Theme{
		Frame: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).Padding(0, 1),
		Accent: color("6").Bold(true),
		Quiet: lipgloss.NewStyle().Faint(true),
		Good: color("2"), Bad: color("1").Bold(true), Warn: color("3"),
		Spinner: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	}, true
}
