package main

import (
	"fmt"
	"os"

	"mhk_extractor/internal/mohawkextractor"
)

func main() {
	if err := mohawkextractor.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
