package processor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

// NameRecord represents a single name record from a NAME resource
type NameRecord struct {
	StringData []byte // Raw string data
	String     string // Decoded string
	Length     uint16 // Length of the string
}

// NameResource represents a parsed NAME resource
type NameResource struct {
	RecordCount uint16       // Number of name records
	Records     []NameRecord // Array of name records
}

// ParseNameResource parses a NAME resource according to Riven specifications
func ParseNameResource(output types.MohawkOutputStream) (*NameResource, error) {
	if output.Stream == nil {
		return nil, fmt.Errorf("no stream available")
	}

	// Seek to the resource data
	output.Stream.Seek(int64(output.Offset), 0)

	name := &NameResource{}

	// Parse the NAME structure according to specifications:
	// unsigned short number of records
	name.RecordCount = utils.ReadUint16BE(output.Stream)

	name.Records = make([]NameRecord, name.RecordCount)

	// Parse each name record
	for i := uint16(0); i < name.RecordCount; i++ {
		record := &name.Records[i]

		// unsigned short string length
		record.Length = utils.ReadUint16BE(output.Stream)

		if record.Length > 0 {
			// Read the string data
			record.StringData = make([]byte, record.Length)
			output.Stream.Read(record.StringData)

			// Convert to string (assuming ASCII/UTF-8 encoding)
			record.String = string(record.StringData)
		} else {
			record.String = ""
		}
	}

	return name, nil
}

// DumpNameResource dumps a NAME resource as a human-readable text file.
func (p *Processor) DumpNameResource(output types.MohawkOutputStream) {
	name, err := ParseNameResource(output)
	if err != nil {
		logger.S().Errorf("Error parsing NAME resource: %v", err)
		return
	}

	// If this is NAME resource #5 (stack names), register them for cross-stack navigation
	if output.ID == 5 {
		// Get the source stack name for this RNAME mapping
		sourceStackName := ""
		if output.SourceFile != "" {
			sourceFilename := filepath.Base(output.SourceFile)
			sourceStackName = constants.GetStackName(sourceFilename)
		}

		for _, record := range name.Records {
			if record.String != "" {
				p.registry.RegisterRNAMEMapping(record.String, sourceStackName)
			}
		}
	}

	filename := output.Name + ".NAME"

	if _, err := os.Stat(filename); err == nil {
		logger.S().Debugf("File already exists: %s", filename)
		return
	}

	outputFile, err := os.Create(filename)
	if err != nil {
		logger.S().Errorf("Could not open file '%s' for output", filename)
		return
	}
	defer outputFile.Close()

	var strBuf strings.Builder
	strBuf.WriteString(fmt.Sprintf("NAME Resource: %s\n", output.Name))
	strBuf.WriteString(fmt.Sprintf("Original RNAME: %s\n", output.OriginalName))
	strBuf.WriteString(fmt.Sprintf("Resource ID: %d\n", output.ID))
	strBuf.WriteString(fmt.Sprintf("Resource Tag: %s\n", constants.Uint32ToString(output.Tag)))
	strBuf.WriteString(fmt.Sprintf("Resource Size: %d bytes\n", output.Size))
	strBuf.WriteString(fmt.Sprintf("Record Count: %d\n", name.RecordCount))

	if output.SourceFile != "" {
		sourceFilename := filepath.Base(output.SourceFile)
		stackName := constants.GetStackName(sourceFilename)
		if stackName != "" {
			strBuf.WriteString(fmt.Sprintf("Source Stack: %s\n", stackName))
		}
	}
	strBuf.WriteString("\n")

	// Determine the NAME resource type based on the resource ID
	// According to specs: NAME resource 1 = card names, NAME resource 2 = hotspot names, etc.
	nameType := "Unknown"
	switch output.ID {
	case 1:
		nameType = "Card Names"
	case 2:
		nameType = "Hotspot Names"
	case 3:
		nameType = "External Command Names"
	case 4:
		nameType = "Variable Names"
	case 5:
		nameType = "Stack Names"
	default:
		nameType = fmt.Sprintf("Type %d", output.ID)
	}

	strBuf.WriteString(fmt.Sprintf("NAME Resource Type: %s\n\n", nameType))

	for i, record := range name.Records {
		strBuf.WriteString(fmt.Sprintf("=== Name Record %d ===\n", i+1))
		strBuf.WriteString(fmt.Sprintf("Length: %d bytes\n", record.Length))
		strBuf.WriteString(fmt.Sprintf("String: \"%s\"\n", record.String))

		if record.Length > 0 {
			strBuf.WriteString("Raw Data (Hex): ")
			for j, b := range record.StringData {
				if j > 0 && j%16 == 0 {
					strBuf.WriteString("\n                ")
				}
				strBuf.WriteString(fmt.Sprintf("%02x ", b))
			}
			strBuf.WriteString("\n")
		}
		strBuf.WriteString("\n")
	}

	outputFile.WriteString(strBuf.String())
}
