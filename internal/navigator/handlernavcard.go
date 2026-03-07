package navigator

import (
	"log"
	"net/http"
)

func (iv *ImageViewer) handleNextCard(w http.ResponseWriter, r *http.Request) {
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

	nextCardIndex := iv.findNextCardIndex(currentIndex)
	if nextCardIndex != -1 {
		if err := iv.updateUserCurrentIndex(user.ID, nextCardIndex); err != nil {
			log.Printf("Error updating user current index: %v", err)
			http.Error(w, "Error updating state", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (iv *ImageViewer) handlePrevCard(w http.ResponseWriter, r *http.Request) {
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

	prevCardIndex := iv.findPrevCardIndex(currentIndex)
	if prevCardIndex != -1 {
		if err := iv.updateUserCurrentIndex(user.ID, prevCardIndex); err != nil {
			log.Printf("Error updating user current index: %v", err)
			http.Error(w, "Error updating state", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}
