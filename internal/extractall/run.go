package extractall

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/extract"
	"mhk_extractor/internal/htmlcardexporter"
	"mhk_extractor/internal/logger"
)

func Run(args []string) error {
	fs := flag.NewFlagSet("extractall", flag.ContinueOnError)
	extractFlag := fs.String("extract", "", "Path to Riven ISO file or mounted DVD directory")
	cardsFlag := fs.String("cards", "", "Path to Riven ISO file or mounted DVD directory (cards output)")
	convertFlag := fs.Bool("convert", false, "Convert extracted tBMP assets into PNG images")
	diffsFlag := fs.Bool("diffs", false, "Generate diff images (requires existing assets)")
	fullFlag := fs.Bool("full", false, "Run full pipeline (prompts for ISO path if needed)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *fullFlag {
		return runFullPipeline()
	}

	processName := "extractall"
	if *cardsFlag != "" && *extractFlag == "" && !*diffsFlag && !*convertFlag {
		processName = "cards"
	} else if *extractFlag != "" && *cardsFlag == "" && !*diffsFlag && !*convertFlag {
		processName = "extract"
	} else if *convertFlag && *extractFlag == "" && *cardsFlag == "" && !*diffsFlag {
		processName = "convert"
	} else if *diffsFlag && *extractFlag == "" && *cardsFlag == "" && !*convertFlag {
		processName = "diffs"
	} else if *cardsFlag != "" && *extractFlag != "" {
		processName = "extractcards"
	}

	_, cleanup, err := logger.Setup(processName)
	if err != nil {
		return fmt.Errorf("error initializing logs: %w", err)
	}
	defer cleanup()

	if fs.NFlag() == 0 {
		extract.PrintAvailableCommands()
		return nil
	}

	if err := extract.Run(extract.Options{
		Extract:     *extractFlag != "",
		Cards:       *cardsFlag != "",
		Diffs:       *diffsFlag,
		Convert:     *convertFlag,
		SourcePath:  *extractFlag,
		CardsSource: *cardsFlag,
	}); err != nil {
		logger.S().Errorf("extract failed: %v", err)
		return err
	}

	return nil
}

func runFullPipeline() error {
	_, cleanup, err := logger.Setup("diffs")
	if err != nil {
		return fmt.Errorf("error initializing logs: %w", err)
	}
	defer cleanup()

	assetsDir := filepath.Join("output", "assets")
	cardsDir := filepath.Join("output", "cards")

	needsISO := !hasContent(assetsDir) || !hasContent(cardsDir)
	var isoPath string

	if needsISO {
		isoPath, err = promptForISOPath()
		if err != nil {
			return err
		}
	}

	// Run extraction if needed
	if !hasContent(assetsDir) {
		fmt.Println("==> Extracting raw assets")
		if err := extract.Run(extract.Options{
			Extract:    true,
			SourcePath: isoPath,
		}); err != nil {
			return err
		}
	} else {
		fmt.Printf("==> Raw assets already present in %s\n", assetsDir)
	}

	// Run conversion if needed
	imagesDir := filepath.Join("output", "images")
	if !hasContent(imagesDir) {
		fmt.Println("==> Converting tBMP assets to PNG")
		if err := extract.Run(extract.Options{
			Convert: true,
		}); err != nil {
			return err
		}
	} else {
		fmt.Printf("==> PNG images already present in %s\n", imagesDir)
	}

	// Run cards extraction if needed
	htmlDir := filepath.Join("output", "html")
	if !hasContent(cardsDir) {
		fmt.Println("==> Generating CARDs")
		if err := extract.Run(extract.Options{
			Cards:       true,
			CardsSource: isoPath,
		}); err != nil {
			return err
		}
	} else {
		fmt.Printf("==> CARDs already present in %s\n", cardsDir)
	}

	// Generate HTML from CARDs if needed
	if !hasContent(htmlDir) {
		fmt.Println("==> Generating HTML cards")
		if err := htmlcardexporter.Run([]string{"--batch", cardsDir}); err != nil {
			return err
		}
	} else {
		fmt.Printf("==> HTML cards already present in %s\n", htmlDir)
	}

	// Run diffs generation
	fmt.Println("==> Generating diffs")
	return extract.Run(extract.Options{
		Diffs: true,
	})
}

func promptForISOPath() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter path to Riven DVD or ISO file: ")
	path, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}

	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	// Check if path exists
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("path not found: %s", path)
	}

	// If it's a directory, look for Data subdirectory
	if info.IsDir() {
		dataDir := filepath.Join(path, "Data")
		if _, err := os.Stat(dataDir); err == nil {
			return path, nil
		}
		return "", fmt.Errorf("invalid Riven directory: missing Data folder")
	}

	return path, nil
}

func hasContent(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.Name() == ".gitkeep" {
			continue
		}
		return true
	}
	return false
}
