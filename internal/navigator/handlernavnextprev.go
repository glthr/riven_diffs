package navigator

import (
	"log"
	"net/http"
)

func (iv *ImageViewer) handleNext(w http.ResponseWriter, r *http.Request) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	currentIndex, err := iv.getEffectiveCurrentIndex(user.ID)
	if err != nil {
		log.Printf("Error getting current index: %v", err)
		http.Error(w, "Error getting current state", http.StatusInternalServerError)
		return
	}

	if currentIndex < len(iv.getCurrentImages())-1 {
		newIndex := currentIndex + 1
		if err := iv.updateUserCurrentIndex(user.ID, newIndex); err != nil {
			log.Printf("Error updating user current index: %v", err)
			http.Error(w, "Error updating state", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (iv *ImageViewer) handlePrev(w http.ResponseWriter, r *http.Request) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	currentIndex, err := iv.getEffectiveCurrentIndex(user.ID)
	if err != nil {
		log.Printf("Error getting current index: %v", err)
		http.Error(w, "Error getting current state", http.StatusInternalServerError)
		return
	}

	if currentIndex > 0 {
		newIndex := currentIndex - 1
		if err := iv.updateUserCurrentIndex(user.ID, newIndex); err != nil {
			log.Printf("Error updating user current index: %v", err)
			http.Error(w, "Error updating state", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}
