package extract

import (
	"context"

	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
	"mhk_extractor/internal/types"
)

func processConvertedArchive(ctx context.Context, proc *processor.Processor, progress *progressbar.ExtractionProgress, mohawkArchive *types.Archive, hsptTag, plstTag, tbmpTag uint32, doConversion, fileTableIndex, fileTableFlags bool, onProgress func()) error {
	allFiles, firstPassFiles := collectArchiveFiles(mohawkArchive, hsptTag, plstTag, tbmpTag)
	if err := processFirstPass(ctx, proc, progress, firstPassFiles, doConversion, fileTableIndex, fileTableFlags, onProgress); err != nil {
		return err
	}
	if err := processSecondPass(ctx, proc, progress, allFiles, doConversion, fileTableIndex, fileTableFlags, onProgress); err != nil {
		return err
	}
	proc.ClearPerArchiveRegistries()
	return nil
}
