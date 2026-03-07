package htmlcardexporter

import (
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/processor"
)

func configureOutputRoots(proc *processor.Processor, path string) {
	target := filepath.Clean(path)
	if strings.HasSuffix(strings.ToLower(target), ".card") {
		target = filepath.Dir(target)
	}

	cardsRoot := filepath.Clean(filepath.Join("output", "cards"))
	isCardsRoot := target == cardsRoot
	if !isCardsRoot {
		sep := string(os.PathSeparator)
		isCardsRoot = strings.HasPrefix(target, cardsRoot+sep)
	}
	if !isCardsRoot {
		absTarget, errTarget := filepath.Abs(target)
		absRoot, errRoot := filepath.Abs(cardsRoot)
		if errTarget == nil && errRoot == nil {
			sep := string(os.PathSeparator)
			isCardsRoot = absTarget == absRoot || strings.HasPrefix(absTarget, absRoot+sep)
		}
	}

	if isCardsRoot {
		proc.Exporter().SetCardsOutputRoot(cardsRoot)
		proc.Exporter().SetHTMLOutputRoot(filepath.Clean(filepath.Join("output", "html")))
	}
}
