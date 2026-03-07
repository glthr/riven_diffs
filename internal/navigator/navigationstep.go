package navigator

func (iv *ImageViewer) nextImage() {
	images := iv.getCurrentImages()
	if iv.state.ViewMode == "originals" {
		if iv.state.OriginalsCurrentIndex < len(images)-1 {
			iv.state.OriginalsCurrentIndex++
		}
	} else {
		if iv.state.DiffsCurrentIndex < len(images)-1 {
			iv.state.DiffsCurrentIndex++
		}
	}
}

func (iv *ImageViewer) prevImage() {
	if iv.state.ViewMode == "originals" {
		if iv.state.OriginalsCurrentIndex > 0 {
			iv.state.OriginalsCurrentIndex--
		}
	} else {
		if iv.state.DiffsCurrentIndex > 0 {
			iv.state.DiffsCurrentIndex--
		}
	}
}

func (iv *ImageViewer) setCurrentIndex(index int) {
	images := iv.getCurrentImages()
	if index >= 0 && index < len(images) {
		if iv.state.ViewMode == "originals" {
			iv.state.OriginalsCurrentIndex = index
		} else {
			iv.state.DiffsCurrentIndex = index
		}
	}
}

func (iv *ImageViewer) findImageIndex(filename string) int {
	images := iv.getCurrentImages()
	for i, img := range images {
		if img == filename {
			return i
		}
	}
	return -1
}

func (iv *ImageViewer) switchViewMode(mode string) {
	if mode == "diffs" || mode == "originals" {
		iv.state.ViewMode = mode
	}
}
