package navigator

import (
	"fmt"
	"log"
	"os"
)

func handleReindex(args []string, diffDir, originalDir string) bool {
	if len(args) < 1 || args[0] != "--reindex" {
		return false
	}

	fmt.Println("Reindexing image viewer...")

	// Remove database file to force fresh indexing
	dbFile := "navigator.db"
	if err := os.Remove(dbFile); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: Could not remove database file: %v", err)
	} else {
		fmt.Printf("Removed database file: %s\n", dbFile)
	}

	// Create new viewer to rebuild index
	viewer, err := NewImageViewer(diffDir, originalDir)
	if err != nil {
		log.Fatalf("Failed to reindex image viewer: %v", err)
	}

	fmt.Printf("Reindexing complete!\n")
	fmt.Printf("Found %d diff images in %s\n", len(viewer.diffImages), diffDir)
	fmt.Printf("Found %d original images in %s\n", len(viewer.originalImages), originalDir)
	fmt.Printf("Database recreated: %s\n", dbFile)
	return true
}
