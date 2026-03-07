package progressbar

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/bubbles/spinner"
)

func (m progressModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m progressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.KeyMsg:
		if typed.Type == tea.KeyCtrlC {
			if m.cancel != nil {
				m.cancel()
			}
			return m, tea.Quit
		}
	case progressUpdate:
		m.globalCount += typed.globalInc
		m.groupCount += typed.groupInc
	case phaseProgress:
		m.phaseCount += typed.phaseInc
	case detailProgress:
		m.detailCount += typed.detailInc
	case groupUpdate:
		m.groupLabel = typed.label
		m.groupTotal = typed.total
		m.groupCount = 0
	case phaseUpdate:
		m.phaseLabel = typed.label
		m.phaseTotal = typed.total
		m.phaseCount = 0
	case detailUpdate:
		if typed.total >= 0 {
			m.detailTotal = typed.total
			m.detailCount = 0
		}
		m.detailLabel = typed.label
	case headerUpdate:
		m.headerText = typed.text
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(typed)
		return m, cmd
	}

	return m, nil
}
