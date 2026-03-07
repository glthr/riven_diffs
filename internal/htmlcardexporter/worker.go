package htmlcardexporter

import (
	"encoding/xml"
	"fmt"
	"os"

	"mhk_extractor/internal/processor"
)

func processCardFile(proc *processor.Processor, cardFile string) error {
	content, err := os.ReadFile(cardFile)
	if err != nil {
		return fmt.Errorf("error reading file: %v", err)
	}

	var xmlCard XMLCard
	if err := xml.Unmarshal(content, &xmlCard); err != nil {
		return fmt.Errorf("error parsing XML: %v", err)
	}

	if err := proc.ExportCardFromXML(&xmlCard, cardFile); err != nil {
		return fmt.Errorf("error exporting to HTML: %v", err)
	}

	return nil
}
