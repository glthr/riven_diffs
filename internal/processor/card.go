package processor

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

// XML structures for proper XML marshaling

// XMLCard represents the root XML element for a CARD resource
type XMLCard struct {
	XMLName     xml.Name       `xml:"card"`
	Metadata    XMLMetadata    `xml:"metadata"`
	Structure   XMLStructure   `xml:"structure"`
	Hotspots    XMLHotspots    `xml:"hotspots"`
	PictureList XMLPictureList `xml:"pictureList"`
	MainScript  *XMLMainScript `xml:"mainScript,omitempty"`
}

// XMLMetadata represents the metadata section
type XMLMetadata struct {
	Name        string `xml:"name"`
	SourceStack string `xml:"sourceStack,omitempty"` // stack to which the card belongs
	ID          uint32 `xml:"id"`
	CardCode    uint32 `xml:"cardCode,omitempty"` // global card code from RMAP resource
	Tag         string `xml:"tag"`
	Size        uint32 `xml:"size"`
}

// XMLStructure represents the card structure section
type XMLStructure struct {
	NameRecord   int16  `xml:"nameRecord"`
	ZipModePlace uint16 `xml:"zipModePlace"`
	ScriptSize   uint32 `xml:"scriptSize"`
}

// XMLHotspots represents the hotspots section
type XMLHotspots struct {
	Count    int          `xml:"count,attr"`
	Hotspots []XMLHotspot `xml:"hotspot"`
	Comment  string       `xml:"comment,omitempty"`
}

// XMLHotspot represents a single hotspot
type XMLHotspot struct {
	ID          int          `xml:"id,attr"`
	BLSTID      uint16       `xml:"blstId"`
	NameRecord  int16        `xml:"nameRecord"`
	Rectangle   XMLRectangle `xml:"rectangle"`
	MouseCursor uint16       `xml:"mouseCursor"`
	Index       uint16       `xml:"index"`
	Type        string       `xml:"type"`
	ScriptSize  uint32       `xml:"scriptSize"`
	HexDump     XMLHexDump   `xml:"hexDump,omitempty"`
	Script      *XMLScript   `xml:"script,omitempty"`
}

// XMLRectangle represents rectangle coordinates
type XMLRectangle struct {
	Left   int16 `xml:"left"`
	Top    int16 `xml:"top"`
	Right  int16 `xml:"right"`
	Bottom int16 `xml:"bottom"`
}

// XMLScript represents a parsed script
type XMLScript struct {
	HandlerCount int          `xml:"handlerCount"`
	Handlers     []XMLHandler `xml:"handler"`
	Error        string       `xml:"error,omitempty"`
}

// XMLHandler represents a script handler
type XMLHandler struct {
	ID           int          `xml:"id,attr"`
	EventType    uint16       `xml:"eventType,attr"`
	EventName    string       `xml:"eventName,attr"`
	CommandCount int          `xml:"commandCount"`
	Commands     []XMLCommand `xml:"command"`
}

// XMLCommand represents a script command
type XMLCommand struct {
	ID       int    `xml:"id,attr"`
	Cmd      uint16 `xml:"cmd,attr"`
	ArgCount uint16 `xml:"argCount,attr"`
	Text     string `xml:",chardata"`
}

// XMLPictureList represents the picture list section
type XMLPictureList struct {
	Count   int             `xml:"count,attr"`
	Records []XMLPLSTRecord `xml:"record"`
	Comment string          `xml:"comment,omitempty"`
}

// XMLPLSTRecord represents a PLST record
type XMLPLSTRecord struct {
	ID        int          `xml:"id,attr"`
	Index     uint16       `xml:"index"`
	Image     XMLImage     `xml:"image"`
	Rectangle XMLRectangle `xml:"rectangle"`
}

// XMLImage represents an image reference
type XMLImage struct {
	Name   string `xml:"name,attr,omitempty"`
	TBmpID uint16 `xml:"tBmpId,attr"`
}

// XMLMainScript represents the main script section
type XMLMainScript struct {
	HexDump      XMLHexDump `xml:"hexDump"`
	ParsedScript XMLScript  `xml:"parsedScript"`
}

// hexTable is a lookup table for hex conversion (faster than fmt.Sprintf)
const hexTable = "0123456789abcdef"

// HTML entity replacement map for optimized processing
var htmlEntityMap = map[string]string{
	"&#39;":  "'",
	"&amp;":  "&",
	"&lt;":   "<",
	"&gt;":   ">",
	"&quot;": "\"",
}

