package diffextractor

import (
	"fmt"
	"os"
	"path/filepath"
)

func buildCardIndex(cardsDir string) (map[string]string, error) {
	if _, err := os.Stat(cardsDir); err != nil {
		return nil, fmt.Errorf("cards directory not found: %s", cardsDir)
	}

	index := make(map[string]string)
	err := filepath.Walk(cardsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if filepath.Ext(info.Name()) == ".CARD" {
			index[info.Name()] = path
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error scanning cards: %w", err)
	}
	return index, nil
}
