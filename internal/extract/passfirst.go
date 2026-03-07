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

func processFirstPass(ctx context.Context, proc *processor.Processor, progress *progressbar.ExtractionProgress, files []types.MohawkOutputStream, doConversion, fileTableIndex, fileTableFlags bool, onProgress func()) error {
	progress.NewPhase("First pass", len(files))
	progress.NewDetail("HSPT/PLST/tBMP", len(files))
	logger.S().Debugf("First pass: %d resources (HSPT/PLST/tBMP)", len(files))
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()

	type passResult struct {
		file types.MohawkOutputStream
	}

	workerCount := runtime.GOMAXPROCS(0)
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > len(files) {
		workerCount = len(files)
	}

	jobs := make(chan types.MohawkOutputStream)
	results := make(chan passResult, len(files))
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
					results <- passResult{file: file}
					continue
				}
				file.Stream = stream
				logger.S().Debugf("Processing resource (first pass): tag=0x%08x id=%d name=%s", file.Tag, file.ID, file.Name)
				proc.ProcessOutputStream(file, doConversion, fileTableIndex, fileTableFlags)
				_ = stream.Close()
				results <- passResult{file: file}
			}
		}()
	}

	go func() {
		for _, file := range files {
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
