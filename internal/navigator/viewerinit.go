package navigator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/navigator/database"
)

func NewImageViewer(diffDir, originalDir string) (*ImageViewer, error) {
	// Get all PNG files from diff directory
	diffFiles, err := filepath.Glob(filepath.Join(diffDir, "*.png"))
	if err != nil {
		return nil, fmt.Errorf("failed to read diff images directory: %v", err)
	}

	// Get all PNG files from original directory (recursively)
	var originalFiles []string
	err = filepath.Walk(originalDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(strings.ToLower(info.Name()), ".png") {
			originalFiles = append(originalFiles, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to read original images directory: %v", err)
	}

	// Extract just the filenames for diff images, filtering out original images
	var diffImages []string
	for _, file := range diffFiles {
		filename := filepath.Base(file)
		// Skip original images (they should only appear above their corresponding diffs)
		if !strings.Contains(filename, "_original_1") && !strings.Contains(filename, "_original_2") {
			diffImages = append(diffImages, filename)
		}
	}

	// Apply custom sorting to diff images (by stack, card ID, diff ID)
	diffImages = customImageSort(diffImages)

	// For original images, store the relative path from the original directory
	originalImages := make([]string, len(originalFiles))
	for i, file := range originalFiles {
		relPath, err := filepath.Rel(originalDir, file)
		if err != nil {
			// Fallback to just the filename if relative path fails
			originalImages[i] = filepath.Base(file)
		} else {
			originalImages[i] = relPath
		}
	}

	// Apply custom sorting to original images as well
	originalImages = customImageSort(originalImages)

	// Initialize SQLite database with better concurrency settings
	db, err := database.Open("navigator.db?_journal_mode=WAL&_timeout=5000&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	state := &State{
		ViewMode:              "diffs", // Default to diffs
		DiffsCurrentIndex:     0,
		OriginalsCurrentIndex: 0,
	}

	viewer := &ImageViewer{
		diffImages:     diffImages,
		originalImages: originalImages,
		state:          state,
		db:             db,
		diffDir:        diffDir,
		originalDir:    originalDir,
	}

	return viewer, nil
}
