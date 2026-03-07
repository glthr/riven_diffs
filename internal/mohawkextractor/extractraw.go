package mohawkextractor

import (
	"fmt"

	"mhk_extractor/internal/archive"
	"mhk_extractor/internal/cli"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/types"
)

func extractAllRaw(proc *processor.Processor, mohawkArchive *types.Archive, parseResult *cli.ParseResult) {
	// Single-pass extraction for non-conversion mode (parallel)
	var allFiles []types.MohawkOutputStream
	output := archive.GetNextFile(mohawkArchive)
	for output.Stream != nil {
		allFiles = append(allFiles, output)
		output = archive.GetNextFile(mohawkArchive)
	}

	fmt.Printf("Found %d files for single-pass processing\n", len(allFiles))
	processFilesInParallel(proc, allFiles, parseResult.DoConversion, parseResult.FileTableIndex, parseResult.FileTableFlags)
}
