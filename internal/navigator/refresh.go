package navigator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (iv *ImageViewer) refreshImages() error {
	fmt.Println("Refreshing image index...")

	oldDiffCount := len(iv.diffImages)
	oldOriginalCount := len(iv.originalImages)

	diffFiles, err := filepath.Glob(filepath.Join(iv.diffDir, "*.png"))
	if err != nil {
		return fmt.Errorf("failed to read diff images directory: %v", err)
	}

	var originalFiles []string
	err = filepath.Walk(iv.originalDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(strings.ToLower(info.Name()), ".png") {
			originalFiles = append(originalFiles, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to read original images directory: %v", err)
	}

	var newDiffImages []string
	for _, file := range diffFiles {
		filename := filepath.Base(file)
		if !strings.Contains(filename, "_original_1") && !strings.Contains(filename, "_original_2") {
			newDiffImages = append(newDiffImages, filename)
		}
	}

	newDiffImages = customImageSort(newDiffImages)

	newOriginalImages := make([]string, len(originalFiles))
	for i, file := range originalFiles {
		relPath, err := filepath.Rel(iv.originalDir, file)
		if err != nil {
			newOriginalImages[i] = filepath.Base(file)
		} else {
			newOriginalImages[i] = relPath
		}
	}

	newOriginalImages = customImageSort(newOriginalImages)

	iv.diffImages = newDiffImages
	iv.originalImages = newOriginalImages

	newDiffCount := len(iv.diffImages)
	newOriginalCount := len(iv.originalImages)

	if iv.state.DiffsCurrentIndex >= newDiffCount && newDiffCount > 0 {
		iv.state.DiffsCurrentIndex = newDiffCount - 1
	}
	if iv.state.OriginalsCurrentIndex >= newOriginalCount && newOriginalCount > 0 {
		iv.state.OriginalsCurrentIndex = newOriginalCount - 1
	}

	fmt.Printf("Image refresh complete!\n")
	fmt.Printf("Diff images: %d -> %d (+%d new)\n", oldDiffCount, newDiffCount, newDiffCount-oldDiffCount)
	fmt.Printf("Original images: %d -> %d (+%d new)\n", oldOriginalCount, newOriginalCount, newOriginalCount-oldOriginalCount)

	return nil
}
