package htmlcardexporter

import (
	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/processor"
)

func runBatch(proc *processor.Processor, dir string) error {
	logger.S().Infof("Starting HTML batch generation: %s", dir)
	configureOutputRoots(proc, dir)
	if err := processAllCARDsInDirectory(proc, dir); err != nil {
		logger.S().Errorf("Error in batch processing: %v", err)
		return err
	}
	logger.S().Info("Batch HTML export completed successfully!")
	return nil
}
