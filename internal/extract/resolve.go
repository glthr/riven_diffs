package extract

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func resolveDataDir(sourcePath string) (string, func(), error) {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return "", nil, fmt.Errorf("source path not found: %w", err)
	}

	if info.IsDir() {
		if hasMHKFiles(sourcePath) {
			return sourcePath, nil, nil
		}
		dataDir := filepath.Join(sourcePath, "Data")
		if hasMHKFiles(dataDir) {
			return dataDir, nil, nil
		}
		return "", nil, fmt.Errorf("no .MHK files found in %s or %s", sourcePath, dataDir)
	}

	if strings.HasSuffix(strings.ToLower(sourcePath), ".iso") {
		if runtime.GOOS != "darwin" {
			return "", nil, fmt.Errorf("ISO mounting is only supported on macOS; mount the ISO and pass the mounted path")
		}
		mountPoint := "/tmp/riven_mount"
		if err := os.MkdirAll(mountPoint, 0755); err != nil {
			return "", nil, fmt.Errorf("failed to create mount point: %w", err)
		}
		cmd := exec.Command("hdiutil", "attach", sourcePath, "-mountpoint", mountPoint, "-readonly")
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		if err := cmd.Run(); err != nil {
			return "", nil, fmt.Errorf("failed to mount ISO: %w", err)
		}
		dataDir := filepath.Join(mountPoint, "Data")
		if !hasMHKFiles(dataDir) {
			_ = exec.Command("hdiutil", "detach", mountPoint).Run()
			return "", nil, fmt.Errorf("no .MHK files found in mounted ISO at %s", dataDir)
		}
		cleanup := func() {
			_ = exec.Command("hdiutil", "detach", mountPoint).Run()
		}
		return dataDir, cleanup, nil
	}

	return "", nil, fmt.Errorf("unsupported source path: %s", sourcePath)
}

func hasMHKFiles(dir string) bool {
	matches, err := filepath.Glob(filepath.Join(dir, "*.MHK"))
	if err != nil {
		return false
	}
	return len(matches) > 0
}
