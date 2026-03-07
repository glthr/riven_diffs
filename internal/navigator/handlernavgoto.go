package navigator

import (
	"encoding/json"
	"log"
	"net/http"
)

func (iv *ImageViewer) handleGoTo(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Filename string `json:"filename"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	// Find the index of the requested image
	targetIndex := iv.findImageIndex(request.Filename)
	if targetIndex == -1 {
		http.Error(w, "Image not found", http.StatusNotFound)
		return
	}

	// Update user's current index
	if err := iv.updateUserCurrentIndex(user.ID, targetIndex); err != nil {
		log.Printf("Error updating user current index: %v", err)
		http.Error(w, "Error updating state", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
