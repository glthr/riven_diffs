package extract

import "fmt"

type Options struct {
	Extract     bool
	Cards       bool
	Diffs       bool
	Convert     bool
	SourcePath  string
	CardsSource string
}

func PrintAvailableCommands() {
	fmt.Println("Available extract commands:")
	fmt.Println("  --extract <path>   Raw extraction from ISO/DVD path")
	fmt.Println("  --cards <path>     Extract cards into output/cards from ISO/DVD path")
	fmt.Println("  --convert          Convert extracted tBMP assets into PNG images (output/images)")
	fmt.Println("  --diffs            Generate diff images (requires existing assets)")
}
