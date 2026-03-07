package convert

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

func convertTBMPFile(path string, assetsDir string, outputDir string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	img, err := decodeTBMP(data)
	if err != nil {
		return err
	}

	relPath, err := filepath.Rel(assetsDir, path)
	if err != nil {
		return fmt.Errorf("resolve relative path: %w", err)
	}
	outPath := filepath.Join(outputDir, strings.TrimSuffix(relPath, ".bin")+".png")
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	outFile, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create png: %w", err)
	}
	defer outFile.Close()

	if err := png.Encode(outFile, img); err != nil {
		return fmt.Errorf("encode png: %w", err)
	}

	return nil
}
