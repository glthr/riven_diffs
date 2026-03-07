package archive

import (
	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/types"
)

func GetRawData(m *types.Archive, tag uint32, id uint16) types.MohawkOutputStream {
	output := types.MohawkOutputStream{}
	if m.File == nil {
		return output
	}
	typeIndex := getTypeIndex(m, tag)
	if typeIndex < 0 {
		return output
	}
	idIndex := getIdIndex(m, typeIndex, id)
	if idIndex < 0 {
		return output
	}

	fileTableIndex := uint32(m.Types[typeIndex].ResTable.Entries[idIndex].Index - 1)
	if m.FileTableAmount == 0 || int(fileTableIndex) >= len(m.FileTable) {
		return output
	}

	if m.Types[typeIndex].Tag == constants.StringToUint32(constants.ID_TMOV) {
		setTMOVSize(m, fileTableIndex, &output)
	} else {
		output.Size = m.FileTable[fileTableIndex].DataSize
	}

	output.Tag = tag
	output.ID = uint32(id)
	output.Index = uint32(fileTableIndex)
	output.Flags = m.FileTable[fileTableIndex].Flags
	output.Offset = m.FileTable[fileTableIndex].Offset
	output.Stream = m.File
	output.SourceFile = m.CurFile
	populateName(m, typeIndex, fileTableIndex, &output)
	m.File.Seek(int64(output.Offset), 0)
	return output
}
