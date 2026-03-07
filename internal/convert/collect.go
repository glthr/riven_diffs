package convert

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func collectTBMPFiles(ctx context.Context, assetsDir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(assetsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		name := strings.ToLower(d.Name())
		if !strings.HasSuffix(name, ".bin") {
			return nil
		}
		if !strings.Contains(name, "_tbmp_") {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan assets: %w", err)
	}
	return files, nil
}
