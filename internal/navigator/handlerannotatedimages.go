package navigator

import (
	"encoding/json"
	"log"
	"net/http"
)

func (iv *ImageViewer) handleGetAnnotatedImages(w http.ResponseWriter, r *http.Request) {
	annotatedImages, err := iv.db.GetAnnotatedImages(iv.state.ViewMode)
	if err != nil {
		log.Printf("Error getting annotated images: %v", err)
		http.Error(w, "Error getting annotated images", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"annotated_images": annotatedImages,
	})
}
