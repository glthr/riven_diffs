package cli

import (
	"fmt"
	"testing"
)

func TestConvertTagStringToUint32(t *testing.T) {
	tests := []struct {
		name     string
		tagStr   string
		expected uint32
	}{
		{"CARD tag", "CARD", 0x43415244},
		{"HSPT tag", "HSPT", 0x48535054},
		{"PLST tag", "PLST", 0x504C5354},
		{"tBMP tag", "tBMP", 0x74424D50},
		{"tWAV tag", "tWAV", 0x74574156},
		{"tMOV tag", "tMOV", 0x744D4F56},
		{"Empty string", "    ", 0x20202020},
		{"Short string", "ABC ", 0x41424320},
		{"Long string", "ABCDEF", 0x41424344},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertTagStringToUint32(tt.tagStr)
			if result != tt.expected {
				t.Errorf("ConvertTagStringToUint32(%q) = 0x%08x, want 0x%08x",
					tt.tagStr, result, tt.expected)
			}
		})
	}
}

func TestConvertIDStringToUint16(t *testing.T) {
	tests := []struct {
		name        string
		idStr       string
		expected    uint16
		expectError bool
	}{
		{"Zero", "0", 0, false},
		{"One", "1", 1, false},
		{"Large number", "65535", 65535, false},
		{"Invalid decimal", "abc", 0, true},
		{"Empty string", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ConvertIDStringToUint16(tt.idStr)

			if tt.expectError {
				if err == nil {
					t.Errorf("ConvertIDStringToUint16(%q) expected error, got nil", tt.idStr)
				}
			} else {
				if err != nil {
					t.Errorf("ConvertIDStringToUint16(%q) unexpected error: %v", tt.idStr, err)
				}
				if result != tt.expected {
					t.Errorf("ConvertIDStringToUint16(%q) = %d, want %d",
						tt.idStr, result, tt.expected)
				}
			}
		})
	}
}

func TestParseArguments(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectError bool
		checkResult func(*ParseResult) error
	}{
		{
			name: "Basic extraction",
			args: []string{"test.mhk"},
			checkResult: func(result *ParseResult) error {
				if result.ArchiveFile != "test.mhk" {
					return fmt.Errorf("ArchiveFile = %q, want %q", result.ArchiveFile, "test.mhk")
				}
				if result.DoConversion {
					return fmt.Errorf("DoConversion = %v, want %v", result.DoConversion, false)
				}
				return nil
			},
		},
		{
			name: "Cards conversion",
			args: []string{"--cards", "test.mhk"},
			checkResult: func(result *ParseResult) error {
				if result.ArchiveFile != "test.mhk" {
					return fmt.Errorf("ArchiveFile = %q, want %q", result.ArchiveFile, "test.mhk")
				}
				if !result.DoConversion {
					return fmt.Errorf("DoConversion = %v, want %v", result.DoConversion, true)
				}
				return nil
			},
		},
		{
			name: "Specific resource",
			args: []string{"test.mhk", "CARD", "1"},
			checkResult: func(result *ParseResult) error {
				if result.ArchiveFile != "test.mhk" {
					return fmt.Errorf("ArchiveFile = %q, want %q", result.ArchiveFile, "test.mhk")
				}
				if result.TagStr != "CARD" {
					return fmt.Errorf("TagStr = %q, want %q", result.TagStr, "CARD")
				}
				if result.IDStr != "1" {
					return fmt.Errorf("IDStr = %q, want %q", result.IDStr, "1")
				}
				return nil
			},
		},

		{
			name: "No file table index",
			args: []string{"--no-ftindex", "test.mhk"},
			checkResult: func(result *ParseResult) error {
				if result.FileTableIndex {
					return fmt.Errorf("FileTableIndex = %v, want %v", result.FileTableIndex, false)
				}
				return nil
			},
		},
		{
			name: "No file table flags",
			args: []string{"--no-ftflags", "test.mhk"},
			checkResult: func(result *ParseResult) error {
				if result.FileTableFlags {
					return fmt.Errorf("FileTableFlags = %v, want %v", result.FileTableFlags, false)
				}
				return nil
			},
		},
		{
			name:        "No arguments",
			args:        []string{},
			expectError: true,
		},
		{
			name:        "Invalid flag",
			args:        []string{"--invalid", "test.mhk"},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseArguments(tt.args)

			if tt.expectError {
				if err == nil {
					t.Errorf("ParseArguments(%v) expected error, got nil", tt.args)
				}
			} else {
				if err != nil {
					t.Errorf("ParseArguments(%v) unexpected error: %v", tt.args, err)
					return
				}

				if tt.checkResult != nil {
					if err := tt.checkResult(result); err != nil {
						t.Errorf("ParseArguments(%v) result validation failed: %v", tt.args, err)
					}
				}
			}
		})
	}
}

func TestParseArgumentsHelp(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectHelp  bool
		expectError bool
	}{
		{"Normal args", []string{"test.mhk"}, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseArguments(tt.args)

			if tt.expectError {
				if err == nil {
					t.Errorf("ParseArguments(%v) expected error, got nil", tt.args)
				}
			} else {
				if err != nil {
					t.Errorf("ParseArguments(%v) unexpected error: %v", tt.args, err)
					return
				}

				if tt.expectHelp {
					if !result.ShowHelp && !result.ShowVersion {
						t.Errorf("ParseArguments(%v) expected help/version flag, got ShowHelp=%v, ShowVersion=%v",
							tt.args, result.ShowHelp, result.ShowVersion)
					}
				}
			}
		})
	}
}
