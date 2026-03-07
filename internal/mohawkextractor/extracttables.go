package mohawkextractor

import (
	"fmt"
	"os"

	"mhk_extractor/internal/processor"
)

func generateHTMLTables(proc *processor.Processor) {
	if os.Getenv("SKIP_HTML_TABLES") == "1" {
		return
	}

	fmt.Println("\nGenerating comprehensive card mapping tables...")
	if err := proc.GenerateCardTableHTML("."); err != nil {
		fmt.Printf("Warning: Could not generate card mapping table: %v\n", err)
	}

	if err := proc.GenerateStackGroupedHTMLTable("."); err != nil {
		fmt.Printf("Warning: Could not generate grouped card mapping table: %v\n", err)
	}
}
