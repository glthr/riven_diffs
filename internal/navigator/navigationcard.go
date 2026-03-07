package navigator

func (iv *ImageViewer) findNextCardIndex(currentIndex int) int {
	images := iv.getCurrentImages()
	if currentIndex >= len(images)-1 {
		return -1
	}

	currentImage := images[currentIndex]
	currentInfo := parseImageFilename(currentImage)

	for i := currentIndex + 1; i < len(images); i++ {
		imageInfo := parseImageFilename(images[i])

		if imageInfo.StackName != currentInfo.StackName || imageInfo.CardID != currentInfo.CardID {
			return i
		}
	}

	return -1
}

func (iv *ImageViewer) findPrevCardIndex(currentIndex int) int {
	images := iv.getCurrentImages()
	if currentIndex <= 0 {
		return -1
	}

	currentImage := images[currentIndex]
	currentInfo := parseImageFilename(currentImage)

	for i := currentIndex - 1; i >= 0; i-- {
		imageInfo := parseImageFilename(images[i])

		if imageInfo.StackName != currentInfo.StackName || imageInfo.CardID != currentInfo.CardID {
			return i
		}
	}

	return -1
}
