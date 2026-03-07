package archive

import (
	"os"

	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

func CreateMohawkArchive(filename string) (*types.Archive, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	headerTag := utils.ReadUint32BE(file)
	var archive *types.Archive

	if headerTag == constants.StringToUint32(constants.ID_MHWK) {
		utils.ReadUint32BE(file)
		headerTag = utils.ReadUint32BE(file)
		if headerTag == constants.StringToUint32(constants.ID_RSRC) {
			archive = NewMohawkArchive()
		}
	}

	if archive != nil {
		if err := OpenArchive(archive, filename); err != nil {
			return nil, err
		}
	}
	return archive, nil
}
