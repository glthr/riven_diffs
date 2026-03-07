package navigator

import "strings"

func (iv *ImageViewer) getCurrentImages() []string {
	if iv.state.ViewMode == "originals" {
		return iv.originalImages
	}
	return iv.diffImages
}

func (iv *ImageViewer) getCurrentImage() string {
	images := iv.getCurrentImages()
	var currentIndex int
	if iv.state.ViewMode == "originals" {
		currentIndex = iv.state.OriginalsCurrentIndex
	} else {
		currentIndex = iv.state.DiffsCurrentIndex
	}

	if len(images) == 0 {
		return ""
	}
	if currentIndex >= len(images) {
		currentIndex = len(images) - 1
	}
	if currentIndex < 0 {
		currentIndex = 0
	}

	currentImage := images[currentIndex]

	// CRITICAL: In diff mode, ensure we never return an original image
	// If we somehow get an original image, find the first valid diff image
	if iv.state.ViewMode == "diffs" && (strings.Contains(currentImage, "_original_1") || strings.Contains(currentImage, "_original_2")) {
		for i, img := range images {
			if !strings.Contains(img, "_original_1") && !strings.Contains(img, "_original_2") {
				// Update the index to point to the valid image
				iv.state.DiffsCurrentIndex = i
				return img
			}
		}
		// If we can't find any valid diff image, return empty (this shouldn't happen)
		return ""
	}

	return currentImage
}
