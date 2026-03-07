package archive

import (
	"fmt"
	"os"

	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

func OpenArchive(m *types.Archive, filename string) error {
	CloseArchive(m)

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	m.File = file
	m.CurFile = filename

	if err := readArchiveHeader(m); err != nil {
		return err
	}
	if err := readTypeTables(m); err != nil {
		return err
	}
	if err := readFileTable(m); err != nil {
		return err
	}
	return nil
}

func readArchiveHeader(m *types.Archive) error {
	if utils.ReadUint32BE(m.File) != constants.StringToUint32(constants.ID_MHWK) {
		return fmt.Errorf("Could not find tag 'MHWK'")
	}
	m.FileSize = utils.ReadUint32BE(m.File)
	if utils.ReadUint32BE(m.File) != constants.StringToUint32(constants.ID_RSRC) {
		return fmt.Errorf("Could not find tag 'RSRC'")
	}
	m.RSRC.Version = utils.ReadUint16BE(m.File)
	if m.RSRC.Version != 0x100 {
		return fmt.Errorf("Unsupported Mohawk resource version %d.%d", (m.RSRC.Version>>8)&0xff, m.RSRC.Version&0xff)
	}
	m.RSRC.Compaction = utils.ReadUint16BE(m.File)
	m.RSRC.Filesize = utils.ReadUint32BE(m.File)
	m.RSRC.AbsOffset = utils.ReadUint32BE(m.File)
	m.RSRC.FileTableOffset = utils.ReadUint16BE(m.File)
	m.RSRC.FileTableSize = utils.ReadUint16BE(m.File)
	return nil
}
