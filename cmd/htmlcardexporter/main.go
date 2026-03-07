package main

import (
	"fmt"
	"os"

	"mhk_extractor/internal/htmlcardexporter"
)

func main() {
	if err := htmlcardexporter.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
