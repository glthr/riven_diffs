package navigator

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func (iv *ImageViewer) handleAddAnnotation(w http.ResponseWriter, r *http.Request) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	var request struct {
		Filename       string `json:"filename"`
		AnnotationType string `json:"annotation_type"`
		Coordinates    string `json:"coordinates"`
		Description    string `json:"description"`
		Color          string `json:"color"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	annotation := &Annotation{
		UserID:         user.ID,
		Filename:       request.Filename,
		ViewMode:       iv.state.ViewMode,
		AnnotationType: request.AnnotationType,
		Coordinates:    request.Coordinates,
		Description:    request.Description,
		Color:          request.Color,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := iv.db.AddAnnotation(annotation); err != nil {
		log.Printf("Error adding annotation: %v", err)
		http.Error(w, "Error adding annotation", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(annotation)
}

func (iv *ImageViewer) handleUpdateAnnotation(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID          int    `json:"id"`
		Coordinates string `json:"coordinates"`
		Description string `json:"description"`
		Color       string `json:"color"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	annotation := &Annotation{
		ID:          request.ID,
		Coordinates: request.Coordinates,
		Description: request.Description,
		Color:       request.Color,
		UpdatedAt:   time.Now(),
	}

	if err := iv.db.UpdateAnnotation(annotation); err != nil {
		log.Printf("Error updating annotation: %v", err)
		http.Error(w, "Error updating annotation", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(annotation)
}
