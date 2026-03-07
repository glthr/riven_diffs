package mohawkextractor

import (
	"fmt"

	"mhk_extractor/internal/archive"
	"mhk_extractor/internal/cli"
	"mhk_extractor/internal/processor"
)

func Run(args []string) error {
	parseResult, err := cli.ParseArguments(args)
	if err != nil {
		cli.PrintUsage("mohawkextractor")
		return err
	}

	mohawkArchive, err := archive.CreateMohawkArchive(parseResult.ArchiveFile)
	if err != nil {
		return fmt.Errorf("could not open '%s': %w", parseResult.ArchiveFile, err)
	}

	if mohawkArchive == nil {
		return fmt.Errorf("'%s' is not a valid Mohawk archive", parseResult.ArchiveFile)
	}

	defer archive.CloseArchive(mohawkArchive)

	proc := processor.NewProcessor()

	if parseResult.TagStr != "" && parseResult.IDStr != "" {
		if err := extractSpecific(proc, mohawkArchive, parseResult); err != nil {
			return err
		}
		return nil
	}

	if parseResult.DoConversion {
		extractAllWithConversion(proc, mohawkArchive, parseResult)
	} else {
		extractAllRaw(proc, mohawkArchive, parseResult)
	}

	generateHTMLTables(proc)

	fmt.Println("Extraction complete!")
	return nil
}
