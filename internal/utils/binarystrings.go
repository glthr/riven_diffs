package utils

import (
	"fmt"
	"io"
	"strings"
)

// ReadStringWithError reads a null-terminated string from a reader with error handling.
func ReadStringWithError(r io.Reader) (string, error) {
	var result strings.Builder
	for {
		b, err := ReadByteWithError(r)
		if err != nil {
			return "", fmt.Errorf("error reading string: %w", err)
		}
		if b == 0 {
			break
		}
		result.WriteByte(b)
	}
	return result.String(), nil
}

// ReadStringWithMaxLength reads a null-terminated string with a maximum length limit.
func ReadStringWithMaxLength(r io.Reader, maxLength int) (string, error) {
	if maxLength <= 0 {
		return "", fmt.Errorf("invalid max length: %d", maxLength)
	}

	var result strings.Builder
	for i := 0; i < maxLength; i++ {
		b, err := ReadByteWithError(r)
		if err != nil {
			return "", fmt.Errorf("error reading string: %w", err)
		}
		if b == 0 {
			break
		}
		result.WriteByte(b)
	}
	return result.String(), nil
}

// ReadString reads a null-terminated string from a reader (legacy, no error handling).
func ReadString(r io.Reader) string {
	var result strings.Builder
	for {
		b, err := ReadByteWithError(r)
		if err != nil {
			// On error (including EOF), return what we've read so far
			break
		}
		if b == 0 {
			break
		}
		result.WriteByte(b)
	}
	return result.String()
}
