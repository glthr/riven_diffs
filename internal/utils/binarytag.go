package utils

import "encoding/binary"

// TagToString converts a FourCC tag to its string representation.
func TagToString(tag uint32) string {
	str := make([]byte, 4)
	binary.BigEndian.PutUint32(str, tag)

	// Replace non-printable chars with dot
	for i := 0; i < 4; i++ {
		if str[i] < 32 || str[i] > 126 {
			str[i] = '.'
		}
	}
	return string(str)
}
