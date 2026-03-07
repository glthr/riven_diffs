package navigator

import (
	"log"
	"strings"
)

func (iv *ImageViewer) resolveCurrentImage(userID int) (string, int) {
	currentIndex, err := iv.getEffectiveCurrentIndex(userID)
	if err != nil {
		log.Printf("Error getting effective current index for user %d: %v", userID, err)
		currentIndex = 0 // fallback to first image
	}

	currentImage := iv.getCurrentImage()
	if currentIndex < len(iv.getCurrentImages()) {
		currentImage = iv.getCurrentImages()[currentIndex]
	}

	// CRITICAL: Ensure we never display an original image as the main image in diff mode
	// If current image contains "_original_", find the next valid diff image
	if iv.state.ViewMode == "diffs" && (strings.Contains(currentImage, "_original_1") || strings.Contains(currentImage, "_original_2")) {
		validImages := iv.getCurrentImages()
		for i, img := range validImages {
			if !strings.Contains(img, "_original_1") && !strings.Contains(img, "_original_2") {
				currentImage = img
				currentIndex = i
				if err := iv.updateUserCurrentIndex(userID, i); err != nil {
					log.Printf("Error updating user current index to valid image: %v", err)
				}
				break
			}
		}
	}

	return currentImage, currentIndex
}
