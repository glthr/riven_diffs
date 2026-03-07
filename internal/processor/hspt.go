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

// HotspotRecord represents a single hotspot record from an HSPT resource
//
// Hotspots are invisible buttons within cards that respond to mouse clicks and other events.
// They perform actions described by attached scripts when activated.
//
// According to Riven specifications:
// - Hotspot rectangles can fall outside the game window (in any direction)
// - Multiple hotspots can overlap; the one with the largest index value is "on top"
// - Some hotspots have left > right (e.g., card 371 in t_Data)
// - Zip Mode hotspots (u2 = 1) are disabled when Zip Mode is off
type HotspotRecord struct {
	BLSTID      uint16 // Links the hotspot to a BLST resource record for enable/disable control
	NameRecord  int16  // If ≥ 0, record index in NAME resource 2 to provide a name for the hotspot
	Left        int16  // Hotspot rectangle left coordinate (pixels) - can be outside window
	Top         int16  // Hotspot rectangle top coordinate (pixels) - can be outside window
	Right       int16  // Hotspot rectangle right coordinate (pixels) - can be < left
	Bottom      int16  // Hotspot rectangle bottom coordinate (pixels) - can be outside window
	U0          uint16 // Unknown field (usually zero) - changing it has no effect
	MouseCursor uint16 // Cursor icon to set when the mouse rolls over this hotspot
	Index       uint16 // Record index starting from 1 - determines hotspot priority when overlapping
	U1          int16  // Unknown field (very often -1) - changing it has no effect
	U2          uint16 // 0 for ordinary hotspots, 1 for Zip Mode ones (disabled when Zip Mode off)
	ScriptData  []byte // Variable size script data - contains commands to execute on activation
	ScriptSize  uint32 // Size of the script data
}

// HotspotResource represents a parsed HSPT resource
type HotspotResource struct {
	RecordCount uint16          // Number of hotspot records
	Records     []HotspotRecord // Array of hotspot records
}

// ParseHotspotResource parses an HSPT resource according to Riven specifications
//
// HSPT resource structure (from Riven documentation):
// - unsigned short: number of records
// - variable size records: Each record has different size due to attached scripts
// - No way to know record size without fully decoding the script structure
//
// Hotspot behavior notes:
// - Hotspots may exist without an associated BLST record
// - Unless marked as Zip Mode hotspots and Zip Mode is off, they should be enabled when entering the card
// - BLST records must be "activated" from scripts using command 43 (Activate BLST)
func ParseHotspotResource(output types.MohawkOutputStream) (*HotspotResource, error) {
	if output.Stream == nil {
		return nil, fmt.Errorf("no stream available")
	}

	// Seek to the resource data
	output.Stream.Seek(int64(output.Offset), 0)

	hspt := &HotspotResource{}

	// Parse the HSPT structure according to specifications:
	// unsigned short number of records
	hspt.RecordCount = utils.ReadUint16BE(output.Stream)

	hspt.Records = make([]HotspotRecord, hspt.RecordCount)

	// Parse each hotspot record
	for i := uint16(0); i < hspt.RecordCount; i++ {
		record := &hspt.Records[i]

		// unsigned short blst_id
		record.BLSTID = utils.ReadUint16BE(output.Stream)

		// short name_rec
		record.NameRecord = int16(utils.ReadUint16BE(output.Stream))

		// short left, top, right, bottom (hotspot rectangle)
		record.Left = int16(utils.ReadUint16BE(output.Stream))
		record.Top = int16(utils.ReadUint16BE(output.Stream))
		record.Right = int16(utils.ReadUint16BE(output.Stream))
		record.Bottom = int16(utils.ReadUint16BE(output.Stream))

		// unsigned short u0
		record.U0 = utils.ReadUint16BE(output.Stream)

		// unsigned short mouse_cursor
		record.MouseCursor = utils.ReadUint16BE(output.Stream)

		// unsigned short index
		record.Index = utils.ReadUint16BE(output.Stream)

		// short u1
		record.U1 = int16(utils.ReadUint16BE(output.Stream))

		// unsigned short u2
		record.U2 = utils.ReadUint16BE(output.Stream)

		// variable size script
		// We need to parse the script structure to determine its size
		// The script starts with handler_count (uint16)
		if i < hspt.RecordCount-1 {
			// For all records except the last one, we need to parse the script structure
			// to find where it ends and where the next record begins
			scriptData := parseScriptToEnd(output.Stream, output.Offset, output.Size)
			record.ScriptSize = uint32(len(scriptData))
			record.ScriptData = scriptData
		} else {
			// For the last record, read all remaining data
			currentPos, _ := output.Stream.Seek(0, 1)
			remainingSize := int64(output.Offset) + int64(output.Size) - currentPos

			if remainingSize > 0 {
				record.ScriptSize = uint32(remainingSize)
				record.ScriptData = make([]byte, record.ScriptSize)
				output.Stream.Read(record.ScriptData)
			}
		}
	}

	return hspt, nil
}

