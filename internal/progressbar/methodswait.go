package progressbar

import tea "github.com/charmbracelet/bubbletea"

func (ep *ExtractionProgress) Wait() {
	if ep == nil || ep.program == nil {
		return
	}
	ep.program.Send(tea.Quit())
}
