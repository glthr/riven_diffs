package utils

import (
	"encoding/binary"
	"fmt"
	"io"
)

// ReadUint16BEWithError reads a big-endian uint16 from a reader with error handling.
func ReadUint16BEWithError(r io.Reader) (uint16, error) {
	var val uint16
	err := binary.Read(r, binary.BigEndian, &val)
	return val, err
}

// ReadUint32BEWithError reads a big-endian uint32 from a reader with error handling.
func ReadUint32BEWithError(r io.Reader) (uint32, error) {
	var val uint32
	err := binary.Read(r, binary.BigEndian, &val)
	return val, err
}

// ReadUint16LEWithError reads a little-endian uint16 from a reader with error handling.
func ReadUint16LEWithError(r io.Reader) (uint16, error) {
	var val uint16
	err := binary.Read(r, binary.LittleEndian, &val)
	return val, err
}

// ReadUint32LEWithError reads a little-endian uint32 from a reader with error handling.
func ReadUint32LEWithError(r io.Reader) (uint32, error) {
	var val uint32
	err := binary.Read(r, binary.LittleEndian, &val)
	return val, err
}

// ReadByteWithError reads a single byte from a reader with error handling.
func ReadByteWithError(r io.Reader) (byte, error) {
	var val byte
	err := binary.Read(r, binary.BigEndian, &val)
	return val, err
}

// ReadBytes reads exactly n bytes from a reader with error handling.
func ReadBytes(r io.Reader, n int) ([]byte, error) {
	if n <= 0 {
		return nil, fmt.Errorf("invalid read size: %d", n)
	}

	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	if err != nil {
		return nil, fmt.Errorf("failed to read %d bytes: %w", n, err)
	}
	return buf, nil
}

// CopyBytes copies a specified number of bytes from src to dst with error handling.
func CopyBytes(src io.Reader, dst io.Writer, count uint32) error {
	if count == 0 {
		return nil
	}

	const bufferSize = 8192
	buffer := make([]byte, bufferSize)
	remaining := count

	for remaining > 0 {
		toRead := remaining
		if toRead > bufferSize {
			toRead = bufferSize
		}

		n, err := src.Read(buffer[:toRead])
		if err != nil && err != io.EOF {
			return fmt.Errorf("error reading from source: %w", err)
		}
		if n == 0 {
			break
		}

		_, writeErr := dst.Write(buffer[:n])
		if writeErr != nil {
			return fmt.Errorf("error writing to destination: %w", writeErr)
		}

		remaining -= uint32(n)
	}

	return nil
}
