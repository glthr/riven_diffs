package main

import (
	"fmt"
	"os"

	"mhk_extractor/internal/htmltablegenerator"
)

func main() {
	if err := htmltablegenerator.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
