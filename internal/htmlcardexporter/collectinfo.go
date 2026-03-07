package htmlcardexporter

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
)

func collectAllCardInfo(proc *processor.Processor, cardFiles []string, progress *progressbar.ExtractionProgress) error {
	proc.ResetCardCollection()
	var onProgress func()
	var onPhase func()
	var onDetail func()
	if progress != nil {
		onProgress = progress.ProgressCallback()
		onPhase = progress.PhaseCallback()
		onDetail = progress.DetailCallback()
	}

	for _, path := range cardFiles {
		if progress != nil {
			progress.SetDetailLabel(filepath.Base(path))
		}
		logger.S().Debugf("Collecting card metadata: %s", path)

		content, err := os.ReadFile(path)
		if err != nil {
			if onProgress != nil {
				onProgress()
			}
			if onPhase != nil {
				onPhase()
			}
			if onDetail != nil {
				onDetail()
			}
			continue
		}

		var xmlCard XMLCard
		if err := xml.Unmarshal(content, &xmlCard); err != nil {
			if onProgress != nil {
				onProgress()
			}
			if onPhase != nil {
				onPhase()
			}
			if onDetail != nil {
				onDetail()
			}
			continue
		}

		cardName := strings.TrimSuffix(filepath.Base(path), ".CARD")
		cardName = strings.TrimSuffix(cardName, ".card")
		proc.AddCardToCollection(
			xmlCard.Metadata.SourceStack,
			xmlCard.Metadata.ID,
			xmlCard.Metadata.Name,
			cardName,
			filepath.Dir(path),
		)

		if onProgress != nil {
			onProgress()
		}
		if onPhase != nil {
			onPhase()
		}
		if onDetail != nil {
			onDetail()
		}
	}

	return nil
}
