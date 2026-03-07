package progressbar

import tea "github.com/charmbracelet/bubbletea"

type ExtractionProgress struct {
	program *tea.Program
	cancel  func()
}

type progressUpdate struct {
	globalInc int
	groupInc  int
}

type phaseUpdate struct {
	label string
	total int
}

type phaseProgress struct {
	phaseInc int
}

type detailUpdate struct {
	label string
	total int
}

type detailProgress struct {
	detailInc int
}

type groupUpdate struct {
	label string
	total int
}

type headerUpdate struct {
	text string
}
