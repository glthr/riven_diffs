package archive

import (
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

func readTypeTables(m *types.Archive) error {
	m.File.Seek(int64(m.RSRC.AbsOffset), 0)
	m.TypeTable.NameOffset = utils.ReadUint16BE(m.File)
	m.TypeTable.ResourceTypes = utils.ReadUint16BE(m.File)
	m.Types = make([]types.TypeEntry, m.TypeTable.ResourceTypes)

	for i := uint16(0); i < m.TypeTable.ResourceTypes; i++ {
		m.Types[i].Tag = utils.ReadUint32BE(m.File)
		m.Types[i].ResourceTableOffset = utils.ReadUint16BE(m.File)
		m.Types[i].NameTableOffset = utils.ReadUint16BE(m.File)
		readResourceTable(m, i)
		readNameTable(m, i)
		m.File.Seek(int64(m.RSRC.AbsOffset)+int64((i+1)*8)+4, 0)
	}
	return nil
}

func readResourceTable(m *types.Archive, typeIndex uint16) {
	m.File.Seek(int64(m.RSRC.AbsOffset)+int64(m.Types[typeIndex].ResourceTableOffset), 0)
	m.Types[typeIndex].ResTable.Resources = utils.ReadUint16BE(m.File)
	m.Types[typeIndex].ResTable.Entries = make([]types.ResourceTableEntry, m.Types[typeIndex].ResTable.Resources)
	for j := uint16(0); j < m.Types[typeIndex].ResTable.Resources; j++ {
		m.Types[typeIndex].ResTable.Entries[j].ID = utils.ReadUint16BE(m.File)
		m.Types[typeIndex].ResTable.Entries[j].Index = utils.ReadUint16BE(m.File)
	}
}

func readNameTable(m *types.Archive, typeIndex uint16) {
	m.File.Seek(int64(m.RSRC.AbsOffset)+int64(m.Types[typeIndex].NameTableOffset), 0)
	m.Types[typeIndex].NameTable.Num = utils.ReadUint16BE(m.File)
	m.Types[typeIndex].NameTable.Entries = make([]types.NameTableEntry, m.Types[typeIndex].NameTable.Num)
	for j := uint16(0); j < m.Types[typeIndex].NameTable.Num; j++ {
		m.Types[typeIndex].NameTable.Entries[j].Offset = utils.ReadUint16BE(m.File)
		m.Types[typeIndex].NameTable.Entries[j].Index = utils.ReadUint16BE(m.File)
		pos, _ := m.File.Seek(0, 1)
		m.File.Seek(int64(m.RSRC.AbsOffset)+int64(m.TypeTable.NameOffset)+int64(m.Types[typeIndex].NameTable.Entries[j].Offset), 0)
		m.Types[typeIndex].NameTable.Entries[j].Name = utils.ReadString(m.File)
		m.File.Seek(pos, 0)
	}
}