// replaceHTMLEntitiesOptimized performs HTML entity replacement in a single pass
// This is much faster than multiple strings.ReplaceAll calls
func replaceHTMLEntitiesOptimized(input string) string {
	if !strings.Contains(input, "&") {
		return input // Early exit if no entities to replace
	}

	var result strings.Builder
	result.Grow(len(input)) // Pre-allocate capacity

	i := 0
	for i < len(input) {
		if input[i] == '&' && i+1 < len(input) {
			// Look for HTML entities
			replaced := false
			for entity, replacement := range htmlEntityMap {
				if i+len(entity) <= len(input) && input[i:i+len(entity)] == entity {
					result.WriteString(replacement)
					i += len(entity)
					replaced = true
					break
				}
			}
			if !replaced {
				result.WriteByte(input[i])
				i++
			}
		} else {
			result.WriteByte(input[i])
			i++
		}
	}

	return result.String()
}

// generateOptimizedHexDump creates a highly optimized hex dump string
// This function is designed for maximum performance with minimal allocations
func generateOptimizedHexDump(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	// Pre-allocate the exact size needed: 3 chars per byte (2 hex + 1 space) - 1 for the last space
	result := make([]byte, len(data)*3-1)

	for i, b := range data {
		pos := i * 3
		result[pos] = hexTable[b>>4]     // High nibble
		result[pos+1] = hexTable[b&0x0f] // Low nibble
		if i < len(data)-1 {
			result[pos+2] = ' ' // Space separator
		}
	}

	return string(result)
}

// XMLHexDump represents hex dump data
type XMLHexDump struct {
	Data string `xml:",chardata"`
}

// CardResource represents a parsed CARD resource
// CARD resources describe general properties of cards and associate a command script to each card.
// There is one CARD resource for each card, and its ID matches the card ID.
//
// According to Riven specifications:
// - Cards are virtual objects within stacks (similar to HyperCard)
// - Each card has an associated script that executes in response to events (e.g., card creation)
// - Cards can contain hotspots, bitmaps, movies, and sounds
// - The player interacts with the game through invisible buttons (hotspots) within cards
type CardResource struct {
	NameRecord   int16           // If ≥ 0, record index in NAME resource 1 to provide a name for the card
	ZipModePlace uint16          // Usually 0; it's 1 when the card name is one of the special names used in ZIPS records
	ScriptData   []byte          // Raw script data - variable size script attached to the card
	ScriptSize   uint32          // Size of the script data
	Hotspots     []HotspotRecord // Associated hotspot records (consolidated from HSPT resources)
	PLSTData     *PLSTResource   // Associated picture list data (consolidated from PLST resources)
}

// ParseCardResource parses a CARD resource according to Riven specifications
//
// CARD resource structure (from Riven documentation):
// - short name_rec: If ≥ 0, record index in NAME resource 1 to provide a name for the card
// - unsigned short zip_mode_place: Usually 0; it's 1 when the card name is one of the special names used in ZIPS records
// - variable size script: Script data that executes in response to card events
//
// Zip Mode functionality:
// - When zip_mode_place = 1, Riven stores the card name and ID in a new ZIPS record when accessed
// - This makes the place accessible using Zip Mode later for quick navigation
func (p *Processor) ParseCardResource(output types.MohawkOutputStream) (*CardResource, error) {
	if output.Stream == nil {
		return nil, fmt.Errorf("no stream available")
	}

	// Seek to the resource data
	output.Stream.Seek(int64(output.Offset), 0)

	card := &CardResource{}

	// Parse the CARD structure according to specifications:
	// short name_rec (if ≥ 0, record index in NAME resource 1)
	card.NameRecord = int16(utils.ReadUint16BE(output.Stream))

	// unsigned short zip_mode_place
	// Usually 0; it's 1 when the card name is one of the special names used in ZIPS records
	card.ZipModePlace = utils.ReadUint16BE(output.Stream)

	// variable size script
	// The script contains commands that execute in response to card events (load, enter, leave, etc.)
	card.ScriptSize = output.Size - 4 // Total size minus the 4 bytes we just read
	if card.ScriptSize > 0 {
		card.ScriptData = make([]byte, card.ScriptSize)
		output.Stream.Read(card.ScriptData)
	}

	// Get associated hotspot data from registry (and release after use)
	if hsptData := p.registry.PopHotspotData(uint16(output.ID)); hsptData != nil {
		card.Hotspots = hsptData.Records
	}

	// Get associated PLST data from registry (and release after use)
	if plstData := p.registry.PopPLSTData(uint16(output.ID)); plstData != nil {
		card.PLSTData = plstData
	}

	return card, nil
}

