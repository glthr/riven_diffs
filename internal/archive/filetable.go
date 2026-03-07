package archive

import (
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

func readFileTable(m *types.Archive) error {
	m.File.Seek(int64(m.RSRC.AbsOffset)+int64(m.RSRC.FileTableOffset), 0)
	m.FileTableAmount = utils.ReadUint32BE(m.File)
	m.FileTable = make([]types.FileTable, m.FileTableAmount)

	for i := uint32(0); i < m.FileTableAmount; i++ {
		m.FileTable[i].Offset = utils.ReadUint32BE(m.File)
		m.FileTable[i].DataSize = uint32(utils.ReadUint16BE(m.File))
		m.FileTable[i].DataSize += uint32(utils.ReadByte(m.File)) << 16
		m.FileTable[i].Flags = utils.ReadByte(m.File)
		m.FileTable[i].Unk = utils.ReadUint16BE(m.File)
		m.FileTable[i].DataSize += uint32(m.FileTable[i].Flags&7) << 24
	}
	return nil
}
