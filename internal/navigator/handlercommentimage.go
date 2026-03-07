package navigator

import (
	"log"
	"net/http"
	"strconv"
	"strings"
)

func (iv *ImageViewer) handleCommentImage(w http.ResponseWriter, r *http.Request) {
	// Extract comment ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/comment-image/")
	commentID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	// Get comment data from database
	imageData, contentType, err := iv.db.GetCommentImage(commentID)

	if err != nil {
		log.Printf("Error getting comment image: %v", err)
		http.Error(w, "Image not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=3600") // Cache for 1 hour
	w.Write(imageData)
}
