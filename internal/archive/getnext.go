package archive

import (
	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/types"
)

func GetNextFile(m *types.Archive) types.MohawkOutputStream {
	output := types.MohawkOutputStream{}
	if m.CurExType >= uint32(m.TypeTable.ResourceTypes) || len(m.Types) == 0 {
		return output
	}

	if m.CurExTypeIndex >= uint32(m.Types[m.CurExType].ResTable.Resources) {
		m.CurExType++
		m.CurExTypeIndex = 0
		if m.CurExType >= uint32(m.TypeTable.ResourceTypes) {
			return output
		}
	}

	if int(m.CurExType) >= len(m.Types) || int(m.CurExTypeIndex) >= len(m.Types[m.CurExType].ResTable.Entries) {
		return output
	}

	fileTableIndex := uint32(m.Types[m.CurExType].ResTable.Entries[m.CurExTypeIndex].Index - 1)
	if m.FileTableAmount == 0 || int(fileTableIndex) >= len(m.FileTable) {
		return output
	}

	if m.Types[m.CurExType].Tag == constants.StringToUint32(constants.ID_TMOV) {
		setTMOVSize(m, fileTableIndex, &output)
	} else {
		output.Size = m.FileTable[fileTableIndex].DataSize
	}

	output.Tag = m.Types[m.CurExType].Tag
	output.ID = uint32(m.Types[m.CurExType].ResTable.Entries[m.CurExTypeIndex].ID)
	output.Index = uint32(fileTableIndex)
	output.Flags = m.FileTable[fileTableIndex].Flags
	output.Offset = m.FileTable[fileTableIndex].Offset
	output.Stream = m.File
	output.SourceFile = m.CurFile
	populateName(m, int16(m.CurExType), fileTableIndex, &output)
	m.File.Seek(int64(output.Offset), 0)
	m.CurExTypeIndex++
	return output
}
