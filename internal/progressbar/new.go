package progressbar

import (
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

func NewExtractionProgress(totalSteps int, cancel func()) *ExtractionProgress {
	model := progressModel{
		globalLabel: "All assets",
		groupLabel:  "Current",
		phaseLabel:  "",
		detailLabel: "",
		headerText:  "",
		globalTotal: totalSteps,
		groupTotal:  0,
		phaseTotal:  0,
		detailTotal: 0,
		globalBar:   progress.New(progress.WithDefaultGradient()),
		groupBar:    progress.New(progress.WithDefaultGradient()),
		phaseBar:    progress.New(progress.WithDefaultGradient()),
		detailBar:   progress.New(progress.WithDefaultGradient()),
		spinner:     spinner.New(spinner.WithSpinner(spinner.Line)),
		cancel:      cancel,
	}

	program := tea.NewProgram(model, tea.WithOutput(outputWriter), tea.WithAltScreen())
	go func() {
		_ = program.Start()
	}()

	return &ExtractionProgress{program: program, cancel: cancel}
}
