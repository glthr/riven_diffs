package archive

import "mhk_extractor/internal/types"

func NewMohawkArchive() *types.Archive {
	return &types.Archive{
		CurExType:      0,
		CurExTypeIndex: 0,
	}
}

func CloseArchive(m *types.Archive) {
	if m.File != nil {
		m.File.Close()
		m.File = nil
	}
	m.CurFile = ""
	m.CurExType = 0
	m.CurExTypeIndex = 0
	m.Types = nil
	m.FileTable = nil
}
