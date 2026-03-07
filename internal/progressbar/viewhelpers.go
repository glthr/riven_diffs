package progressbar

import "github.com/charmbracelet/lipgloss"

func percent(current, total int) float64 {
	if total <= 0 {
		return 0
	}
	if current > total {
		current = total
	}
	return float64(current) / float64(total)
}

func headerBox(text string) string {
	if text == "" {
		return ""
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 1).
		Render(text)
}
