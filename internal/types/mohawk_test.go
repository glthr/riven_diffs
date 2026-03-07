package types

import (
	"testing"
)

func TestMohawkOutputStream(t *testing.T) {
	// Test creating a MohawkOutputStream
	output := MohawkOutputStream{
		Stream:     nil,        // We can't easily create a real file in tests
		Tag:        0x43415244, // CARD
		ID:         1,
		Name:       "test_resource",
		Offset:     100,
		Size:       50,
		SourceFile: "test.mhk",
	}

	// Test basic properties
	if output.Tag != 0x43415244 {
		t.Errorf("Tag = 0x%08x, want 0x43415244", output.Tag)
	}
	if output.ID != 1 {
		t.Errorf("ID = %d, want 1", output.ID)
	}
	if output.Name != "test_resource" {
		t.Errorf("Name = %q, want %q", output.Name, "test_resource")
	}
	if output.Offset != 100 {
		t.Errorf("Offset = %d, want 100", output.Offset)
	}
	if output.Size != 50 {
		t.Errorf("Size = %d, want 50", output.Size)
	}
	if output.SourceFile != "test.mhk" {
		t.Errorf("SourceFile = %q, want %q", output.SourceFile, "test.mhk")
	}
}

func TestMohawkOutputStreamNilStream(t *testing.T) {
	output := MohawkOutputStream{
		Stream: nil,
		Tag:    0x43415244,
		ID:     1,
		Name:   "test_resource",
		Offset: 100,
		Size:   50,
	}

	if output.Stream != nil {
		t.Errorf("Stream should be nil")
	}
}

func TestMohawkOutputStreamZeroValues(t *testing.T) {
	output := MohawkOutputStream{}

	if output.Tag != 0 {
		t.Errorf("Tag = 0x%08x, want 0", output.Tag)
	}
	if output.ID != 0 {
		t.Errorf("ID = %d, want 0", output.ID)
	}
	if output.Name != "" {
		t.Errorf("Name = %q, want empty string", output.Name)
	}
	if output.Offset != 0 {
		t.Errorf("Offset = %d, want 0", output.Offset)
	}
	if output.Size != 0 {
		t.Errorf("Size = %d, want 0", output.Size)
	}
	if output.SourceFile != "" {
		t.Errorf("SourceFile = %q, want empty string", output.SourceFile)
	}
}

func TestMohawkOutputStreamWithData(t *testing.T) {
	// Test creating a MohawkOutputStream with data properties
	output := MohawkOutputStream{
		Stream: nil,
		Tag:    0x48535054, // HSPT
		ID:     42,
		Name:   "hotspot_data",
		Offset: 200,
		Size:   5,
	}

	// Test properties
	if output.Tag != 0x48535054 {
		t.Errorf("Tag = 0x%08x, want 0x48535054", output.Tag)
	}
	if output.ID != 42 {
		t.Errorf("ID = %d, want 42", output.ID)
	}
	if output.Name != "hotspot_data" {
		t.Errorf("Name = %q, want %q", output.Name, "hotspot_data")
	}
	if output.Offset != 200 {
		t.Errorf("Offset = %d, want 200", output.Offset)
	}
	if output.Size != 5 {
		t.Errorf("Size = %d, want 5", output.Size)
	}
}

func TestMohawkOutputStreamTagConversion(t *testing.T) {
	tests := []struct {
		name     string
		tag      uint32
		expected string
	}{
		{"CARD tag", 0x43415244, "CARD"},
		{"HSPT tag", 0x48535054, "HSPT"},
		{"PLST tag", 0x504C5354, "PLST"},
		{"tBMP tag", 0x74424D50, "tBMP"},
		{"tWAV tag", 0x74574156, "tWAV"},
		{"tMOV tag", 0x744D4F56, "tMOV"},
		{"Zero tag", 0x00000000, "...."},
		{"Invalid tag", 0x12345678, ".4Vx"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Convert tag to string manually for testing
			tagStr := string([]byte{
				byte(tt.tag >> 24),
				byte(tt.tag >> 16),
				byte(tt.tag >> 8),
				byte(tt.tag),
			})

			// Replace non-printable characters with dots
			for i := 0; i < 4; i++ {
				if tagStr[i] < 32 || tagStr[i] > 126 {
					tagStr = tagStr[:i] + "." + tagStr[i+1:]
				}
			}

			if tagStr != tt.expected {
				t.Errorf("Tag string = %q, want %q", tagStr, tt.expected)
			}
		})
	}
}

func TestMohawkOutputStreamSizeLimits(t *testing.T) {
	tests := []struct {
		name     string
		size     uint32
		expected uint32
	}{
		{"Zero size", 0, 0},
		{"Small size", 100, 100},
		{"Large size", 0xFFFFFFFF, 0xFFFFFFFF},
		{"Max uint32", ^uint32(0), ^uint32(0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := MohawkOutputStream{Size: tt.size}
			if output.Size != tt.expected {
				t.Errorf("Size = %d, want %d", output.Size, tt.expected)
			}
		})
	}
}

func TestMohawkOutputStreamIDLimits(t *testing.T) {
	tests := []struct {
		name     string
		id       uint32
		expected uint32
	}{
		{"Zero ID", 0, 0},
		{"Small ID", 100, 100},
		{"Large ID", 65535, 65535},
		{"Max uint32", ^uint32(0), ^uint32(0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := MohawkOutputStream{ID: tt.id}
			if output.ID != tt.expected {
				t.Errorf("ID = %d, want %d", output.ID, tt.expected)
			}
		})
	}
}

func TestMohawkOutputStreamOffsetLimits(t *testing.T) {
	tests := []struct {
		name     string
		offset   uint32
		expected uint32
	}{
		{"Zero offset", 0, 0},
		{"Small offset", 100, 100},
		{"Large offset", 0xFFFFFFFF, 0xFFFFFFFF},
		{"Max uint32", ^uint32(0), ^uint32(0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := MohawkOutputStream{Offset: tt.offset}
			if output.Offset != tt.expected {
				t.Errorf("Offset = %d, want %d", output.Offset, tt.expected)
			}
		})
	}
}
