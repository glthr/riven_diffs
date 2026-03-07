package utils

import (
	"encoding/binary"
	"fmt"
)

// ValidateBufferSize checks if the buffer has enough data for the requested read.
func ValidateBufferSize(data []byte, offset, size int) error {
	if offset < 0 || size < 0 {
		return fmt.Errorf("invalid offset or size: offset=%d, size=%d", offset, size)
	}
	if offset+size > len(data) {
		return fmt.Errorf("buffer too small: need %d bytes, have %d bytes", offset+size, len(data))
	}
	return nil
}

// ReadUint16BEFromBytes reads a big-endian uint16 from a byte slice with bounds checking.
func ReadUint16BEFromBytes(data []byte, offset int) (uint16, error) {
	if err := ValidateBufferSize(data, offset, 2); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(data[offset : offset+2]), nil
}

// ReadUint32BEFromBytes reads a big-endian uint32 from a byte slice with bounds checking.
func ReadUint32BEFromBytes(data []byte, offset int) (uint32, error) {
	if err := ValidateBufferSize(data, offset, 4); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(data[offset : offset+4]), nil
}
