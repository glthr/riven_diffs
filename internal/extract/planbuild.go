package extract

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type archivePlan struct {
	Path      string
	BaseName  string
	StepCount int
	OutputDir string
}

func buildArchivePlans(mhkPaths []string, outputDir string, doConvert bool, includeCleanup bool) ([]archivePlan, int, error) {
	var plans []archivePlan
	globalSteps := 0

	for _, mhkPath := range mhkPaths {
		baseName := strings.TrimSuffix(filepath.Base(mhkPath), filepath.Ext(mhkPath))
		destDir := filepath.Join(outputDir, baseName)
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return nil, 0, fmt.Errorf("error creating directory '%s': %w", destDir, err)
		}

		counts, err := countArchiveSteps(mhkPath, doConvert)
		if err != nil {
			return nil, 0, fmt.Errorf("error reading '%s': %w", mhkPath, err)
		}

		stepCount := counts.TotalFiles
		if doConvert {
			stepCount += counts.FirstPass
		}
		globalSteps += stepCount
		plans = append(plans, archivePlan{
			Path:      mhkPath,
			BaseName:  baseName,
			StepCount: stepCount,
			OutputDir: destDir,
		})
	}

	if includeCleanup {
		globalSteps++
	}
	return plans, globalSteps, nil
}
