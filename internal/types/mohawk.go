package types

import "os"

// MohawkOutputStream represents an output stream for extracted resources
type MohawkOutputStream struct {
	Stream       *os.File
	Tag          uint32
	ID           uint32
	Index        uint32
	Offset       uint32
	Size         uint32
	Flags        byte
	Name         string
	SourceFile   string // Source MHK filename for stack mapping
	OriginalName string // Original RNAME from the archive (preserved for resource identification)
}

// FileTable represents a file table entry
type FileTable struct {
	Offset   uint32
	DataSize uint32
	Flags    byte
	Unk      uint16
}

// ResourceTableEntry represents a resource table entry
type ResourceTableEntry struct {
	ID    uint16
	Index uint16
}

// NameTableEntry represents a name table entry
type NameTableEntry struct {
	Offset uint16
	Index  uint16
	Name   string
}

// ResourceTable represents a resource table
type ResourceTable struct {
	Resources uint16
	Entries   []ResourceTableEntry
}

// NameTable represents a name table
type NameTable struct {
	Num     uint16
	Entries []NameTableEntry
}

// TypeEntry represents a type entry
type TypeEntry struct {
	Tag                 uint32
	ResourceTableOffset uint16
	NameTableOffset     uint16
	ResTable            ResourceTable
	NameTable           NameTable
}

// TypeTable represents a type table
type TypeTable struct {
	NameOffset    uint16
	ResourceTypes uint16
}

// RSRC represents the RSRC structure
type RSRC struct {
	Version         uint16
	Compaction      uint16
	Filesize        uint32
	AbsOffset       uint32
	FileTableOffset uint16
	FileTableSize   uint16
}

// Archive represents a Mohawk archive
type Archive struct {
	File            *os.File
	CurFile         string
	FileSize        uint32
	RSRC            RSRC
	TypeTable       TypeTable
	Types           []TypeEntry
	FileTable       []FileTable
	FileTableAmount uint32
	CurExType       uint32
	CurExTypeIndex  uint32
}
