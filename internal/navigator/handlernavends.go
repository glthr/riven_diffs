package navigator

import (
	"log"
	"net/http"
)

func (iv *ImageViewer) handleGoToBeginning(w http.ResponseWriter, r *http.Request) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	if err := iv.updateUserCurrentIndex(user.ID, 0); err != nil {
		log.Printf("Error updating user current index: %v", err)
		http.Error(w, "Error updating state", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (iv *ImageViewer) handleGoToEnd(w http.ResponseWriter, r *http.Request) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	allImages := iv.getCurrentImages()
	endIndex := len(allImages) - 1
	if endIndex < 0 {
		endIndex = 0
	}

	if err := iv.updateUserCurrentIndex(user.ID, endIndex); err != nil {
		log.Printf("Error updating user current index: %v", err)
		http.Error(w, "Error updating state", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
