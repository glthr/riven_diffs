package htmlcardexporter

import (
	"encoding/xml"
	"fmt"
	"os"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
)

func runSingle(proc *processor.Processor, cardFile string) error {
	configureOutputRoots(proc, cardFile)
	if _, err := os.Stat(cardFile); os.IsNotExist(err) {
		logger.S().Errorf("Error: File '%s' does not exist", cardFile)
		return fmt.Errorf("file not found")
	}

	progress := progressbar.NewExtractionProgress(3, nil)
	progress.SetHeader("HTML generation builds interactive card pages from extracted CARD files.")
	defer progress.Wait()

	progress.NewGroup("Single card", 3)
	progress.NewPhase("Read", 1)
	progress.NewDetail("Reading CARD file", 1)
	onProgress := progress.ProgressCallback()
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()

	content, err := os.ReadFile(cardFile)
	if err != nil {
		logger.S().Errorf("Error reading file: %v", err)
		return err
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

	progress.NewPhase("Parse", 1)
	progress.NewDetail("Parsing XML", 1)
	var xmlCard XMLCard
	if err := xml.Unmarshal(content, &xmlCard); err != nil {
		logger.S().Errorf("Error parsing XML: %v", err)
		return err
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

	logger.S().Infof("Exporting '%s' to HTML...", cardFile)
	progress.NewPhase("Export", 1)
	progress.NewDetail("Writing HTML", 1)
	if err := proc.ExportCardFromXML(&xmlCard, cardFile); err != nil {
		logger.S().Errorf("Error exporting to HTML: %v", err)
		return err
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

	logger.S().Info("HTML export completed successfully!")
	return nil
}
