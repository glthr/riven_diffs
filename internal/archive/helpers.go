package archive

import "mhk_extractor/internal/types"

func setTMOVSize(m *types.Archive, fileTableIndex uint32, output *types.MohawkOutputStream) {
	nextFileIndex := uint32(fileTableIndex + 1)
	output.Size = 0
	for output.Size == 0 {
		if nextFileIndex == m.FileTableAmount {
			output.Size = m.FileSize - m.FileTable[fileTableIndex].Offset
		} else {
			output.Size = m.FileTable[nextFileIndex].Offset - m.FileTable[fileTableIndex].Offset
		}
		nextFileIndex++
	}
}

func populateName(m *types.Archive, typeIndex int16, fileTableIndex uint32, output *types.MohawkOutputStream) {
	for i := uint16(0); i < m.Types[typeIndex].NameTable.Num; i++ {
		if m.Types[typeIndex].NameTable.Entries[i].Index == uint16(fileTableIndex+1) {
			output.Name = m.Types[typeIndex].NameTable.Entries[i].Name
			output.OriginalName = m.Types[typeIndex].NameTable.Entries[i].Name
			break
		}
	}
}
