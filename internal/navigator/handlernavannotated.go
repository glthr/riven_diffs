package navigator

import (
	"log"
	"net/http"
)

func (iv *ImageViewer) handleNextAnnotated(w http.ResponseWriter, r *http.Request) {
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

	// Get annotated images for current view mode
	annotatedImages, err := iv.db.GetAnnotatedImages(iv.state.ViewMode)
	if err != nil {
		log.Printf("Error getting annotated images: %v", err)
		http.Error(w, "Error getting annotated images", http.StatusInternalServerError)
		return
	}

	if len(annotatedImages) == 0 {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Find next annotated image after current index
	allImages := iv.getCurrentImages()
	for i := currentIndex + 1; i < len(allImages); i++ {
		for _, annotatedImage := range annotatedImages {
			if allImages[i] == annotatedImage {
				if err := iv.updateUserCurrentIndex(user.ID, i); err != nil {
					log.Printf("Error updating user current index: %v", err)
					http.Error(w, "Error updating state", http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusOK)
				return
			}
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (iv *ImageViewer) handlePrevAnnotated(w http.ResponseWriter, r *http.Request) {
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

	// Get annotated images for current view mode
	annotatedImages, err := iv.db.GetAnnotatedImages(iv.state.ViewMode)
	if err != nil {
		log.Printf("Error getting annotated images: %v", err)
		http.Error(w, "Error getting annotated images", http.StatusInternalServerError)
		return
	}

	if len(annotatedImages) == 0 {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Find previous annotated image before current index
	allImages := iv.getCurrentImages()
	for i := currentIndex - 1; i >= 0; i-- {
		for _, annotatedImage := range annotatedImages {
			if allImages[i] == annotatedImage {
				if err := iv.updateUserCurrentIndex(user.ID, i); err != nil {
					log.Printf("Error updating user current index: %v", err)
					http.Error(w, "Error updating state", http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusOK)
				return
			}
		}
	}

	w.WriteHeader(http.StatusOK)
}
