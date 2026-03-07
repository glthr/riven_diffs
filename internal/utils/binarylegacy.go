package utils

import "io"

// Convenience functions for binary stream parsing.
// These functions silently return zero values on read errors, which is appropriate
// for parsing binary formats where corruption is detected through data validation.
// For explicit error handling, use the corresponding *WithError variants.

func ReadUint16BE(r io.Reader) uint16 {
	val, _ := ReadUint16BEWithError(r)
	return val
}

func ReadUint32BE(r io.Reader) uint32 {
	val, _ := ReadUint32BEWithError(r)
	return val
}

func ReadUint16LE(r io.Reader) uint16 {
	val, _ := ReadUint16LEWithError(r)
	return val
}

func ReadUint32LE(r io.Reader) uint32 {
	val, _ := ReadUint32LEWithError(r)
	return val
}

func ReadByte(r io.Reader) byte {
	val, _ := ReadByteWithError(r)
	return val
}
