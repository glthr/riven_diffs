package navigator

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (iv *ImageViewer) serveImage(w http.ResponseWriter, r *http.Request) {
	filename := strings.TrimPrefix(r.URL.Path, "/image/")
	if filename == "" {
		http.Error(w, "No filename provided", http.StatusBadRequest)
		return
	}

	// Security check - ensure filename doesn't contain path traversal
	if strings.Contains(filename, "..") {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	// Additional security: ensure the path doesn't try to escape the base directory
	cleanPath := filepath.Clean(filename)
	if strings.HasPrefix(cleanPath, "/") || strings.HasPrefix(cleanPath, "..") {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	var filePath string
	if iv.state.ViewMode == "originals" {
		filePath = filepath.Join(iv.originalDir, filename)
	} else {
		filePath = filepath.Join(iv.diffDir, filename)
	}

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.Error(w, "Image not found", http.StatusNotFound)
		return
	}

	// Set the content type and CORS headers for GIF generation
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	http.ServeFile(w, r, filePath)
}
