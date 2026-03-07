package cli

import "fmt"

// PrintUsage prints the usage information for the application.
func PrintUsage(appName string) {
	fmt.Printf("Usage: %s [options] <mohawk archive> [tag id]\n", appName)
	fmt.Printf("\n")
	fmt.Printf("Options:\n")
	fmt.Printf("  --raw              Dump resources as raw binary dump (default)\n")
	fmt.Printf("  --cards            Dump resources as converted files\n")
	fmt.Printf("  --ftindex          Prepend File Table Index to dumped resource names (default)\n")
	fmt.Printf("  --no-ftindex       Omit File Table Index from dumped resource names\n")
	fmt.Printf("  --ftflags          Prepend File Table Flags to dumped resource names (default)\n")
	fmt.Printf("  --no-ftflags       Omit File Table Flags from dumped resource names\n")
	fmt.Printf("\n")
	fmt.Printf("Examples:\n")
	fmt.Printf("  %s game.mhk                    # Extract all resources\n", appName)
	fmt.Printf("  %s --cards game.mhk          # Extract with conversion\n", appName)
	fmt.Printf("  %s game.mhk TEST 1             # Extract specific resource\n", appName)
}
