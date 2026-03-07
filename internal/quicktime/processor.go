package quicktime

import (
	"encoding/binary"
	"fmt"
	"io"

	"mhk_extractor/internal/utils"
)

// AdjustQuickTimeAtomOffsets adjusts QuickTime atom offsets
func AdjustQuickTimeAtomOffsets(src io.Reader, parentSize uint32, offset int32, dst io.Writer) error {
	const atomHeaderSize = 8 // size (4) + type (4)
	totalSize := uint32(0)

	for totalSize+atomHeaderSize < parentSize {
		atomSize := utils.ReadUint32BE(src)
		atomType := utils.ReadUint32BE(src)

		binary.Write(dst, binary.BigEndian, atomSize)
		binary.Write(dst, binary.BigEndian, atomType)

		if atomSize == 1 {
			return fmt.Errorf("64 bit extended size is not supported in QuickTime")
		}

		if atomSize < atomHeaderSize {
			return fmt.Errorf("Invalid atom size %d", atomSize)
		}

		// QuickTime atom types that need recursion
		if atomType == 0x6D6F6F76 || atomType == 0x7472616B || // moov, trak
			atomType == 0x6D646961 || atomType == 0x6D696E66 || // mdia, minf
			atomType == 0x7374626C || atomType == 0x65647473 { // stbl, edts
			// Recursively process this atom
			err := AdjustQuickTimeAtomOffsets(src, atomSize-atomHeaderSize, offset, dst)
			if err != nil {
				return err
			}
		} else if atomType == 0x636F3634 { // co64 - 64-bit chunk offset
			// Handle 64-bit chunk offset atom
			utils.CopyBytes(src, dst, 4) // Version and flags
			chunkCount := utils.ReadUint32BE(src)
			binary.Write(dst, binary.BigEndian, chunkCount)

			for i := uint32(0); i < chunkCount; i++ {
				chunkOffset := utils.ReadUint32BE(src) + uint32(offset)
				binary.Write(dst, binary.BigEndian, chunkOffset)
			}
		} else if atomType == 0x7374636F { // stco - 32-bit chunk offset
			// Handle 32-bit chunk offset atom
			utils.CopyBytes(src, dst, 4) // Version and flags
			chunkCount := utils.ReadUint32BE(src)
			binary.Write(dst, binary.BigEndian, chunkCount)

			for i := uint32(0); i < chunkCount; i++ {
				chunkOffset := utils.ReadUint32BE(src) + uint32(offset)
				binary.Write(dst, binary.BigEndian, chunkOffset)
			}
		} else {
			// Copy atom data
			utils.CopyBytes(src, dst, atomSize-atomHeaderSize)
		}

		totalSize += atomSize
	}

	return nil
}
