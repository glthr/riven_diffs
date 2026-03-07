package main

import (
	"fmt"
	"os"

	"mhk_extractor/internal/extractall"
)

func main() {
	if err := extractall.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
