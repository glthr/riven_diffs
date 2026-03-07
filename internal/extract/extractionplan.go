package extract

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
)

func runExtractionPlan(ctx context.Context, cancel func(), proc *processor.Processor, outputDir string, doConvert bool, sourcePath string) error {
	dataDir, cleanup, err := resolveDataDir(sourcePath)
	if err != nil {
		return err
	}
	if cleanup != nil {
		defer cleanup()
	}

	matches, err := filepath.Glob(filepath.Join(dataDir, "*.MHK"))
	if err != nil {
		return fmt.Errorf("error scanning data directory: %w", err)
	}
	if len(matches) == 0 {
		return fmt.Errorf("no .MHK files found in %s", dataDir)
	}
	sort.Strings(matches)

	logger.S().Infof("Using data directory: %s", dataDir)
	logger.S().Infof("Found %d .MHK archives", len(matches))

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("error creating output directory '%s': %w", outputDir, err)
	}

	plans, globalSteps, err := buildArchivePlans(matches, outputDir, doConvert, cleanup != nil)
	if err != nil {
		return err
	}
	logger.S().Infof("Planned %d archive jobs with %d total steps", len(plans), globalSteps)

	progress := progressbar.NewExtractionProgress(globalSteps, cancel)
	if doConvert {
		progress.SetHeader("Cards extraction generates parsed CARD/NAME/PLST/HSPT outputs for analysis and diffing.")
	} else {
		progress.SetHeader("Raw extraction dumps Mohawk resources into output/assets for downstream processing.")
	}
	defer progress.Wait()

	for _, plan := range plans {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("extraction canceled")
		}
		logger.S().Infof("Starting archive extraction: %s", plan.Path)
		progress.NewGroup(plan.BaseName, plan.StepCount)
		onProgress := progress.ProgressCallback()
		if err := extractArchive(ctx, proc, progress, plan.Path, plan.OutputDir, doConvert, true, true, onProgress); err != nil {
			return fmt.Errorf("error extracting %s: %w", plan.Path, err)
		}
		progress.FinishGroup()
		logger.S().Infof("Finished archive extraction: %s", plan.Path)
	}

	if cleanup != nil {
		return runCleanup(progress, cleanup)
	}
	return nil
}

func runCleanup(progress *progressbar.ExtractionProgress, cleanup func()) error {
	logger.S().Info("Unmounting ISO...")
	progress.NewGroup("Cleanup", 1)
	progress.NewPhase("Cleanup", 1)
	progress.NewDetail("Unmounting ISO", 1)
	onProgress := progress.ProgressCallback()
	onPhase := progress.PhaseCallback()
	onDetail := progress.DetailCallback()
	stopTicker := startLabelTicker(progress, "Unmounting ISO")
	cleanup()
	stopTicker()
	if onProgress != nil {
		onProgress()
	}
	if onPhase != nil {
		onPhase()
	}
	if onDetail != nil {
		onDetail()
	}
	progress.FinishDetail()
	progress.FinishPhase()
	progress.FinishGroup()
	logger.S().Info("Unmount complete")
	return nil
}
