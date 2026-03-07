package navigator

import "log"

func (iv *ImageViewer) getEffectiveCurrentIndex(userID int) (int, error) {
	viewMode := iv.state.ViewMode
	userIndex, err := iv.db.GetUserCurrentIndex(userID, viewMode)
	if err != nil {
		return 0, err
	}

	var maxIndex int
	if viewMode == "originals" {
		maxIndex = len(iv.originalImages) - 1
	} else {
		maxIndex = len(iv.diffImages) - 1
	}

	if userIndex > maxIndex {
		userIndex = maxIndex
	}
	if userIndex < 0 {
		userIndex = 0
	}

	if err := iv.db.SetUserCurrentIndex(userID, viewMode, userIndex); err != nil {
		log.Printf("Warning: Failed to save user state for user %d in mode %s: %v", userID, viewMode, err)
	}

	return userIndex, nil
}

func (iv *ImageViewer) updateUserCurrentIndex(userID int, newIndex int) error {
	viewMode := iv.state.ViewMode
	return iv.db.SetUserCurrentIndex(userID, viewMode, newIndex)
}
