package htmlcardexporter

import (
	"fmt"

	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
)

func runSetupProgress(proc *processor.Processor, progress *progressbar.ExtractionProgress, cardFiles []string) error {
	totalCards := len(cardFiles)
	if totalCards == 0 {
		totalCards = 1
	}

	progress.NewGroup("Setup", totalCards+1)
	if err := runCollectCardInfo(proc, progress, cardFiles); err != nil {
		return err
	}
	if err := runInitCache(proc, progress); err != nil {
		return err
	}
	progress.FinishGroup()
	return nil
}

func runCollectCardInfo(proc *processor.Processor, progress *progressbar.ExtractionProgress, cardFiles []string) error {
	totalCards := len(cardFiles)
	if totalCards == 0 {
		totalCards = 1
	}

	progress.NewPhase("Collect cards", totalCards)
	progress.NewDetail("Scanning CARD metadata", totalCards)
	if err := collectAllCardInfo(proc, cardFiles, progress); err != nil {
		return fmt.Errorf("error collecting card information: %v", err)
	}
	progress.FinishDetail()
	progress.FinishPhase()
	return nil
}

func runInitCache(proc *processor.Processor, progress *progressbar.ExtractionProgress) error {
	progress.NewPhase("Init cache", 1)
	progress.NewDetail("Scanning output/assets", 1)
	onProgress := progress.ProgressCallback()
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()

	if err := proc.Exporter().PreInitializeImageCache(); err != nil {
		return fmt.Errorf("error initializing image cache: %v", err)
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
	return nil
}
