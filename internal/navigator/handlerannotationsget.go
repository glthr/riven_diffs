package navigator

import (
	"encoding/json"
	"log"
	"net/http"
)

func (iv *ImageViewer) handleGetAnnotations(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("filename")
	if filename == "" {
		http.Error(w, "filename parameter required", http.StatusBadRequest)
		return
	}

	annotations, err := iv.db.GetAnnotationsForImage(filename, iv.state.ViewMode)
	if err != nil {
		log.Printf("Error getting annotations: %v", err)
		http.Error(w, "Error getting annotations", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(annotations)
}
