package navigator

import (
	"encoding/json"
	"log"
	"net/http"
)

func (iv *ImageViewer) handleBookmarks(w http.ResponseWriter, r *http.Request) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	bookmarks, err := iv.db.GetBookmarksForUser(user.ID, iv.state.ViewMode)
	if err != nil {
		log.Printf("Error getting bookmarks for user %d: %v", user.ID, err)
		http.Error(w, "Error getting bookmarks", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"bookmarks": bookmarks,
	})
}

func (iv *ImageViewer) handleCheckBookmark(w http.ResponseWriter, r *http.Request) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	filename := r.URL.Query().Get("filename")
	if filename == "" {
		http.Error(w, "Filename parameter is required", http.StatusBadRequest)
		return
	}

	bookmark, err := iv.db.GetBookmarkDetails(user.ID, filename, iv.state.ViewMode)
	if err != nil {
		log.Printf("Error checking bookmark status: %v", err)
		http.Error(w, "Error checking bookmark", http.StatusInternalServerError)
		return
	}

	isBookmarked := bookmark != nil
	response := map[string]interface{}{
		"is_bookmarked": isBookmarked,
	}

	if isBookmarked {
		response["reason"] = bookmark.Reason
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
