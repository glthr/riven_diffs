package mohawkextractor

import (
	"fmt"

	"mhk_extractor/internal/archive"
	"mhk_extractor/internal/cli"
	"mhk_extractor/internal/processor"
	"mhk_extractor/internal/types"
)

func extractSpecific(proc *processor.Processor, mohawkArchive *types.Archive, parseResult *cli.ParseResult) error {
	tag := cli.ConvertTagStringToUint32(parseResult.TagStr)
	id, err := cli.ConvertIDStringToUint16(parseResult.IDStr)
	if err != nil {
		return fmt.Errorf("Invalid ID: %s", parseResult.IDStr)
	}

	output := archive.GetRawData(mohawkArchive, tag, id)
	if output.Stream != nil {
		proc.ProcessOutputStream(output, parseResult.DoConversion, parseResult.FileTableIndex, parseResult.FileTableFlags)
		return nil
	}

	return fmt.Errorf("Could not find specified data!")
}
