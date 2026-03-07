package navigator

import (
	"encoding/json"
	"log"
	"net/http"
)

func (iv *ImageViewer) handleSwitchMode(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Mode string `json:"mode"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.Mode != "diffs" && request.Mode != "originals" {
		http.Error(w, "Invalid mode", http.StatusBadRequest)
		return
	}

	// Get current user
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	// Store current index for current mode before switching
	currentIndex, err := iv.getEffectiveCurrentIndex(user.ID)
	if err != nil {
		log.Printf("Error getting current index: %v", err)
		currentIndex = 0
	}

	if err := iv.updateUserCurrentIndex(user.ID, currentIndex); err != nil {
		log.Printf("Error saving current index: %v", err)
	}

	// Switch the global view mode
	iv.state.ViewMode = request.Mode

	// Update user's index for the new mode (this will load their saved position in the new mode)
	_, err = iv.getEffectiveCurrentIndex(user.ID)
	if err != nil {
		log.Printf("Error getting effective current index after mode switch: %v", err)
	}

	w.WriteHeader(http.StatusOK)
}
