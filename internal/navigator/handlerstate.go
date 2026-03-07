package navigator

import (
	"encoding/json"
	"log"
	"net/http"
)

func (iv *ImageViewer) handleGetCurrentState(w http.ResponseWriter, r *http.Request) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	currentImage, currentIndex := iv.resolveCurrentImage(user.ID)
	originalImages, isDiffImage := iv.resolveOriginalImages(currentImage)

	response := struct {
		CurrentImage   string   `json:"current_image"`
		CurrentIndex   int      `json:"current_index"`
		TotalImages    int      `json:"total_images"`
		ViewMode       string   `json:"view_mode"`
		OriginalImages []string `json:"original_images"`
		IsDiffImage    bool     `json:"is_diff_image"`
	}{
		CurrentImage:   currentImage,
		CurrentIndex:   currentIndex,
		TotalImages:    len(iv.getCurrentImages()),
		ViewMode:       iv.state.ViewMode,
		OriginalImages: originalImages,
		IsDiffImage:    isDiffImage,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