// convertToXMLCard converts a CardResource to XMLCard for proper XML marshaling
func (p *Processor) convertToXMLCard(card *CardResource, output types.MohawkOutputStream) *XMLCard {
	xmlCard := &XMLCard{}

	// Convert metadata
	xmlCard.Metadata = XMLMetadata{
		Name: output.Name,
		ID:   output.ID,
		Tag:  constants.Uint32ToString(output.Tag),
		Size: output.Size,
	}

	// Add stack information if available
	if output.SourceFile != "" {
		sourceFilename := filepath.Base(output.SourceFile)
		stackName := constants.GetStackName(sourceFilename)
		if stackName != "" {
			xmlCard.Metadata.SourceStack = stackName

			// Get card code from global registry
			cardCode := p.registry.GetCardCodeByStackAndID(stackName, uint16(output.ID))
			xmlCard.Metadata.CardCode = cardCode
		}
	}

	// Convert structure
	xmlCard.Structure = XMLStructure{
		NameRecord:   card.NameRecord,
		ZipModePlace: card.ZipModePlace,
		ScriptSize:   card.ScriptSize,
	}

	// Convert hotspots
	if len(card.Hotspots) > 0 {
		xmlCard.Hotspots = XMLHotspots{
			Count: len(card.Hotspots),
		}

		for i, hotspot := range card.Hotspots {
			xmlHotspot := XMLHotspot{
				ID:         i + 1,
				BLSTID:     hotspot.BLSTID,
				NameRecord: hotspot.NameRecord,
				Rectangle: XMLRectangle{
					Left:   hotspot.Left,
					Top:    hotspot.Top,
					Right:  hotspot.Right,
					Bottom: hotspot.Bottom,
				},
				MouseCursor: hotspot.MouseCursor,
				Index:       hotspot.Index,
				Type: func() string {
					if hotspot.U2 == 1 {
						return "Zip Mode"
					}
					return "Ordinary"
				}(),
				ScriptSize: hotspot.ScriptSize,
			}

			// Convert hotspot script if available
			if hotspot.ScriptSize > 0 {
				// Generate hex dump for hotspot script (optimized)
				xmlHotspot.HexDump.Data = generateOptimizedHexDump(hotspot.ScriptData)

				xmlHotspot.Script = p.parseHotspotScriptToXML(hotspot, output.Name, i+1)
			}

			xmlCard.Hotspots.Hotspots = append(xmlCard.Hotspots.Hotspots, xmlHotspot)
		}
	} else {
		xmlCard.Hotspots = XMLHotspots{
			Count:   0,
			Comment: "No hotspots associated with this card",
		}
	}

	// Convert picture list
	if card.PLSTData != nil && len(card.PLSTData.Records) > 0 {
		xmlCard.PictureList = XMLPictureList{
			Count: len(card.PLSTData.Records),
		}

		for i, record := range card.PLSTData.Records {
			xmlRecord := XMLPLSTRecord{
				ID:    i + 1,
				Index: record.Index,
				Image: XMLImage{
					TBmpID: record.BitmapID,
				},
				Rectangle: XMLRectangle{
					Left:   int16(record.Left),
					Top:    int16(record.Top),
					Right:  int16(record.Right),
					Bottom: int16(record.Bottom),
				},
			}

			// Try to get the actual image name
			imageName := p.registry.GetTBMPName(record.BitmapID)
			if imageName != "" {
				xmlRecord.Image.Name = imageName
			}

			xmlCard.PictureList.Records = append(xmlCard.PictureList.Records, xmlRecord)
		}
	} else {
		xmlCard.PictureList = XMLPictureList{
			Count:   0,
			Comment: "No picture list associated with this card",
		}
	}

	// Convert main script (always include, even if empty)
	if card.ScriptSize > 0 {
		xmlCard.MainScript = p.parseMainScriptToXML(card, output.Name)
	} else {
		// Create empty main script structure
		xmlCard.MainScript = &XMLMainScript{
			HexDump: XMLHexDump{Data: ""},
			ParsedScript: XMLScript{
				HandlerCount: 0,
				Error:        "No script data available",
			},
		}
	}

	return xmlCard
}

