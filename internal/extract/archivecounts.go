package extract

import (
	"fmt"

	"mhk_extractor/internal/archive"
	"mhk_extractor/internal/cli"
)

type archiveCounts struct {
	TotalFiles int
	FirstPass  int
}

func countArchiveSteps(mhkPath string, doConversion bool) (archiveCounts, error) {
	mohawkArchive, err := archive.CreateMohawkArchive(mhkPath)
	if err != nil {
		return archiveCounts{}, err
	}
	if mohawkArchive == nil {
		return archiveCounts{}, fmt.Errorf("'%s' is not a valid Mohawk archive", mhkPath)
	}
	defer archive.CloseArchive(mohawkArchive)

	var counts archiveCounts
	var hsptTag uint32
	var plstTag uint32
	var tbmpTag uint32
	if doConversion {
		hsptTag = cli.ConvertTagStringToUint32("HSPT")
		plstTag = cli.ConvertTagStringToUint32("PLST")
		tbmpTag = cli.ConvertTagStringToUint32("tBMP")
	}

	output := archive.GetNextFile(mohawkArchive)
	for output.Stream != nil {
		counts.TotalFiles++
		if doConversion && (output.Tag == hsptTag || output.Tag == plstTag || output.Tag == tbmpTag) {
			counts.FirstPass++
		}
		output = archive.GetNextFile(mohawkArchive)
	}

	return counts, nil
}
