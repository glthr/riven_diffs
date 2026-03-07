package progressbar

import (
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
)

type progressModel struct {
	globalLabel string
	groupLabel  string
	phaseLabel  string
	detailLabel string
	headerText  string
	globalTotal int
	groupTotal  int
	phaseTotal  int
	detailTotal int
	globalCount int
	groupCount  int
	phaseCount  int
	detailCount int
	globalBar   progress.Model
	groupBar    progress.Model
	phaseBar    progress.Model
	detailBar   progress.Model
	spinner     spinner.Model
	cancel      func()
}
