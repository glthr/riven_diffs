package extract

import (
	"context"

	"mhk_extractor/internal/convert"
	"mhk_extractor/internal/logger"
)

func runConvertStep(ctx context.Context, cancel func(), assetsDir string, outputDir string) error {
	logger.S().Info("Starting PNG conversion step")
	return convert.Run(ctx, cancel, assetsDir, outputDir)
}
