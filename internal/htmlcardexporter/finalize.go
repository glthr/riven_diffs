package htmlcardexporter

import (
	"fmt"

	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
)

func generateMainHTML(proc *processor.Processor, progress *progressbar.ExtractionProgress, dir string) error {
	progress.NewGroup("Finalize", 1)
	progress.NewPhase("Main HTML", 1)
	progress.NewDetail("Building index.html", 1)
	onProgress := progress.ProgressCallback()
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()

	if err := proc.Exporter().GenerateMainHTML(dir); err != nil {
		return fmt.Errorf("error generating main HTML file: %v", err)
	}
	if onProgress != nil {
		onProgress()
	}
	if onPhase != nil {
		onPhase()
	}
	if onDetail != nil {
		onDetail()
	}
	progress.FinishDetail()
	progress.FinishPhase()
	progress.FinishGroup()
	return nil
}
