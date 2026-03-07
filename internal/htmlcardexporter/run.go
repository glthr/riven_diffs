package htmlcardexporter

import (
	"fmt"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/processor"
)

func Run(args []string) error {
	_, cleanup, err := logger.Setup("html")
	if err != nil {
		return fmt.Errorf("error initializing logs: %w", err)
	}
	defer cleanup()

	if len(args) < 1 {
		logger.S().Error("Usage: htmlcardexporter <CARD_file>")
		logger.S().Error("       htmlcardexporter --batch <directory>")
		logger.S().Error("Example: htmlcardexporter output/assets/go_a_Data/0000_00_CARD_1.CARD")
		logger.S().Error("Example: htmlcardexporter --batch output/assets")
		return fmt.Errorf("missing arguments")
	}

	proc := processor.NewProcessor()

	if args[0] == "--batch" {
		if len(args) != 2 {
			logger.S().Error("Usage: htmlcardexporter --batch <directory>")
			return fmt.Errorf("invalid batch arguments")
		}
		return runBatch(proc, args[1])
	}

	if len(args) != 1 {
		logger.S().Error("Usage: htmlcardexporter <CARD_file>")
		return fmt.Errorf("invalid arguments")
	}

	return runSingle(proc, args[0])
}
