package cli

import (
	"encoding/binary"
	"strconv"
)

// ConvertTagStringToUint32 converts a tag string to uint32.
func ConvertTagStringToUint32(tagStr string) uint32 {
	return binary.BigEndian.Uint32([]byte(tagStr))
}

// ConvertIDStringToUint16 converts an ID string to uint16.
func ConvertIDStringToUint16(idStr string) (uint16, error) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}
	return uint16(id), nil
}
