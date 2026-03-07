package constants

import (
	"testing"
)

func TestStringToUint32(t *testing.T) {
	tests := []struct {
		input    string
		expected uint32
	}{
		{"MHWK", 0x4D48574B},
		{"RSRC", 0x52535243},
		{"tMOV", 0x744D4F56},
		{"MIDI", 0x4D494449},
		{"WAVE", 0x57415645},
	}

	for _, test := range tests {
		result := StringToUint32(test.input)
		if result != test.expected {
			t.Errorf("StringToUint32(%q) = 0x%08X, want 0x%08X", test.input, result, test.expected)
		}
	}
}

func TestUint32ToString(t *testing.T) {
	tests := []struct {
		input    uint32
		expected string
	}{
		{0x4D48574B, "MHWK"},
		{0x52535243, "RSRC"},
		{0x744D4F56, "tMOV"},
		{0x4D494449, "MIDI"},
		{0x57415645, "WAVE"},
	}

	for _, test := range tests {
		result := Uint32ToString(test.input)
		if result != test.expected {
			t.Errorf("Uint32ToString(0x%08X) = %q, want %q", test.input, result, test.expected)
		}
	}
}

func TestRoundTripConversion(t *testing.T) {
	// Test that converting string -> uint32 -> string gives the same result
	testStrings := []string{"MHWK", "RSRC", "tMOV", "MIDI", "WAVE", "tWAV", "tMID"}

	for _, s := range testStrings {
		u := StringToUint32(s)
		result := Uint32ToString(u)
		if result != s {
			t.Errorf("Round trip conversion failed: %q -> 0x%08X -> %q", s, u, result)
		}
	}
}