// parseScriptToEnd parses a script structure to determine where it ends
// This is used to properly separate hotspot records in HSPT resources
func parseScriptToEnd(stream *os.File, resourceOffset uint32, resourceSize uint32) []byte {
	// Remember current position
	currentPos, _ := stream.Seek(0, 1)

	// Read handler count
	handlerCount := utils.ReadUint16BE(stream)

	// Parse each handler to find the end of the script
	for i := uint16(0); i < handlerCount; i++ {
		// Skip event type and command count
		utils.ReadUint16BE(stream)             // event_type
		cmdCount := utils.ReadUint16BE(stream) // cmd_count

		// Parse each command
		for j := uint16(0); j < cmdCount; j++ {
			cmd := utils.ReadUint16BE(stream)
			argCount := utils.ReadUint16BE(stream)

			// Handle special case for command 8 (conditional branch)
			if cmd == 8 {
				// Read variable and value count
				utils.ReadUint16BE(stream)               // var
				valueCount := utils.ReadUint16BE(stream) // value_count

				// Read each case
				for k := uint16(0); k < valueCount; k++ {
					utils.ReadUint16BE(stream)                 // value
					caseCmdCount := utils.ReadUint16BE(stream) // command_count

					// Read commands for this case
					for l := uint16(0); l < caseCmdCount; l++ {
						utils.ReadUint16BE(stream)                 // cmd
						caseArgCount := utils.ReadUint16BE(stream) // arg_count

						// Skip arguments - use Seek for better performance
						if caseArgCount > 0 {
							stream.Seek(int64(caseArgCount*2), 1)
						}
					}
				}
			} else {
				// Skip regular arguments - use Seek for better performance
				if argCount > 0 {
					stream.Seek(int64(argCount*2), 1)
				}
			}
		}
	}

	endPos, _ := stream.Seek(0, 1)

	stream.Seek(currentPos, 0)

	scriptSize := endPos - currentPos
	scriptData := make([]byte, scriptSize)
	stream.Read(scriptData)

	return scriptData
}

