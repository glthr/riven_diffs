package extract

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
	"mhk_extractor/internal/types"
)

func processRawArchive(ctx context.Context, proc *processor.Processor, progress *progressbar.ExtractionProgress, mohawkArchive *types.Archive, doConversion, fileTableIndex, fileTableFlags bool, onProgress func()) error {
	allFiles := collectAllFiles(mohawkArchive)
	progress.NewPhase("Raw extraction", len(allFiles))
	progress.NewDetail("Raw resources", len(allFiles))
	logger.S().Debugf("Raw extraction: %d resources", len(allFiles))
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()

	type rawResult struct {
		file types.MohawkOutputStream
	}

	workerCount := runtime.GOMAXPROCS(0)
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > len(allFiles) {
		workerCount = len(allFiles)
	}

	jobs := make(chan types.MohawkOutputStream)
	results := make(chan rawResult, len(allFiles))
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for file := range jobs {
				if err := ctx.Err(); err != nil {
					return
				}
				stream, err := os.Open(file.SourceFile)
				if err != nil {
					logger.S().Warnf("Failed to open source file %s: %v", file.SourceFile, err)
					results <- rawResult{file: file}
					continue
				}
				file.Stream = stream
				logger.S().Debugf("Processing resource (raw): tag=0x%08x id=%d name=%s", file.Tag, file.ID, file.Name)
				proc.ProcessOutputStream(file, doConversion, fileTableIndex, fileTableFlags)
				_ = stream.Close()
				results <- rawResult{file: file}
			}
		}()
	}

	go func() {
		for _, file := range allFiles {
			if err := ctx.Err(); err != nil {
				break
			}
			jobs <- file
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	for result := range results {
		progress.SetDetailLabel(result.file.Name)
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
	if ctx.Err() != nil {
		return fmt.Errorf("extraction canceled")
	}
	progress.FinishDetail()
	progress.FinishPhase()
	return nil
}
