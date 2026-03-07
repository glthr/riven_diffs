package cli

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseArguments parses command line arguments and returns the parsed result.
func ParseArguments(args []string) (*ParseResult, error) {
	result := &ParseResult{
		DoConversion:   false,
		FileTableIndex: true,
		FileTableFlags: true,
	}

	archiveArg := 0

	// Parse parameters
	for archiveArg = 0; archiveArg < len(args); archiveArg++ {
		current := args[archiveArg]

		if !strings.HasPrefix(current, "--") {
			break
		}

		// Decode options
		switch current {
		case "--raw":
			result.DoConversion = false
		case "--cards":
			result.DoConversion = true
		case "--no-ftindex":
			result.FileTableIndex = false
		case "--ftindex":
			result.FileTableIndex = true
		case "--no-ftflags":
			result.FileTableFlags = false
		case "--ftflags":
			result.FileTableFlags = true
		default:
			return nil, fmt.Errorf("Unknown argument : \"%s\"", args[archiveArg])
		}
	}

	if archiveArg != len(args)-1 && archiveArg != len(args)-3 {
		return nil, fmt.Errorf("Invalid number of arguments")
	}

	if archiveArg >= len(args) {
		return nil, fmt.Errorf("No archive file specified")
	}

	result.ArchiveFile = args[archiveArg]

	if len(args) == archiveArg+3 {
		// Extract specific tag and id
		result.TagStr = args[archiveArg+1]
		result.IDStr = args[archiveArg+2]

		// Validate tag string
		if len(result.TagStr) != 4 {
			return nil, fmt.Errorf("Tag must be exactly 4 characters")
		}

		// Validate ID string
		if _, err := strconv.Atoi(result.IDStr); err != nil {
			return nil, fmt.Errorf("Invalid ID: %s", result.IDStr)
		}
	}

	return result, nil
}
