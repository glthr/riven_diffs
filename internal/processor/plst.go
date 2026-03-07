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

// PLSTRecord represents a single picture list record from a PLST resource
//
// PLST (Picture List) resources make card bitmaps visible by specifying:
// - Which tBMP bitmap to display
// - Where to draw it on the screen (rectangle coordinates)
// - The drawing order (index determines layering)
//
// According to Riven specifications:
// - PLST records must be "activated" from scripts using command 39 (Activate PLST)
// - The first record (index 1) is automatically activated when entering the card
// - Multiple records can be active simultaneously for layered graphics
type PLSTRecord struct {
	Index    uint16 // Record index, starting from 1 - determines drawing order and layering
	BitmapID uint16 // Resource ID of the corresponding tBMP bitmap to display
	Left     uint16 // Rectangle to draw the bitmap into, in pixels (left coordinate)
	Top      uint16 // Rectangle to draw the bitmap into, in pixels (top coordinate)
	Right    uint16 // Rectangle to draw the bitmap into, in pixels (right coordinate)
	Bottom   uint16 // Rectangle to draw the bitmap into, in pixels (bottom coordinate)
}

// PLSTResource represents a parsed PLST resource
type PLSTResource struct {
	RecordCount uint16       // Number of picture list records
	Records     []PLSTRecord // Array of picture list records
}

// ParsePLSTResource parses a PLST resource according to Riven specifications
//
// PLST resource structure (from Riven documentation):
// - unsigned short: record count
// - record_count * 12 bytes: Fixed-size records (6 uint16 fields each)
//
// PLST functionality:
// - Controls which bitmaps are visible on a card
// - Each record specifies a bitmap and its position
// - Records are activated by script commands to show/hide graphics
// - Used for layered graphics, animations, and dynamic content
func ParsePLSTResource(output types.MohawkOutputStream) (*PLSTResource, error) {
	if output.Stream == nil {
		return nil, fmt.Errorf("no stream available")
	}

	// Seek to the resource data
	output.Stream.Seek(int64(output.Offset), 0)

	plst := &PLSTResource{}

	// Parse the PLST structure according to specifications:
	// unsigned short record_count
	plst.RecordCount = utils.ReadUint16BE(output.Stream)

	plst.Records = make([]PLSTRecord, plst.RecordCount)

	// Parse each picture list record
	for i := uint16(0); i < plst.RecordCount; i++ {
		record := &plst.Records[i]

		// unsigned short index (Record index, starting from 1)
		record.Index = utils.ReadUint16BE(output.Stream)

		// unsigned short bitmap_id (Resource ID of the corresponding tBMP bitmap)
		record.BitmapID = utils.ReadUint16BE(output.Stream)

		// unsigned short left, top, right, bottom (Rectangle to draw the bitmap into)
		record.Left = utils.ReadUint16BE(output.Stream)
		record.Top = utils.ReadUint16BE(output.Stream)
		record.Right = utils.ReadUint16BE(output.Stream)
		record.Bottom = utils.ReadUint16BE(output.Stream)
	}

	return plst, nil
}

// DumpPLSTResource dumps a PLST resource as a human-readable text file
func DumpPLSTResource(output types.MohawkOutputStream) {
	plst, err := ParsePLSTResource(output)
	if err != nil {
		logger.S().Errorf("Error parsing PLST resource: %v", err)
		return
	}

	// Create output filename
	filename := output.Name + ".PLST"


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

	// Write human-readable PLST resource information
	var strBuf strings.Builder
	strBuf.WriteString(fmt.Sprintf("PLST Resource: %s\n", output.Name))
	if output.OriginalName != "" {
		strBuf.WriteString(fmt.Sprintf("Original RNAME: %s\n", output.OriginalName))
	}
	strBuf.WriteString(fmt.Sprintf("Resource ID: %d\n", output.ID))
	strBuf.WriteString(fmt.Sprintf("Resource Tag: %s\n", constants.Uint32ToString(output.Tag)))
	strBuf.WriteString(fmt.Sprintf("Resource Size: %d bytes\n", output.Size))
	strBuf.WriteString(fmt.Sprintf("Record Count: %d\n", plst.RecordCount))

	// Add stack information if available
	if output.SourceFile != "" {
		sourceFilename := filepath.Base(output.SourceFile)
		stackName := constants.GetStackName(sourceFilename)
		if stackName != "" {
			strBuf.WriteString(fmt.Sprintf("Source Stack: %s\n", stackName))
		}
	}
	strBuf.WriteString("\n")

	strBuf.WriteString("=== PICTURE LIST RECORDS ===\n\n")

	// Write each record
	for i, record := range plst.Records {
		strBuf.WriteString(fmt.Sprintf("--- Record %d ---\n", i+1))
		strBuf.WriteString(fmt.Sprintf("Index: %d\n", record.Index))
		strBuf.WriteString(fmt.Sprintf("Bitmap ID: %d (tBMP resource)\n", record.BitmapID))
		strBuf.WriteString(fmt.Sprintf("Rectangle: (%d, %d) to (%d, %d)\n",
			record.Left, record.Top, record.Right, record.Bottom))

		// Check for unusual rectangle dimensions
		if record.Left > record.Right {
			strBuf.WriteString("  ⚠️  Unusual: left > right\n")
		}
		if record.Top > record.Bottom {
			strBuf.WriteString("  ⚠️  Unusual: top > bottom\n")
		}

		strBuf.WriteString("\n")
	}

	outputFile.WriteString(strBuf.String())
}
