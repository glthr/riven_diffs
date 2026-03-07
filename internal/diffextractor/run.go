package diffextractor

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/progressbar"
)

func Run(args []string) error {
	_, cleanup, err := logger.Setup("diffs")
	if err != nil {
		return fmt.Errorf("error initializing logs: %w", err)
	}
	defer cleanup()

	if len(args) < 1 {
		return fmt.Errorf("Usage: diffextractor <html_directory>\nExample: diffextractor ./output/html")
	}

	if err := run(args[0]); err != nil {
		logger.S().Errorf("diff extraction failed: %v", err)
		return err
	}

	return nil
}

func run(htmlDir string) error {
	if _, err := os.Stat(htmlDir); os.IsNotExist(err) {
		return fmt.Errorf("directory '%s' does not exist", htmlDir)
	}

	outputDir := filepath.Join("output", "diffs")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("error creating output directory: %w", err)
	}

	imagesDir := filepath.Join("output", "images")
	imageCache, err := buildImageCache(imagesDir)
	if err != nil {
		return err
	}

	cardsDir := filepath.Join("output", "cards")
	cardIndex, err := buildCardIndex(cardsDir)
	if err != nil {
		logger.S().Warnf("card index unavailable: %v", err)
		cardIndex = nil
	}

	htmlFiles, err := findHTMLFiles(htmlDir)
	if err != nil {
		return err
	}
	if len(htmlFiles) == 0 {
		return fmt.Errorf("no HTML files found in %s", htmlDir)
	}

	progress := progressbar.NewExtractionProgress(len(htmlFiles), nil)
	progress.SetHeader("Diff generation compares PNGs from output/images.")
	defer progress.Wait()

	progress.NewGroup("Diffs", len(htmlFiles))
	progress.NewPhase("Comparisons", len(htmlFiles))
	progress.NewDetail("Processing cards", len(htmlFiles))
	onProgress := progress.ProgressCallback()
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()

	start := time.Now()
	totalDiffs := 0

	type diffResult struct {
		htmlFile  string
		extracted int
		err       error
	}

	workerCount := runtime.GOMAXPROCS(0)
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > len(htmlFiles) {
		workerCount = len(htmlFiles)
	}

	jobs := make(chan string)
	results := make(chan diffResult, len(htmlFiles))
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for htmlFile := range jobs {
				extracted, err := processHTMLDiffs(htmlFile, outputDir, imageCache, cardIndex)
				results <- diffResult{htmlFile: htmlFile, extracted: extracted, err: err}
			}
		}()
	}

	go func() {
		for _, htmlFile := range htmlFiles {
			jobs <- htmlFile
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	for result := range results {
		progress.SetDetailLabel(filepath.Base(result.htmlFile))
		if result.err != nil {
			logger.S().Warnf("diff extraction failed for %s: %v", result.htmlFile, result.err)
		} else {
			totalDiffs += result.extracted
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

	progress.FinishDetail()
	progress.FinishPhase()
	progress.FinishGroup()

	logger.S().Infof("Diff generation complete: %d HTML files, %d diffs in %v", len(htmlFiles), totalDiffs, time.Since(start))
	logger.S().Infof("Output directory: %s", outputDir)
	return nil
}
