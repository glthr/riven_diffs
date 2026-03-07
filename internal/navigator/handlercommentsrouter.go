package navigator

import (
	"net/http"
	"strconv"
	"strings"
)

func (iv *ImageViewer) handleAnnotationComments(w http.ResponseWriter, r *http.Request) {
	// Extract annotation ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/comments/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	annotationID, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "Invalid annotation ID", http.StatusBadRequest)
		return
	}

	if parts[1] == "comments" {
		switch r.Method {
		case "GET":
			iv.handleGetComments(w, r, annotationID)
		case "POST":
			iv.handleAddComment(w, r, annotationID)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	} else {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
	}
}
