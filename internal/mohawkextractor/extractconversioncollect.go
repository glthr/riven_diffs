package mohawkextractor

import (
	"mhk_extractor/internal/archive"
	"mhk_extractor/internal/types"
)

func collectConversionFiles(mohawkArchive *types.Archive, hsptTag, plstTag, tbmpTag uint32) ([]types.MohawkOutputStream, []types.MohawkOutputStream) {
	var allFiles []types.MohawkOutputStream
	var firstPassFiles []types.MohawkOutputStream

	output := archive.GetNextFile(mohawkArchive)
	for output.Stream != nil {
		allFiles = append(allFiles, output)
		if output.Tag == hsptTag || output.Tag == plstTag || output.Tag == tbmpTag {
			firstPassFiles = append(firstPassFiles, output)
		}
		output = archive.GetNextFile(mohawkArchive)
	}

	return allFiles, firstPassFiles
}
