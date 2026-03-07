package navigator

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"
)

func (iv *ImageViewer) handleGetComments(w http.ResponseWriter, r *http.Request, annotationID int) {
	comments, err := iv.db.GetCommentsForAnnotation(annotationID)
	if err != nil {
		log.Printf("Error getting comments: %v", err)
		http.Error(w, "Error getting comments", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}

func (iv *ImageViewer) handleAddComment(w http.ResponseWriter, r *http.Request, annotationID int) {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	// Parse multipart form
	err = r.ParseMultipartForm(10 << 20) // 10 MB limit
	if err != nil {
		log.Printf("Error parsing multipart form: %v", err)
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	commentText := r.FormValue("comment")
	if commentText == "" {
		http.Error(w, "Comment text required", http.StatusBadRequest)
		return
	}

	comment := &Comment{
		AnnotationID: annotationID,
		UserID:       user.ID,
		Comment:      commentText,
		CreatedAt:    time.Now(),
	}

	// Handle image upload if present
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()

		// Validate file type
		if !isValidImageType(header.Header.Get("Content-Type")) {
			http.Error(w, "Invalid image type", http.StatusBadRequest)
			return
		}

		// Read file data
		imageData, err := io.ReadAll(file)
		if err != nil {
			log.Printf("Error reading image data: %v", err)
			http.Error(w, "Error reading image", http.StatusInternalServerError)
			return
		}

		comment.ImageData = imageData
		comment.ImageFilename = header.Filename
		comment.ImageContentType = header.Header.Get("Content-Type")
	}

	if err := iv.db.AddComment(comment); err != nil {
		log.Printf("Error adding comment: %v", err)
		http.Error(w, "Error adding comment", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comment)
}
