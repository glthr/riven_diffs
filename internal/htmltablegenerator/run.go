package htmltablegenerator

import (
	"fmt"

	"mhk_extractor/internal/processor"
)

func Run(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("Usage: htmltablegenerator <output_directory>\nExample: htmltablegenerator ./output")
	}

	outputDir := args[0]

	fmt.Println("Generating comprehensive card mapping tables...")

	proc := processor.NewProcessor()

	if err := proc.GenerateCardTableHTML(outputDir); err != nil {
		return fmt.Errorf("error generating card mapping table: %w", err)
	}

	if err := proc.GenerateStackGroupedHTMLTable(outputDir); err != nil {
		return fmt.Errorf("error generating grouped card mapping table: %w", err)
	}

	fmt.Printf("Successfully generated HTML and Markdown tables in: %s\n", outputDir)
	fmt.Println("- card_mapping_table.html (comprehensive table)")
	fmt.Println("- card_mapping_table_grouped.html (grouped by stack)")
	fmt.Println("- card_mapping_table.md (comprehensive table)")
	fmt.Println("- card_mapping_table_grouped.md (grouped by stack)")
	return nil
}
