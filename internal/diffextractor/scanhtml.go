package diffextractor

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var imageFilenamePattern = regexp.MustCompile(`class="image-filename">([^<]+)<`)

func findHTMLFiles(htmlDir string) ([]string, error) {
	var htmlFiles []string
	err := filepath.Walk(htmlDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(strings.ToLower(path), ".html") {
			if filepath.Base(path) != "index.html" {
				htmlFiles = append(htmlFiles, path)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error walking directory: %w", err)
	}
	return htmlFiles, nil
}

func extractImageNamesFromHTML(content string) []string {
	matches := imageFilenamePattern.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	var names []string
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		name := strings.TrimSpace(match[1])
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names
}
