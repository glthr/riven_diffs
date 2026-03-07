package utils

import (
	"bytes"
	"testing"
)

func TestTagToString(t *testing.T) {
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
		{"Non-printable chars", 0x00000000, "...."},
		{"Mixed chars", 0x41424300, "ABC."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TagToString(tt.tag)
			if result != tt.expected {
				t.Errorf("TagToString(0x%08x) = %s, want %s", tt.tag, result, tt.expected)
			}
		})
	}
}

func TestReadUint16BE(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected uint16
	}{
		{"Zero", []byte{0x00, 0x00}, 0},
		{"One", []byte{0x00, 0x01}, 1},
		{"Max value", []byte{0xFF, 0xFF}, 65535},
		{"Big endian test", []byte{0x12, 0x34}, 0x1234},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bytes.NewReader(tt.data)
			result := ReadUint16BE(reader)
			if result != tt.expected {
				t.Errorf("ReadUint16BE() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestReadUint32BE(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected uint32
	}{
		{"Zero", []byte{0x00, 0x00, 0x00, 0x00}, 0},
		{"One", []byte{0x00, 0x00, 0x00, 0x01}, 1},
		{"Max value", []byte{0xFF, 0xFF, 0xFF, 0xFF}, 4294967295},
		{"Big endian test", []byte{0x12, 0x34, 0x56, 0x78}, 0x12345678},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bytes.NewReader(tt.data)
			result := ReadUint32BE(reader)
			if result != tt.expected {
				t.Errorf("ReadUint32BE() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestReadUint16LE(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected uint16
	}{
		{"Zero", []byte{0x00, 0x00}, 0},
		{"One", []byte{0x01, 0x00}, 1},
		{"Max value", []byte{0xFF, 0xFF}, 65535},
		{"Little endian test", []byte{0x34, 0x12}, 0x1234},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bytes.NewReader(tt.data)
			result := ReadUint16LE(reader)
			if result != tt.expected {
				t.Errorf("ReadUint16LE() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestReadUint32LE(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected uint32
	}{
		{"Zero", []byte{0x00, 0x00, 0x00, 0x00}, 0},
		{"One", []byte{0x01, 0x00, 0x00, 0x00}, 1},
		{"Max value", []byte{0xFF, 0xFF, 0xFF, 0xFF}, 4294967295},
		{"Little endian test", []byte{0x78, 0x56, 0x34, 0x12}, 0x12345678},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bytes.NewReader(tt.data)
			result := ReadUint32LE(reader)
			if result != tt.expected {
				t.Errorf("ReadUint32LE() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestReadByte(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected byte
	}{
		{"Zero", []byte{0x00}, 0},
		{"One", []byte{0x01}, 1},
		{"Max value", []byte{0xFF}, 255},
		{"Random value", []byte{0x42}, 0x42},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bytes.NewReader(tt.data)
			result := ReadByte(reader)
			if result != tt.expected {
				t.Errorf("ReadByte() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestCopyBytes(t *testing.T) {
	tests := []struct {
		name     string
		srcData  []byte
		count    uint32
		expected []byte
	}{
		{"Empty", []byte{}, 0, []byte{}},
		{"Small data", []byte{1, 2, 3, 4}, 4, []byte{1, 2, 3, 4}},
		{"Partial copy", []byte{1, 2, 3, 4}, 2, []byte{1, 2}},
		{"Large data", make([]byte, 10000), 10000, make([]byte, 10000)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := bytes.NewReader(tt.srcData)
			dst := &bytes.Buffer{}

			CopyBytes(src, dst, tt.count)

			result := dst.Bytes()
			if len(result) != len(tt.expected) {
				t.Errorf("CopyBytes() copied %d bytes, want %d", len(result), len(tt.expected))
			}

			if !bytes.Equal(result, tt.expected) {
				t.Errorf("CopyBytes() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestReadString(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected string
	}{
		{"Empty string", []byte{0x00}, ""},
		{"Simple string", []byte{'H', 'e', 'l', 'l', 'o', 0x00}, "Hello"},
		{"String with null", []byte{'T', 'e', 's', 't', 0x00, 'i', 'g', 'n', 'o', 'r', 'e', 'd'}, "Test"},
		{"No null terminator", []byte{'N', 'o', ' ', 'n', 'u', 'l', 'l'}, "No null"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bytes.NewReader(tt.data)
			result := ReadString(reader)
			if result != tt.expected {
				t.Errorf("ReadString() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestReadStringWithEOF(t *testing.T) {
	// Test reading string that hits EOF before null terminator
	reader := bytes.NewReader([]byte{'T', 'e', 's', 't'})
	result := ReadString(reader)
	expected := "Test"
	if result != expected {
		t.Errorf("ReadString() with EOF = %q, want %q", result, expected)
	}
}

func TestReadStringEmptyReader(t *testing.T) {
	// Test reading from empty reader
	reader := bytes.NewReader([]byte{})
	result := ReadString(reader)
	expected := ""
	if result != expected {
		t.Errorf("ReadString() from empty reader = %q, want %q", result, expected)
	}
}
