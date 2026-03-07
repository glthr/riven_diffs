package diffextractor

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var tBmpSuffixPattern = regexp.MustCompile(`tBMP_\d+_(.+)\.png$`)

func buildImageCache(imagesDir string) (map[string]string, error) {
	cache := make(map[string]string)
	if _, err := os.Stat(imagesDir); err != nil {
		return nil, fmt.Errorf("images directory not found: %s", imagesDir)
	}

	err := filepath.Walk(imagesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasSuffix(strings.ToLower(info.Name()), ".png") {
			cache[info.Name()] = path
			if derivedName := deriveImageName(info.Name()); derivedName != "" {
				if _, exists := cache[derivedName]; !exists {
					cache[derivedName] = path
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error scanning images: %w", err)
	}
	return cache, nil
}

func deriveImageName(filename string) string {
	match := tBmpSuffixPattern.FindStringSubmatch(filename)
	if len(match) < 2 {
		return ""
	}
	return match[1] + ".png"
}