// parseHotspotScriptToXML converts a hotspot script to XML format
func (p *Processor) parseHotspotScriptToXML(hotspot HotspotRecord, cardName string, hotspotID int) *XMLScript {
	xmlScript := &XMLScript{}

	// Try to parse the script directly from bytes (optimized)
	if script, err := ParseScriptFromBytes(hotspot.ScriptData, p.registry); err == nil {
		xmlScript.HandlerCount = int(script.HandlerCount)

		for h, handler := range script.Handlers {
			xmlHandler := XMLHandler{
				ID:           h + 1,
				EventType:    handler.EventType,
				EventName:    handler.EventName,
				CommandCount: int(handler.CmdCount),
			}

			for c, cmd := range handler.Commands {
				// Generate text on-demand
				if cmd.Text == "" {
					cmd.Text = generateCommandText(&cmd, p.registry)
				}

				xmlCommand := XMLCommand{
					ID:       c + 1,
					Cmd:      cmd.Cmd,
					ArgCount: cmd.ArgCount,
					Text:     cmd.Text,
				}
				xmlHandler.Commands = append(xmlHandler.Commands, xmlCommand)
			}
			xmlScript.Handlers = append(xmlScript.Handlers, xmlHandler)
		}
	} else {
		xmlScript.Error = fmt.Sprintf("Error parsing script: %v", err)
	}

	return xmlScript
}

// parseMainScriptToXML converts the main card script to XML format
func (p *Processor) parseMainScriptToXML(card *CardResource, cardName string) *XMLMainScript {
	xmlMainScript := &XMLMainScript{}

	// Convert hex dump to single line (optimized)
	xmlMainScript.HexDump.Data = generateOptimizedHexDump(card.ScriptData)

	// Try to parse the script directly from bytes (optimized)
	if script, err := ParseScriptFromBytes(card.ScriptData, p.registry); err == nil {
		xmlMainScript.ParsedScript.HandlerCount = int(script.HandlerCount)

		for i, handler := range script.Handlers {
			xmlHandler := XMLHandler{
				ID:           i + 1,
				EventType:    handler.EventType,
				EventName:    handler.EventName,
				CommandCount: int(handler.CmdCount),
			}

			for j, cmd := range handler.Commands {
				// Generate text on-demand
				if cmd.Text == "" {
					cmd.Text = generateCommandText(&cmd, p.registry)
				}

				xmlCommand := XMLCommand{
					ID:       j + 1,
					Cmd:      cmd.Cmd,
					ArgCount: cmd.ArgCount,
					Text:     cmd.Text,
				}
				xmlHandler.Commands = append(xmlHandler.Commands, xmlCommand)
			}
			xmlMainScript.ParsedScript.Handlers = append(xmlMainScript.ParsedScript.Handlers, xmlHandler)
		}
	} else {
		xmlMainScript.ParsedScript.Error = fmt.Sprintf("Error parsing script: %v", err)
	}

	return xmlMainScript
}

// DumpCardResource dumps a CARD resource as an XML file
func (p *Processor) DumpCardResource(output types.MohawkOutputStream) {
	card, err := p.ParseCardResource(output)
	if err != nil {
		logger.S().Errorf("Error parsing CARD resource: %v", err)
		return
	}

	// Create output filename
	filename := output.Name + ".CARD"

	// Skip if file already exists (optimized check using os.Create with O_EXCL)
	outputFile, err := os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		if os.IsExist(err) {
			return // File exists, skip silently for performance
		}
		logger.S().Errorf("Could not open file '%s' for output: %v", filename, err)
		return
	}
	defer outputFile.Close()

	// Convert to XML structure
	xmlCard := p.convertToXMLCard(card, output)

	// Basic validation of XML structure (simplified)
	if xmlCard.Metadata.Name == "" {
		return // Skip silently for performance
	}

	// Marshal to XML with proper indentation
	xmlData, err := xml.MarshalIndent(xmlCard, "", "  ")
	if err != nil {
		logger.S().Errorf("Error marshaling XML for '%s': %v", output.Name, err)
		return
	}

	// Convert XML data to string and fix HTML entity encoding
	xmlString := replaceHTMLEntitiesOptimized(string(xmlData))

	// Write XML header and data in a single operation
	var header strings.Builder
	header.Grow(len(xmlString) + 200) // Pre-allocate capacity
	header.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	header.WriteString("<!-- Riven CARD Resource: ")
	header.WriteString(output.Name)
	header.WriteString(" -->\n")
	if output.OriginalName != "" {
		header.WriteString("<!-- Original RNAME: ")
		header.WriteString(output.OriginalName)
		header.WriteString(" -->\n")
	}
	header.WriteString("<!-- Generated by Riven MHK Extractor -->\n\n")
	header.WriteString(xmlString)
	header.WriteString("\n")

	// Write everything in a single operation
	outputFile.WriteString(header.String())
}
