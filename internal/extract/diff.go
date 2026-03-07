package extract

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"

	"mhk_extractor/internal/logger"
)

func runDiffExtractor(outputDir string) error {
	if _, err := exec.LookPath("go"); err != nil {
		return fmt.Errorf("go executable not found in PATH")
	}

	if err := os.MkdirAll("bin", 0755); err != nil {
		return fmt.Errorf("failed to create bin directory: %w", err)
	}

	binExt := ""
	if runtime.GOOS == "windows" {
		binExt = ".exe"
	}
	binPath := filepath.Join("bin", "diffextractor"+binExt)

	if _, err := os.Stat(binPath); os.IsNotExist(err) {
		buildCmd := exec.Command("go", "build", "-o", binPath, "./cmd/diffextractor")
		buildCmd.Stdout = os.Stdout
		buildCmd.Stderr = os.Stderr
		if err := buildCmd.Run(); err != nil {
			return fmt.Errorf("failed to build diff extractor: %w", err)
		}
	}

	logger.S().Infof("Running diff extractor on %s", outputDir)
	stopSpinner := startLoadingSpinner(os.Stderr, "Generating diffs...")
	defer stopSpinner()
	cmd := exec.Command(binPath, outputDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func startLoadingSpinner(writer io.Writer, label string) func() {
	if writer == nil {
		return func() {}
	}

	spin := spinner.New(spinner.WithSpinner(spinner.Line))
	ticker := time.NewTicker(spin.Spinner.FPS)
	done := make(chan struct{})
	var once sync.Once

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-done:
				fmt.Fprint(writer, "\r\033[K")
				return
			case <-ticker.C:
				spin, _ = spin.Update(spin.Tick())
				fmt.Fprintf(writer, "\r%s %s", spin.View(), label)
			}
		}
	}()

	return func() {
		once.Do(func() {
			close(done)
		})
	}
}
