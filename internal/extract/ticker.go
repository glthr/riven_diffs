package extract

import (
	"mhk_extractor/internal/progressbar"
	"mhk_extractor/internal/types"
)

func startDetailTicker(progress *progressbar.ExtractionProgress, file types.MohawkOutputStream) func() {
	progress.SetDetailLabel(file.Name)
	return func() {}
}

func startLabelTicker(progress *progressbar.ExtractionProgress, label string) func() {
	progress.SetDetailLabel(label)
	return func() {}
}
