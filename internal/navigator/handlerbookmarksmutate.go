package navigator

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func (iv *ImageViewer) handleAddBookmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	var req struct {
		Filename string `json:"filename"`
		Reason   string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Filename == "" {
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	bookmark := &Bookmark{
		UserID:    user.ID,
		Filename:  req.Filename,
		ViewMode:  iv.state.ViewMode,
		Reason:    req.Reason,
		CreatedAt: time.Now(),
	}

	err = iv.db.AddBookmark(bookmark)
	if err != nil {
		log.Printf("Error adding bookmark: %v", err)
		http.Error(w, "Error adding bookmark", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

func (iv *ImageViewer) handleRemoveBookmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	var req struct {
		Filename string `json:"filename"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Filename == "" {
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	err = iv.db.RemoveBookmark(user.ID, req.Filename, iv.state.ViewMode)
	if err != nil {
		log.Printf("Error removing bookmark: %v", err)
		http.Error(w, "Error removing bookmark", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}
