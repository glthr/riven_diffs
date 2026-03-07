package convert

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/progressbar"
)

// Run converts extracted tBMP assets to PNG images.
func Run(ctx context.Context, cancel func(), assetsDir string, outputDir string) error {
	info, err := os.Stat(assetsDir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("assets directory not found: %s", assetsDir)
	}
	if outputDir == "" {
		return fmt.Errorf("output directory not configured")
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	files, err := collectTBMPFiles(ctx, assetsDir)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no tBMP files found in %s", assetsDir)
	}

	logger.S().Infof("Converting %d tBMP files to PNG", len(files))

	progress := progressbar.NewExtractionProgress(len(files), cancel)
	progress.SetHeader("Convert extracted tBMP resources into PNG images for HTML/diff rendering.")
	progress.NewGroup("Image files", len(files))
	progress.NewPhase("tBMP decode", len(files))
	progress.NewDetail("Preparing", len(files))
	defer progress.Wait()

	onProgress := progress.ProgressCallback()
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()

	type convertResult struct {
		path string
		err  error
	}

	workerCount := runtime.GOMAXPROCS(0)
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > len(files) {
		workerCount = len(files)
	}

	jobs := make(chan string)
	results := make(chan convertResult, len(files))
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				if err := ctx.Err(); err != nil {
					return
				}
				err := convertTBMPFile(path, assetsDir, outputDir)
				results <- convertResult{path: path, err: err}
			}
		}()
	}

	go func() {
		for _, path := range files {
			if err := ctx.Err(); err != nil {
				break
			}
			jobs <- path
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	for result := range results {
		progress.SetDetailLabel(filepath.Base(result.path))
		if result.err != nil {
			logger.S().Errorf("Failed to convert %s: %v", result.path, result.err)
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
	}
	if ctx.Err() != nil {
		return fmt.Errorf("conversion canceled")
	}

	progress.FinishDetail()
	progress.FinishPhase()
	progress.FinishGroup()

	return nil
}
