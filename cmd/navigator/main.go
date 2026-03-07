package main

import (
	"fmt"
	"os"

	"mhk_extractor/internal/navigator"
)

func main() {
	if err := navigator.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
