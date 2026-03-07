package extract

import "os"

func hasExtractedAssets(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.Name() == ".gitkeep" {
			continue
		}
		return true
	}
	return false
}
