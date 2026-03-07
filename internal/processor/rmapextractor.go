package processor

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/logger"
)

// RMAPEntry represents a single RMAP entry with card code and card ID
type RMAPEntry struct {
	CardCode  uint32 // 32-bit navigation code
	CardID    uint16 // Card ID (record index)
	StackName string // Stack name this RMAP belongs to
}

// RMAPExtractor provides functionality to extract and analyze RMAP resources
type RMAPExtractor struct {
	entries map[string][]RMAPEntry // Stack name -> RMAP entries
}

// NewRMAPExtractor creates a new RMAP extractor
func NewRMAPExtractor() *RMAPExtractor {
	return &RMAPExtractor{
		entries: make(map[string][]RMAPEntry),
	}
}

// ExtractRMAPFromMHK extracts RMAP resources from a Mohawk archive
func (re *RMAPExtractor) ExtractRMAPFromMHK(mhkFile string, stackName string) error {
	// Read the MHK file
	data, err := os.ReadFile(mhkFile)
	if err != nil {
		return fmt.Errorf("could not read MHK file %s: %v", mhkFile, err)
	}

	// Parse the Mohawk archive structure
	return re.parseMohawkArchive(data, stackName)
}

// parseMohawkArchive parses the Mohawk archive structure to find RMAP resources
func (re *RMAPExtractor) parseMohawkArchive(data []byte, stackName string) error {
	if len(data) < 8 {
		return fmt.Errorf("file too small to be a valid Mohawk archive")
	}

	// Check IFF header
	signature := string(data[0:4])
	if signature != "MHWK" {
		return fmt.Errorf("invalid Mohawk signature: %s", signature)
	}

	// Read file size
	fileSize := binary.BigEndian.Uint32(data[4:8])
	logger.S().Debugf("MHK file size: %d bytes", fileSize)

	// Look for RSRC chunk
	rsrcOffset := re.findRSRCChunk(data)
	if rsrcOffset == -1 {
		return fmt.Errorf("could not find RSRC chunk")
	}

	// Parse RSRC header
	return re.parseRSRCHeader(data[rsrcOffset:], stackName)
}

// findRSRCChunk finds the RSRC chunk in the Mohawk archive
func (re *RMAPExtractor) findRSRCChunk(data []byte) int {
	for i := 0; i < len(data)-4; i++ {
		if string(data[i:i+4]) == "RSRC" {
			return i
		}
	}
	return -1
}

// parseRSRCHeader parses the RSRC header and resource directory
func (re *RMAPExtractor) parseRSRCHeader(data []byte, stackName string) error {
	if len(data) < 20 {
		return fmt.Errorf("RSRC header too small")
	}

	// Parse RSRC header fields
	version := binary.BigEndian.Uint16(data[4:6])
	totalFileSize := binary.BigEndian.Uint32(data[8:12])
	resourceDirOffset := binary.BigEndian.Uint32(data[12:16])
	fileTableOffset := binary.BigEndian.Uint16(data[16:18])
	fileTableSize := binary.BigEndian.Uint16(data[18:20])

	logger.S().Debugf("RSRC Version: 0x%04x", version)
	logger.S().Debugf("Total File Size: %d", totalFileSize)
	logger.S().Debugf("Resource Dir Offset: %d", resourceDirOffset)
	logger.S().Debugf("File Table Offset: %d", fileTableOffset)
	logger.S().Debugf("File Table Size: %d", fileTableSize)

	// Calculate absolute resource directory offset
	absoluteResourceDirOffset := int(resourceDirOffset) + 0x0C

	// Parse type table
	return re.parseTypeTable(data, absoluteResourceDirOffset, stackName)
}

// parseTypeTable parses the resource type table to find RMAP resources
func (re *RMAPExtractor) parseTypeTable(data []byte, resourceDirOffset int, stackName string) error {
	if resourceDirOffset >= len(data) {
		return fmt.Errorf("resource directory offset out of bounds")
	}

	// Read type table header
	if resourceDirOffset+4 > len(data) {
		return fmt.Errorf("type table header out of bounds")
	}

	nameListOffset := binary.BigEndian.Uint16(data[resourceDirOffset : resourceDirOffset+2])
	numTypes := binary.BigEndian.Uint16(data[resourceDirOffset+2 : resourceDirOffset+4])

	logger.S().Debugf("Name List Offset: %d", nameListOffset)
	logger.S().Debugf("Number of Types: %d", numTypes)

	// Parse type entries
	typeTableOffset := resourceDirOffset + 4
	for i := 0; i < int(numTypes); i++ {
		entryOffset := typeTableOffset + i*8
		if entryOffset+8 > len(data) {
			return fmt.Errorf("type table entry out of bounds")
		}

		resourceType := string(data[entryOffset : entryOffset+4])
		resourceTableOffset := binary.BigEndian.Uint16(data[entryOffset+4 : entryOffset+6])

		// Check if this is RMAP
		if resourceType == "RMAP" {
			return re.parseRMAPResources(data, resourceDirOffset+int(resourceTableOffset), stackName)
		}
	}

	return fmt.Errorf("no RMAP resources found")
}

