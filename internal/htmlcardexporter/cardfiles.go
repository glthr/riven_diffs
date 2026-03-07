package htmlcardexporter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func collectCardFiles(dir string) ([]string, error) {
	var cardFiles []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(strings.ToLower(path), ".card") {
			cardFiles = append(cardFiles, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error walking directory: %v", err)
	}
	return cardFiles, nil
}
