package navigator

import (
	"fmt"
	"log"
	"net/http"
)

func (iv *ImageViewer) serveHTML(w http.ResponseWriter, r *http.Request) {
	user := iv.resolveRequestUser(r)
	restore := iv.withCurrentUser(user)
	defer restore()

	tmpl, err := iv.parseViewerTemplate()
	if err != nil {
		log.Printf("Template parsing error: %v", err)
		log.Printf("Template file not found and no fallback template available")
		http.Error(w, "Template not available", http.StatusInternalServerError)
		return
	}

	currentImage, currentIndex := iv.resolveCurrentImage(user.ID)
	originalImages, isDiffImage := iv.resolveOriginalImages(currentImage)
	data := iv.buildTemplateData(currentImage, currentIndex, originalImages, isDiffImage)

	w.Header().Set("Content-Type", "text/html")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, fmt.Sprintf("Template execution failed: %v", err), http.StatusInternalServerError)
	}
}