// DumpHotspotResource dumps an HSPT resource as a human-readable text file
func DumpHotspotResource(output types.MohawkOutputStream) {
	hspt, err := ParseHotspotResource(output)
	if err != nil {
		logger.S().Errorf("Error parsing HSPT resource: %v", err)
		return
	}

	filename := output.Name + ".HSPT"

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
	strBuf.WriteString(fmt.Sprintf("HSPT Resource: %s\n", output.Name))
	if output.OriginalName != "" {
		strBuf.WriteString(fmt.Sprintf("Original RNAME: %s\n", output.OriginalName))
	}
	strBuf.WriteString(fmt.Sprintf("Resource ID: %d\n", output.ID))
	strBuf.WriteString(fmt.Sprintf("Resource Tag: %s\n", constants.Uint32ToString(output.Tag)))
	strBuf.WriteString(fmt.Sprintf("Resource Size: %d bytes\n", output.Size))
	strBuf.WriteString(fmt.Sprintf("Record Count: %d\n", hspt.RecordCount))

	if output.SourceFile != "" {
		sourceFilename := filepath.Base(output.SourceFile)
		stackName := constants.GetStackName(sourceFilename)
		if stackName != "" {
			strBuf.WriteString(fmt.Sprintf("Source Stack: %s\n", stackName))
		}
	}
	strBuf.WriteString("\n")

	for i, record := range hspt.Records {
		strBuf.WriteString(fmt.Sprintf("=== Hotspot Record %d ===\n", i+1))
		strBuf.WriteString(fmt.Sprintf("BLST ID: %d\n", record.BLSTID))

		strBuf.WriteString(fmt.Sprintf("Name Record: %d", record.NameRecord))
		if record.NameRecord >= 0 {
			strBuf.WriteString(" (references NAME resource 2)")
		} else {
			strBuf.WriteString(" (no name reference)")
		}
		strBuf.WriteString("\n")

		strBuf.WriteString(fmt.Sprintf("Rectangle: (%d, %d) to (%d, %d)\n",
			record.Left, record.Top, record.Right, record.Bottom))

		// Check for unusual rectangle (left > right)
		if record.Left > record.Right {
			strBuf.WriteString("  *** WARNING: Left > Right (unusual rectangle) ***\n")
		}

		strBuf.WriteString(fmt.Sprintf("U0: %d\n", record.U0))
		strBuf.WriteString(fmt.Sprintf("Mouse Cursor: %d\n", record.MouseCursor))
		strBuf.WriteString(fmt.Sprintf("Index: %d\n", record.Index))
		strBuf.WriteString(fmt.Sprintf("U1: %d", record.U1))
		if record.U1 == -1 {
			strBuf.WriteString(" (typical value)")
		}
		strBuf.WriteString("\n")

		strBuf.WriteString(fmt.Sprintf("U2: %d", record.U2))
		if record.U2 == 0 {
			strBuf.WriteString(" (ordinary hotspot)")
		} else if record.U2 == 1 {
			strBuf.WriteString(" (Zip Mode hotspot)")
		}
		strBuf.WriteString("\n")

		strBuf.WriteString(fmt.Sprintf("Script Size: %d bytes\n", record.ScriptSize))

		if record.ScriptSize > 0 {
			strBuf.WriteString("Script Data (Hex Dump):\n")
			// Dump first 128 bytes of script data as hex
			dumpSize := record.ScriptSize
			if dumpSize > 128 {
				dumpSize = 128
			}

			for j := uint32(0); j < dumpSize; j += 16 {
				strBuf.WriteString(fmt.Sprintf("  %04x: ", j))
				for k := uint32(0); k < 16 && j+k < dumpSize; k++ {
					strBuf.WriteString(fmt.Sprintf("%02x ", record.ScriptData[j+k]))
				}
				strBuf.WriteString("\n")
			}

			if record.ScriptSize > 128 {
				strBuf.WriteString(fmt.Sprintf("  ... (truncated, total %d bytes)\n", record.ScriptSize))
			}

			// Try to parse and display the script in human-readable format
			strBuf.WriteString("\n  === Parsed Script ===\n")

			tempFile, err := os.CreateTemp("", "script_*.bin")
			if err == nil {
				defer os.Remove(tempFile.Name())
				tempFile.Write(record.ScriptData)
				tempFile.Close()

				if scriptFile, err := os.Open(tempFile.Name()); err == nil {
					defer scriptFile.Close()

					scriptOutput := types.MohawkOutputStream{
						Stream: scriptFile,
						Tag:    constants.StringToUint32(constants.ID_TSCR),
						ID:     0,
						Name:   fmt.Sprintf("%s_record%d_script", output.Name, i+1),
						Offset: 0,
						Size:   record.ScriptSize,
					}

					if script, err := ParseScriptResource(scriptOutput, nil); err == nil {
						strBuf.WriteString(fmt.Sprintf("  Handler Count: %d\n\n", script.HandlerCount))

						for h, handler := range script.Handlers {
							strBuf.WriteString(fmt.Sprintf("  --- Handler %d: %s ---\n", h+1, handler.EventName))
							strBuf.WriteString(fmt.Sprintf("  Event Type: %d\n", handler.EventType))
							strBuf.WriteString(fmt.Sprintf("  Command Count: %d\n\n", handler.CmdCount))

							for c, cmd := range handler.Commands {
								if cmd.Text == "" {
									cmd.Text = generateCommandText(&cmd, nil)
								}
								strBuf.WriteString(fmt.Sprintf("    %d. %s\n", c+1, cmd.Text))
							}
							strBuf.WriteString("\n")
						}
					} else {
						strBuf.WriteString(fmt.Sprintf("  Error parsing script: %v\n", err))
					}
				}
			}
		}
		strBuf.WriteString("\n")
	}

	outputFile.WriteString(strBuf.String())
}
