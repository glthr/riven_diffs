package mohawkextractor

import (
	"fmt"

	"mhk_extractor/internal/cli"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/types"
)

func extractAllWithConversion(proc *processor.Processor, mohawkArchive *types.Archive, parseResult *cli.ParseResult) {
	// Pre-compute tag constants for performance
	hsptTag := cli.ConvertTagStringToUint32("HSPT")
	plstTag := cli.ConvertTagStringToUint32("PLST")
	tbmpTag := cli.ConvertTagStringToUint32("tBMP")

	// Collect all files first to avoid multiple archive traversals
	allFiles, firstPassFiles := collectConversionFiles(mohawkArchive, hsptTag, plstTag, tbmpTag)
	fmt.Printf("Found %d total files, %d first-pass files\n", len(allFiles), len(firstPassFiles))

	// First pass: Process HSPT, PLST, and tBMP resources only (sequential)
	// These resources are parsed and stored in global registries for later consolidation
	fmt.Println("First pass: Processing HSPT, PLST, and tBMP resources...")
	for _, file := range firstPassFiles {
		proc.ProcessOutputStream(file, parseResult.DoConversion, parseResult.FileTableIndex, parseResult.FileTableFlags)
	}

	// Second pass: Process all resources in parallel
	// During this pass, CARD resources can access the registries built in the first pass
	fmt.Println("Second pass: Processing all resources in parallel...")
	processFilesInParallel(proc, allFiles, parseResult.DoConversion, parseResult.FileTableIndex, parseResult.FileTableFlags)
}
