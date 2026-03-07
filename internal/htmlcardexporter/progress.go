package htmlcardexporter

import "mhk_extractor/internal/progressbar"

func newHTMLProgress(totalSteps int) *progressbar.ExtractionProgress {
	progress := progressbar.NewExtractionProgress(totalSteps, nil)
	progress.SetHeader("HTML generation builds interactive card pages from extracted CARD files.")
	return progress
}
