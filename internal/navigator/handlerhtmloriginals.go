package navigator

import (
	"os"
	"path/filepath"
	"strings"
)

func (iv *ImageViewer) resolveOriginalImages(currentImage string) ([]string, bool) {
	var originalImages []string
	isDiffImage := strings.Contains(currentImage, "_diff_") && !strings.Contains(currentImage, "_original_")

	if isDiffImage && iv.state.ViewMode == "diffs" {
		baseFilename := strings.TrimSuffix(currentImage, ".png")
		original1 := baseFilename + "_original_1.png"
		original2 := baseFilename + "_original_2.png"

		original1Path := filepath.Join(iv.diffDir, original1)
		original2Path := filepath.Join(iv.diffDir, original2)

		if _, err := os.Stat(original1Path); err == nil {
			originalImages = append(originalImages, original1)
		}
		if _, err := os.Stat(original2Path); err == nil {
			originalImages = append(originalImages, original2)
		}
	}

	return originalImages, isDiffImage
}
