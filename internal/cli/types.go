package cli

// ParseResult represents the parsed command line arguments.
type ParseResult struct {
	ArchiveFile     string
	TagStr          string
	IDStr           string
	DoConversion    bool
	FileTableIndex  bool
	FileTableFlags  bool
	Debug           bool
	OutputDirectory string
	OverwriteFiles  bool
	ShowVersion     bool
	ShowHelp        bool
}
