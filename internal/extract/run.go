package extract

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"

	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/processor"
)

func Run(options Options) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	proc := processor.NewProcessor()

	assetsDir := filepath.Join("output", "assets")
	cardsDir := filepath.Join("output", "cards")
	htmlDir := filepath.Join("output", "html")
	imagesDir := filepath.Join("output", "images")
	diffsDir := filepath.Join("output", "diffs")

	logger.S().Infof("Starting extraction run: extract=%t cards=%t diffs=%t", options.Extract, options.Cards, options.Diffs)
	logger.S().Infof("Output dirs: assets=%s cards=%s html=%s", assetsDir, cardsDir, htmlDir)

	if options.Extract {
		if options.SourcePath == "" {
			return fmt.Errorf("missing required --extract <path> argument")
		}
		if hasExtractedAssets(assetsDir) {
			fmt.Printf("Skipping extraction: %s already contains files\n", assetsDir)
		} else {
			if err := runExtractionPlan(ctx, stop, proc, assetsDir, false, options.SourcePath); err != nil {
				return err
			}
		}
	}

	if options.Convert {
		if hasExtractedAssets(imagesDir) {
			fmt.Printf("Skipping conversion: %s already contains files\n", imagesDir)
		} else {
			if err := runConvertStep(ctx, stop, assetsDir, imagesDir); err != nil {
				return err
			}
		}
	}

	if options.Cards {
		if options.CardsSource == "" {
			return fmt.Errorf("missing required --cards <path> argument")
		}
		if hasExtractedAssets(cardsDir) && hasExtractedAssets(htmlDir) {
			fmt.Printf("Skipping cards: %s and %s already contain files\n", cardsDir, htmlDir)
		} else {
			proc.Exporter().SetCardsOutputRoot(cardsDir)
			proc.Exporter().SetHTMLOutputRoot(htmlDir)
			if err := runExtractionPlan(ctx, stop, proc, cardsDir, true, options.CardsSource); err != nil {
				return err
			}
		}
	}

	if options.Diffs {
		if hasExtractedAssets(diffsDir) {
			fmt.Printf("Skipping diffs: %s already contains files\n", diffsDir)
		} else {
			logger.S().Info("Diff generation requested")
			if !hasExtractedAssets(cardsDir) {
				return fmt.Errorf("no extracted cards found in %s", cardsDir)
			}
			if !hasExtractedAssets(assetsDir) {
				return fmt.Errorf("no extracted assets found in %s", assetsDir)
			}
			if !hasExtractedAssets(htmlDir) {
				return fmt.Errorf("no HTML cards found in %s", htmlDir)
			}
			logger.S().Infof("Diff inputs ready: cards=%s assets=%s html=%s", cardsDir, assetsDir, htmlDir)
			if err := runDiffExtractor(htmlDir); err != nil {
				return fmt.Errorf("error generating diffs: %w", err)
			}
		}
		if runtime.GOOS == "windows" {
			fmt.Println("\nAll Riven files processed. To run the navigator, run \".\\scripts\\run.ps1 navigator\"")
		} else {
			fmt.Println("\nAll Riven files processed. To run the navigator, run \"make navigator\"")
		}
	}

	logger.S().Info("All extractions complete.")
	return nil
}
