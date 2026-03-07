package archive

import (
	"testing"

	"mhk_extractor/internal/types"
)

func TestNewMohawkArchive(t *testing.T) {
	archive := NewMohawkArchive()

	if archive == nil {
		t.Fatal("NewMohawkArchive returned nil")
	}

	if archive.CurExType != 0 {
		t.Errorf("Expected CurExType to be 0, got %d", archive.CurExType)
	}

	if archive.CurExTypeIndex != 0 {
		t.Errorf("Expected CurExTypeIndex to be 0, got %d", archive.CurExTypeIndex)
	}
}

func TestCloseArchive(t *testing.T) {
	archive := NewMohawkArchive()

	// Set some values
	archive.CurExType = 5
	archive.CurExTypeIndex = 10
	archive.CurFile = "test.mhk"
	archive.Types = make([]types.TypeEntry, 1)
	archive.FileTable = make([]types.FileTable, 1)

	CloseArchive(archive)

	if archive.CurExType != 0 {
		t.Errorf("Expected CurExType to be 0 after close, got %d", archive.CurExType)
	}

	if archive.CurExTypeIndex != 0 {
		t.Errorf("Expected CurExTypeIndex to be 0 after close, got %d", archive.CurExTypeIndex)
	}

	if archive.CurFile != "" {
		t.Errorf("Expected CurFile to be empty after close, got %s", archive.CurFile)
	}

	if archive.Types != nil {
		t.Error("Expected Types to be nil after close")
	}

	if archive.FileTable != nil {
		t.Error("Expected FileTable to be nil after close")
	}
}

func TestGetTypeIndex(t *testing.T) {
	archive := NewMohawkArchive()
	archive.Types = []types.TypeEntry{
		{Tag: 0x54455354}, // "TEST"
		{Tag: 0x44415441}, // "DATA"
	}
	archive.TypeTable.ResourceTypes = 2

	// Test existing tag
	index := getTypeIndex(archive, 0x54455354)
	if index != 0 {
		t.Errorf("Expected index 0 for tag TEST, got %d", index)
	}

	// Test non-existing tag
	index = getTypeIndex(archive, 0x4E4F4E45) // "NONE"
	if index != -1 {
		t.Errorf("Expected index -1 for non-existing tag, got %d", index)
	}
}

func TestGetIdIndex(t *testing.T) {
	archive := NewMohawkArchive()
	archive.Types = []types.TypeEntry{
		{
			ResTable: types.ResourceTable{
				Resources: 2,
				Entries: []types.ResourceTableEntry{
					{ID: 1, Index: 1},
					{ID: 2, Index: 2},
				},
			},
		},
	}

	// Test existing ID
	index := getIdIndex(archive, 0, 1)
	if index != 0 {
		t.Errorf("Expected index 0 for ID 1, got %d", index)
	}

	// Test non-existing ID
	index = getIdIndex(archive, 0, 999)
	if index != -1 {
		t.Errorf("Expected index -1 for non-existing ID, got %d", index)
	}

	// Test invalid type index
	index = getIdIndex(archive, -1, 1)
	if index != -1 {
		t.Errorf("Expected index -1 for invalid type index, got %d", index)
	}
}

func TestCreateMohawkArchive_InvalidFile(t *testing.T) {
	archive, err := CreateMohawkArchive("nonexistent.mhk")

	if err == nil {
		t.Error("Expected error for non-existent file")
	}

	if archive != nil {
		t.Error("Expected nil archive for non-existent file")
	}
}

// Benchmark tests
func BenchmarkNewMohawkArchive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewMohawkArchive()
	}
}

func BenchmarkGetTypeIndex(b *testing.B) {
	archive := NewMohawkArchive()
	archive.Types = make([]types.TypeEntry, 100)
	for i := range archive.Types {
		archive.Types[i].Tag = uint32(i)
	}
	archive.TypeTable.ResourceTypes = 100

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		getTypeIndex(archive, 50)
	}
}
