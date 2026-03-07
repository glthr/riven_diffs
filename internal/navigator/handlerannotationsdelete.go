package navigator

import (
	"encoding/json"
	"log"
	"net/http"
)

func (iv *ImageViewer) handleDeleteAnnotation(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID int `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := iv.db.DeleteAnnotation(request.ID); err != nil {
		log.Printf("Error deleting annotation: %v", err)
		http.Error(w, "Error deleting annotation", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
