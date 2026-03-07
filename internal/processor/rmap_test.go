package processor

import (
	"os"
	"testing"

	"mhk_extractor/internal/types"
)

func TestParseRMAPResource(t *testing.T) {
	// Create test data: a simple RMAP with 3 records
	// Each record is 4 bytes (uint32)
	testData := []byte{
		// Record 0: card code 0x000310d9 (should map to card ID 0)
		0x00, 0x03, 0x10, 0xd9,
		// Record 1: card code 0x00020001 (should map to card ID 1)
		0x00, 0x02, 0x00, 0x01,
		// Record 2: card code 0x00010002 (should map to card ID 2)
		0x00, 0x01, 0x00, 0x02,
	}

	// Create a temporary file for testing
	tmpFile, err := os.CreateTemp("", "rmap_test")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	// Write test data to the file
	_, err = tmpFile.Write(testData)
	if err != nil {
		t.Fatalf("Failed to write test data: %v", err)
	}

	// Create a mock output stream
	output := types.MohawkOutputStream{
		Stream: tmpFile,
		Offset: 0,
		Size:   uint32(len(testData)),
		ID:     1,
		Tag:    0x524D4150, // "RMAP"
		Name:   "test_rmap",
	}

	// Parse the RMAP resource
	rmap, err := ParseRMAPResource(output)
	if err != nil {
		t.Fatalf("Failed to parse RMAP resource: %v", err)
	}

	// Verify the parsed data
	if rmap.RecordCount != 3 {
		t.Fatalf("Expected 3 records, got %d", rmap.RecordCount)
	}

	// Test card code to card ID mapping
	testCases := []struct {
		cardCode uint32
		expected int
	}{
		{0x000310d9, 0},  // Should map to card ID 0
		{0x00020001, 1},  // Should map to card ID 1
		{0x00010002, 2},  // Should map to card ID 2
		{0x99999999, -1}, // Should not be found
	}

	for _, tc := range testCases {
		cardID := rmap.GetCardIDByCode(tc.cardCode)
		if cardID != tc.expected {
			t.Errorf("Card code 0x%08x: expected card ID %d, got %d", tc.cardCode, tc.expected, cardID)
		}
	}

	// Test card ID to card code mapping
	reverseTestCases := []struct {
		cardID   int
		expected uint32
	}{
		{0, 0x000310d9}, // Card ID 0 should map to card code 0x000310d9
		{1, 0x00020001}, // Card ID 1 should map to card code 0x00020001
		{2, 0x00010002}, // Card ID 2 should map to card code 0x00010002
		{-1, 0},         // Invalid card ID should return 0
		{999, 0},        // Out of range card ID should return 0
	}

	for _, tc := range reverseTestCases {
		cardCode := rmap.GetCardCodeByID(tc.cardID)
		if cardCode != tc.expected {
			t.Errorf("Card ID %d: expected card code 0x%08x, got 0x%08x", tc.cardID, tc.expected, cardCode)
		}
	}
}

func TestRMAPRegistry(t *testing.T) {
	// Create a test RMAP resource
	rmap := &RMAPResource{
		RecordCount: 1,
		Records: []RMAPRecord{
			{CardCode: 0x000310d9},
		},
	}

	// Test registration and retrieval
	resourceID := uint16(42)
	registry := NewRegistry()
	registry.RegisterRMAPData(resourceID, rmap)

	// Retrieve the data
	retrieved := registry.GetRMAPData(resourceID)
	if retrieved == nil {
		t.Fatal("Failed to retrieve RMAP data")
	}

	// Verify the data
	if retrieved.RecordCount != 1 {
		t.Errorf("Expected 1 record, got %d", retrieved.RecordCount)
	}

	if retrieved.Records[0].CardCode != 0x000310d9 {
		t.Errorf("Expected card code 0x000310d9, got 0x%08x", retrieved.Records[0].CardCode)
	}

	// Test lookup
	cardID := retrieved.GetCardIDByCode(0x000310d9)
	if cardID != 0 {
		t.Errorf("Expected card ID 0, got %d", cardID)
	}
}

func TestRMAPIntegrationWithCommand27(t *testing.T) {
	// Create a test RMAP resource with the specific card code from INTERSTACK_DEBUG.md
	rmap := &RMAPResource{
		RecordCount: 1000, // Large enough to include card 810
		Records:     make([]RMAPRecord, 1000),
	}

	// Set up the mapping: card code 0x000310d9 should map to card ID 810
	rmap.Records[810] = RMAPRecord{CardCode: 0x000310d9}

	// Register the RMAP data
	registry := NewRegistry()
	registry.RegisterRMAPData(1, rmap)

	// Test that the mapping works
	cardID := rmap.GetCardIDByCode(0x000310d9)
	if cardID != 810 {
		t.Errorf("Expected card ID 810 for card code 0x000310d9, got %d", cardID)
	}

	// Test reverse mapping
	cardCode := rmap.GetCardCodeByID(810)
	if cardCode != 0x000310d9 {
		t.Errorf("Expected card code 0x000310d9 for card ID 810, got 0x%08x", cardCode)
	}
}
