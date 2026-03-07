package navigator

import "os"

func resolveDirs() (string, string) {
	diffDir := os.Getenv("DIFF_DIR")
	if diffDir == "" {
		diffDir = "output/diffs"
	}

	originalDir := os.Getenv("ORIGINAL_DIR")
	if originalDir == "" {
		originalDir = "output/assets"
	}

	return diffDir, originalDir
}
