package progressbar

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

func (m progressModel) View() string {
	globalPercent := percent(m.globalCount, m.globalTotal)
	globalLabel := lipgloss.NewStyle().Foreground(lipgloss.Color("69")).Bold(true).Render(m.globalLabel)
	globalLine := fmt.Sprintf("%s %s", globalLabel, m.globalBar.ViewAs(globalPercent))

	groupLine := fmt.Sprintf("%s %s", styledGroupLabel(m.groupLabel), m.groupBar.ViewAs(percent(m.groupCount, m.groupTotal)))
	phaseLine := fmt.Sprintf("%s %s", styledPhaseLabel(m.phaseLabel), m.phaseBar.ViewAs(percent(m.phaseCount, m.phaseTotal)))
	detailLine := fmt.Sprintf("%s %s", m.spinner.View(), styledDetailLabel(m.detailLabel, m.phaseLabel, m.groupLabel))

	content := fmt.Sprintf("%s\n%s\n%s\n%s\n", globalLine, groupLine, phaseLine, detailLine)
	if m.headerText == "" {
		return content
	}
	return fmt.Sprintf("%s\n%s", headerBox(m.headerText), content)
}

func styledGroupLabel(label string) string {
	text := label
	if text == "" {
		text = "Current"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true).Render(text)
}

func styledPhaseLabel(label string) string {
	text := label
	if text == "" {
		text = "Phase"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("243")).Bold(true).Render(text)
}

func styledDetailLabel(label, phaseLabel, groupLabel string) string {
	text := label
	if text == "" {
		if phaseLabel != "" {
			text = phaseLabel
		} else if groupLabel != "" {
			text = groupLabel
		} else {
			text = "Detail"
		}
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Render(text)
}
