package htmlcardexporter

import (
	"fmt"
	"path/filepath"
	"runtime"
	"sync"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
)

func processAllCARDsInDirectory(proc *processor.Processor, dir string) error {
	cardFiles, err := collectCardFiles(dir)
	if err != nil {
		return err
	}
	if len(cardFiles) == 0 {
		return nil
	}

	logger.S().Infof("Found %d CARD files for HTML generation", len(cardFiles))
	progress := newHTMLProgress((len(cardFiles) * 2) + 2)
	defer progress.Wait()

	if err := runSetupProgress(proc, progress, cardFiles); err != nil {
		return err
	}

	progress.NewGroup("HTML cards", len(cardFiles))
	progress.NewPhase("Generate", len(cardFiles))
	progress.NewDetail("Rendering HTML", len(cardFiles))
	onProgress := progress.ProgressCallback()
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()

	type htmlResult struct {
		path string
		err  error
	}

	workerCount := runtime.GOMAXPROCS(0)
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > len(cardFiles) {
		workerCount = len(cardFiles)
	}

	jobs := make(chan string)
	results := make(chan htmlResult, len(cardFiles))
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for cardFile := range jobs {
				err := processCardFile(proc, cardFile)
				results <- htmlResult{path: cardFile, err: err}
			}
		}()
	}

	go func() {
		for _, cardFile := range cardFiles {
			jobs <- cardFile
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	errorCount := 0
	for result := range results {
		progress.SetDetailLabel(filepath.Base(result.path))
		if result.err != nil {
			errorCount++
			logger.S().Errorf("HTML error: %s: %v", result.path, result.err)
		} else {
			logger.S().Debugf("HTML done: %s", result.path)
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
	finishGroup(progress)

	if err := generateMainHTML(proc, progress, dir); err != nil {
		return err
	}
	if errorCount > 0 {
		return fmt.Errorf("failed to generate %d HTML cards", errorCount)
	}
	logger.S().Infof("HTML generation finished: %d cards", len(cardFiles))
	return nil
}

func finishGroup(progress *progressbar.ExtractionProgress) {
	progress.FinishDetail()
	progress.FinishPhase()
	progress.FinishGroup()
}
