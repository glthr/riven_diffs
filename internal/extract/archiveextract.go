package extract

import (
	"context"
	"fmt"
	"os"

	"mhk_extractor/internal/archive"
	"mhk_extractor/internal/cli"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/progressbar"
)

func extractArchive(ctx context.Context, proc *processor.Processor, progress *progressbar.ExtractionProgress, mhkPath, destDir string, doConversion, fileTableIndex, fileTableFlags bool, onProgress func()) error {
	mohawkArchive, err := archive.CreateMohawkArchive(mhkPath)
	if err != nil {
		return fmt.Errorf("could not open '%s': %w", mhkPath, err)
	}
	if mohawkArchive == nil {
		return fmt.Errorf("'%s' is not a valid Mohawk archive", mhkPath)
	}
	defer archive.CloseArchive(mohawkArchive)

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := os.Chdir(destDir); err != nil {
		return err
	}
	defer func() {
		_ = os.Chdir(cwd)
	}()

	if doConversion {
		hsptTag := cli.ConvertTagStringToUint32("HSPT")
		plstTag := cli.ConvertTagStringToUint32("PLST")
		tbmpTag := cli.ConvertTagStringToUint32("tBMP")
		return processConvertedArchive(ctx, proc, progress, mohawkArchive, hsptTag, plstTag, tbmpTag, doConversion, fileTableIndex, fileTableFlags, onProgress)
	}
	return processRawArchive(ctx, proc, progress, mohawkArchive, doConversion, fileTableIndex, fileTableFlags, onProgress)
}
