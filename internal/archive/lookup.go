package archive

import "mhk_extractor/internal/types"

func getTypeIndex(m *types.Archive, tag uint32) int16 {
	for i := uint16(0); i < m.TypeTable.ResourceTypes; i++ {
		if m.Types[i].Tag == tag {
			return int16(i)
		}
	}
	return -1
}

func getIdIndex(m *types.Archive, typeIndex int16, id uint16) int16 {
	if typeIndex < 0 || int(typeIndex) >= len(m.Types) {
		return -1
	}
	for i := uint16(0); i < m.Types[typeIndex].ResTable.Resources; i++ {
		if m.Types[typeIndex].ResTable.Entries[i].ID == id {
			return int16(i)
		}
	}
	return -1
}
