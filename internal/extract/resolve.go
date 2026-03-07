package extract

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// resolveMHKFiles returns all MHK file paths from the given source, along with
// an optional cleanup function to unmount any ISO(s) that were mounted.
//
// sourcePath can be:
//   - a directory directly containing .MHK files
//   - a directory containing a "Data" subdirectory with .MHK files (mounted DVD)
//   - a single .iso file (DVD)
//   - a directory containing .iso files (multi-CD or DVD set)
func resolveMHKFiles(sourcePath string) ([]string, func(), error) {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return nil, nil, fmt.Errorf("source path not found: %w", err)
	}

	if info.IsDir() {
		// Case 1: directory directly contains MHK files
		if hasMHKFiles(sourcePath) {
			files, err := findMHKFilesRecursive(sourcePath)
			return files, nil, err
		}
		// Case 2: DVD layout – directory has a Data/ subdirectory with MHK files
		dataDir := filepath.Join(sourcePath, "Data")
		if hasMHKFiles(dataDir) {
			files, err := findMHKFilesRecursive(dataDir)
			return files, nil, err
		}
		// Case 3: directory contains ISO files (multi-CD set or single DVD ISO)
		isoFiles, err := findISOFiles(sourcePath)
		if err != nil {
			return nil, nil, fmt.Errorf("error scanning for ISO files: %w", err)
		}
		if len(isoFiles) == 0 {
			return nil, nil, fmt.Errorf("no .MHK files or ISO files found in %s", sourcePath)
		}
		return mountAndCollectAll(isoFiles)
	}

	// Single ISO file
	if strings.EqualFold(filepath.Ext(sourcePath), ".iso") {
		return mountAndCollectAll([]string{sourcePath})
	}

	return nil, nil, fmt.Errorf("unsupported source path: %s", sourcePath)
}

// findISOFiles returns all .iso files (case-insensitive) directly inside dir.
func findISOFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var isos []string
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".iso") {
			isos = append(isos, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(isos)
	return isos, nil
}

// mountAndCollectAll mounts each ISO, collects MHK files recursively from each,
// and returns all paths with a combined cleanup that unmounts every disc.
func mountAndCollectAll(isoPaths []string) ([]string, func(), error) {
	var allFiles []string
	var cleanups []func()

	for _, isoPath := range isoPaths {
		root, cleanup, err := mountISO(isoPath)
		if err != nil {
			for _, c := range cleanups {
				c()
			}
			return nil, nil, fmt.Errorf("failed to mount %s: %w", filepath.Base(isoPath), err)
		}
		if cleanup != nil {
			cleanups = append(cleanups, cleanup)
		}

		files, err := findMHKFilesRecursive(root)
		if err != nil {
			for _, c := range cleanups {
				c()
			}
			return nil, nil, fmt.Errorf("error scanning %s: %w", filepath.Base(isoPath), err)
		}
		allFiles = append(allFiles, files...)
	}

	if len(allFiles) == 0 {
		for _, c := range cleanups {
			c()
		}
		return nil, nil, fmt.Errorf("no .MHK files found in any of the provided ISO(s)")
	}

	var combined func()
	if len(cleanups) > 0 {
		combined = func() {
			for _, c := range cleanups {
				c()
			}
		}
	}

	sort.Strings(allFiles)
	return allFiles, combined, nil
}

// mountISO mounts a single ISO file and returns the mount root directory and a
// cleanup function. The implementation is platform-specific.
func mountISO(isoPath string) (string, func(), error) {
	switch runtime.GOOS {
	case "darwin":
		return mountISODarwin(isoPath)
	case "windows":
		return mountISOWindows(isoPath)
	default:
		return "", nil, fmt.Errorf(
			"ISO mounting is not supported on %s; mount the ISO manually and pass the mounted directory path",
			runtime.GOOS,
		)
	}
}

func mountISODarwin(isoPath string) (string, func(), error) {
	// Use a per-ISO mount point so multiple discs can be mounted simultaneously.
	mountPoint := "/tmp/riven_mount_" + sanitizeName(filepath.Base(isoPath))
	if err := os.MkdirAll(mountPoint, 0755); err != nil {
		return "", nil, fmt.Errorf("failed to create mount point: %w", err)
	}
	cmd := exec.Command("hdiutil", "attach", isoPath, "-mountpoint", mountPoint, "-readonly")
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return "", nil, fmt.Errorf("failed to mount ISO: %w", err)
	}
	cleanup := func() {
		_ = exec.Command("hdiutil", "detach", mountPoint).Run()
	}
	return mountPoint, cleanup, nil
}

func mountISOWindows(isoPath string) (string, func(), error) {
	absPath, err := filepath.Abs(isoPath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to resolve ISO path: %w", err)
	}
	// PowerShell single-quoted strings do not interpret backslashes as escapes,
	// so a Windows path like C:\foo\bar.iso is safe here.
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command",
		fmt.Sprintf("(Mount-DiskImage -ImagePath '%s' -PassThru | Get-Volume).DriveLetter", absPath))
	out, err := cmd.Output()
	if err != nil {
		return "", nil, fmt.Errorf("failed to mount ISO: %w", err)
	}
	driveLetter := strings.TrimSpace(string(out))
	if driveLetter == "" {
		return "", nil, fmt.Errorf("could not determine drive letter for %s", filepath.Base(isoPath))
	}
	mountRoot := driveLetter + `:\`
	cleanup := func() {
		_ = exec.Command("powershell.exe", "-NoProfile", "-Command",
			fmt.Sprintf("Dismount-DiskImage -ImagePath '%s'", absPath)).Run()
	}
	return mountRoot, cleanup, nil
}

// findMHKFilesRecursive walks dir and returns all files whose extension is .MHK
// (case-insensitive), sorted alphabetically.
func findMHKFilesRecursive(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip inaccessible paths
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".mhk") {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

// sanitizeName replaces path-separator characters so a filename can be used as
// a directory component.
func sanitizeName(name string) string {
	return strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' {
			return '_'
		}
		return r
	}, name)
}

func hasMHKFiles(dir string) bool {
	files, _ := findMHKFilesRecursive(dir)
	return len(files) > 0
}