// parseRMAPResources parses RMAP resources from the resource table
func (re *RMAPExtractor) parseRMAPResources(data []byte, tableOffset int, stackName string) error {
	if tableOffset >= len(data) {
		return fmt.Errorf("RMAP table offset out of bounds")
	}

	// Read resource count
	if tableOffset+2 > len(data) {
		return fmt.Errorf("RMAP table header out of bounds")
	}

	resourceCount := binary.BigEndian.Uint16(data[tableOffset : tableOffset+2])

	// Parse resource entries
	entryOffset := tableOffset + 2
	for i := 0; i < int(resourceCount); i++ {
		if entryOffset+4 > len(data) {
			return fmt.Errorf("RMAP resource entry out of bounds")
		}

		resourceID := binary.BigEndian.Uint16(data[entryOffset : entryOffset+2])
		fileTableIndex := binary.BigEndian.Uint16(data[entryOffset+2 : entryOffset+4])

		// Extract RMAP data
		if err := re.extractRMAPData(data, int(fileTableIndex-1), resourceID, stackName); err != nil {
			// Silently skip failed RMAP extractions
		}

		entryOffset += 4
	}

	return nil
}

// extractRMAPData extracts the actual RMAP data from a file table entry
func (re *RMAPExtractor) extractRMAPData(data []byte, fileTableIndex int, resourceID uint16, stackName string) error {
	// This is a simplified implementation
	// In a full implementation, we would:
	// 1. Parse the file table to get data offset and size
	// 2. Read the RMAP data from that offset
	// 3. Parse the RMAP binary format

	// For now, we'll create a placeholder entry
	entry := RMAPEntry{
		CardCode:  0,          // Would be extracted from RMAP data
		CardID:    resourceID, // Use resource ID as card ID for now
		StackName: stackName,
	}

	re.entries[stackName] = append(re.entries[stackName], entry)
	return nil
}

// GetRMAPEntries returns all RMAP entries for a stack
func (re *RMAPExtractor) GetRMAPEntries(stackName string) []RMAPEntry {
	if entries, exists := re.entries[stackName]; exists {
		result := make([]RMAPEntry, len(entries))
		copy(result, entries)
		return result
	}
	return nil
}

// FindCardCodeMapping finds the card ID for a given card code
func (re *RMAPExtractor) FindCardCodeMapping(cardCode uint32, stackName string) *RMAPEntry {
	if entries, exists := re.entries[stackName]; exists {
		for _, entry := range entries {
			if entry.CardCode == cardCode {
				return &entry
			}
		}
	}
	return nil
}

// GenerateRMAPReport generates a report of RMAP mappings
func (re *RMAPExtractor) GenerateRMAPReport(outputDir string) error {
	var result strings.Builder

	result.WriteString("# Riven RMAP Analysis Report\n\n")
	result.WriteString("Analysis of RMAP (Resource Map) resources and card code mappings.\n\n")

	// Count total entries
	totalEntries := 0
	for stackName, entries := range re.entries {
		result.WriteString(fmt.Sprintf("## %s\n\n", stackName))
		result.WriteString(fmt.Sprintf("**Total RMAP Entries**: %d\n\n", len(entries)))

		if len(entries) > 0 {
			result.WriteString("| Card Code | Card ID | Description |\n")
			result.WriteString("|-----------|---------|-------------|\n")

			for _, entry := range entries {
				result.WriteString(fmt.Sprintf("| `0x%08x` | %d | RMAP entry |\n",
					entry.CardCode, entry.CardID))
			}
		}

		result.WriteString("\n")
		totalEntries += len(entries)
	}

	result.WriteString(fmt.Sprintf("## Summary\n\n"))
	result.WriteString(fmt.Sprintf("- **Total RMAP Entries**: %d\n", totalEntries))

	// Write report
	reportFile := filepath.Join(outputDir, "rmap_analysis_report.md")
	if err := os.WriteFile(reportFile, []byte(result.String()), 0644); err != nil {
		return fmt.Errorf("could not write RMAP report: %v", err)
	}

	// Report generated silently
	return nil
}
