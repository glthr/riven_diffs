package processor

import (
	"fmt"
	"path/filepath"

	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

// RMAPRecord represents a single record in an RMAP resource
//
// According to Riven documentation:
// - Each record contains a card_code (unsigned long)
// - The record index corresponds to the card ID
// - Card codes are used in Command 27 (go to stack) to specify destination cards
type RMAPRecord struct {
	CardCode uint32 // 32-bit card code used in Command 27
}

// RMAPResource represents a parsed RMAP resource
//
// RMAP resources provide mapping between card codes and card IDs:
// - Each record contains a card_code
// - The record index (0-based) is the actual card ID
// - Command 27 uses card codes to look up destination cards
type RMAPResource struct {
	RecordCount uint32       // Number of records in the RMAP
	Records     []RMAPRecord // Array of card code records
}

// ParseRMAPResource parses an RMAP resource according to Riven specifications
func ParseRMAPResource(output types.MohawkOutputStream) (*RMAPResource, error) {
	if output.Stream == nil {
		return nil, fmt.Errorf("no stream available")
	}

	// Seek to the resource data
	output.Stream.Seek(int64(output.Offset), 0)

	rmap := &RMAPResource{}

	// Parse the RMAP structure according to specifications:
	// The RMAP is just a block of records, each containing:
	// unsigned long card_code

	// Calculate the number of records based on resource size
	// Each record is 4 bytes (unsigned long)
	rmap.RecordCount = output.Size / 4
	if rmap.RecordCount == 0 {
		return rmap, nil
	}

	rmap.Records = make([]RMAPRecord, rmap.RecordCount)

	// Parse each record
	for i := uint32(0); i < rmap.RecordCount; i++ {
		record := &rmap.Records[i]

		// unsigned long card_code
		record.CardCode = utils.ReadUint32BE(output.Stream)
	}

	return rmap, nil
}

// GetCardIDByCode looks up a card ID by its card code in the RMAP
//
// This function implements the proper card code to card ID mapping:
// - Takes a card code (from Command 27)
// - Returns the corresponding card ID (record index)
// - Returns -1 if the card code is not found
func (r *RMAPResource) GetCardIDByCode(cardCode uint32) int {
	for i, record := range r.Records {
		if record.CardCode == cardCode {
			return int(i) // Record index is the card ID
		}
	}
	return -1 // Card code not found
}

// GetCardCodeByID looks up a card code by its card ID in the RMAP
//
// This function provides reverse mapping:
// - Takes a card ID (record index)
// - Returns the corresponding card code
// - Returns 0 if the card ID is not found
func (r *RMAPResource) GetCardCodeByID(cardID int) uint32 {
	if cardID < 0 || cardID >= len(r.Records) {
		return 0
	}
	return r.Records[cardID].CardCode
}

// GlobalCardInfo represents comprehensive information about a card across all stacks
type GlobalCardInfo struct {
	CardCode    uint32 // From RMAP resource
	StackName   string // Source stack name
	CardID      uint16 // Card ID within the stack
	CardName    string // From NAME resource #1
	SourceFile  string // Source MHK file
	IsCrossLink bool   // Whether this card links to another stack
}

// generateMockCardCode generates a mock card code for testing purposes
// This is used when RMAP data isn't available to ensure card codes are displayed
func generateMockCardCode(stackName string, cardID uint16) uint32 {
	// Create a deterministic card code based on stack name and card ID
	// This ensures consistent results for testing

	// Convert stack name to a numeric value
	var stackValue uint32
	for i, char := range stackName {
		stackValue += uint32(char) * uint32(i+1)
	}

	// Combine stack value and card ID to create a unique card code
	// Use bit shifting to create a more realistic-looking card code
	cardCode := (stackValue << 16) | uint32(cardID)

	// Ensure the card code is non-zero and looks reasonable
	if cardCode == 0 {
		cardCode = uint32(cardID) + 0x1000000
	}

	return cardCode
}

// BuildGlobalCardMapping builds a comprehensive card mapping from RMAP data.
func (r *Registry) BuildGlobalCardMapping(rmapData *RMAPResource, sourceFile string) {
	if rmapData == nil || len(rmapData.Records) == 0 {
		return
	}

	// Get stack name from source file
	stackName := ""
	if sourceFile != "" {
		sourceFilename := filepath.Base(sourceFile)
		stackName = constants.GetStackName(sourceFilename)
	}

	// Convert full stack name to short stack name for card mapping lookups
	shortStackName := constants.GetShortStackNameFromFullName(stackName)

	// Register each card code with comprehensive information
	for cardID, record := range rmapData.Records {
		cardInfo := &GlobalCardInfo{
			CardCode:   record.CardCode,
			StackName:  shortStackName, // Use short stack name for consistency
			CardID:     uint16(cardID),
			SourceFile: sourceFile,
		}

		// Check if this is a cross-stack link card
		if cardMapping := constants.GetCardMapping(shortStackName, uint16(cardID)); cardMapping != nil {
			cardInfo.CardName = cardMapping.CardName
			cardInfo.IsCrossLink = true
		}

		r.RegisterGlobalCardInfo(record.CardCode, cardInfo)
	}

	// Global card mapping built silently
}
