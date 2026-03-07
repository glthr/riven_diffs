package navigator

import (
	"fmt"
	"log"
)

func handleRefresh(args []string, diffDir, originalDir string) bool {
	if len(args) < 1 || args[0] != "--refresh" {
		return false
	}

	fmt.Println("Refreshing image index (preserving annotations)...")

	// Create viewer with existing database
	viewer, err := NewImageViewer(diffDir, originalDir)
	if err != nil {
		log.Fatalf("Failed to create image viewer: %v", err)
	}

	// Refresh the image lists
	if err := viewer.refreshImages(); err != nil {
		log.Fatalf("Failed to refresh images: %v", err)
	}

	fmt.Printf("Image refresh complete!\n")
	fmt.Printf("Found %d diff images in %s\n", len(viewer.diffImages), diffDir)
	fmt.Printf("Found %d original images in %s\n", len(viewer.originalImages), originalDir)
	return true
}
