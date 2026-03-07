package mohawkextractor

import (
	"fmt"
	"runtime"

	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/types"
)

func processFilesInParallel(proc *processor.Processor, files []types.MohawkOutputStream, doConversion, fileTableIndex, fileTableFlags bool) {
	fmt.Printf("Processing %d files\n", len(files))

	for i, file := range files {
		if i%100 == 0 {
			fmt.Printf("Processing file %d/%d\n", i+1, len(files))
		}
		proc.ProcessOutputStream(file, doConversion, fileTableIndex, fileTableFlags)

		// Force garbage collection periodically to manage memory
		if i%50 == 0 {
			runtime.GC()
		}
	}
}
