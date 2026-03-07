package extract

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"

	"mhk_extractor/internal/logger"
)

func runDiffExtractor(outputDir string) error {
	if _, err := exec.LookPath("go"); err != nil {
		return fmt.Errorf("go executable not found in PATH")
	}

	logger.S().Infof("Running diff extractor on %s", outputDir)
	stopSpinner := startLoadingSpinner(os.Stderr, "Generating diffs...")
	defer stopSpinner()
	cmd := exec.Command("go", "run", "./cmd/diffextractor", outputDir)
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
