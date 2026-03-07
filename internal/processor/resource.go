package processor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/quicktime"
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

func DumpRawResource(output types.MohawkOutputStream) {
	filename := output.Name + ".bin"

	if _, err := os.Stat(filename); err == nil {
		logger.S().Debugf("File already exists: %s", filename)
		return
	}

	outputFile, err := os.Create(filename)
	if err != nil {
		logger.S().Errorf("Could not open file for output: %s", filename)
		return
	}
	defer outputFile.Close()

	if _, err := output.Stream.Seek(int64(output.Offset), 0); err != nil {
		logger.S().Errorf("Error seeking to resource data: %v", err)
		return
	}

	if err := utils.CopyBytes(output.Stream, outputFile, output.Size); err != nil {
		logger.S().Errorf("Error copying resource data: %v", err)
		return
	}
}

func ConvertSoundResource(output types.MohawkOutputStream) {
	logger.S().Info("Converting sounds not yet supported. Dumping instead...")
	DumpRawResource(output)
}

func ConvertMovieResource(output types.MohawkOutputStream) {
	filename := output.Name + ".bin"

	if _, err := os.Stat(filename); err == nil {
		logger.S().Debugf("File already exists: %s", filename)
		return
	}

	outputFile, err := os.Create(filename)
	if err != nil {
		logger.S().Errorf("Could not open file '%s' for output", filename)
		return
	}
	defer outputFile.Close()

	if _, err := output.Stream.Seek(int64(output.Offset), 0); err != nil {
		logger.S().Errorf("Error seeking to resource data: %v", err)
		return
	}

	quicktime.AdjustQuickTimeAtomOffsets(output.Stream, output.Size, -int32(output.Offset), outputFile)
}

func ConvertMIDIResource(output types.MohawkOutputStream) {
	filename := output.Name + ".mid"

	if _, err := os.Stat(filename); err == nil {
		logger.S().Debugf("File already exists: %s", filename)
		return
	}

	outputFile, err := os.Create(filename)
	if err != nil {
		logger.S().Errorf("Could not open file '%s' for output", filename)
		return
	}
	defer outputFile.Close()

	if _, err := output.Stream.Seek(int64(output.Offset), 0); err != nil {
		logger.S().Errorf("Error seeking to resource data: %v", err)
		return
	}

	// Read the Mohawk MIDI header
	mhwkHeader := utils.ReadUint32BE(output.Stream)
	if mhwkHeader != constants.StringToUint32(constants.ID_MHWK) {
		logger.S().Error("Invalid MHWK header in MIDI resource")
		return
	}

	utils.ReadUint32BE(output.Stream) // Skip size

	midiHeader := utils.ReadUint32BE(output.Stream)
	if midiHeader != constants.StringToUint32(constants.ID_MIDI) {
		logger.S().Error("Invalid MIDI header in MIDI resource")
		return
	}

	// Read the MThd Data (14 bytes)
	midiData := make([]byte, 14)
	output.Stream.Read(midiData)

	// Skip the unknown Prg# section
	prgHeader := utils.ReadUint32BE(output.Stream)
	if prgHeader != constants.StringToUint32(constants.ID_PRG) {
		logger.S().Error("Invalid Prg# header in MIDI resource")
		return
	}

	prgSize := utils.ReadUint32BE(output.Stream)

	if _, err := output.Stream.Seek(int64(prgSize), 1); err != nil {
		logger.S().Errorf("Error seeking past Prg# section: %v", err)
		return
	}

	// Read the MTrk Data
	pos, err := output.Stream.Seek(0, 1)
	if err != nil {
		logger.S().Errorf("Error getting current position: %v", err)
		return
	}

	mtrkSize := output.Size - uint32(pos) + uint32(output.Offset)
	if _, err := outputFile.Write(midiData); err != nil {
		logger.S().Errorf("Error writing MIDI data: %v", err)
		return
	}

	if err := utils.CopyBytes(output.Stream, outputFile, mtrkSize); err != nil {
		logger.S().Errorf("Error copying MIDI track data: %v", err)
		return
	}

}

func (p *Processor) ProcessOutputStream(output types.MohawkOutputStream, doConversion, fileTableIndex, fileTableFlags bool) {
	var strBuf strings.Builder
	strBuf.Grow(128)

	if fileTableIndex {
		strBuf.WriteString(fmt.Sprintf("%04d_", output.Index))
	}
	if fileTableFlags {
		strBuf.WriteString(fmt.Sprintf("%02x_", output.Flags))
	}
	strBuf.WriteString(fmt.Sprintf("%s_%d", utils.TagToString(output.Tag), output.ID))

	if output.Name != "" {
		name := output.Name
		if strings.Contains(name, "\\") || strings.Contains(name, "/") {
			name = strings.ReplaceAll(name, "\\", "\\\\")
			name = strings.ReplaceAll(name, "/", "\\")
		}
		strBuf.WriteString(fmt.Sprintf("_%s", name))
	}

	output.Name = strBuf.String()

	if doConversion {
		switch output.Tag {
		case constants.StringToUint32(constants.ID_TWAV):
			return
		case constants.StringToUint32(constants.ID_TMOV):
			return
		case constants.StringToUint32(constants.ID_TMID):
			return
		case constants.StringToUint32(constants.ID_CARD):
			p.DumpCardResource(output)

			stackName := extractStackNameFromPath(output.Name)
			cardID := uint32(output.ID)
			cardName := output.Name
			cardDir := filepath.Dir(output.Name)

			p.exporter.AddCardToCollection(stackName, cardID, cardName, output.Name, cardDir)

			if os.Getenv("SKIP_HTML_GENERATION") != "1" {
				cardFilename := output.Name + ".CARD"
				if err := p.exporter.ExportCardFromXML(nil, cardFilename); err != nil {
					logger.S().Warnf("Could not export HTML for card '%s': %v", output.Name, err)
				}
			}
			return
		case constants.StringToUint32(constants.ID_HSPT):
			if hsptData, err := ParseHotspotResource(output); err == nil {
				p.registry.RegisterHotspotData(uint16(output.ID), hsptData)
			} else {
				logger.S().Errorf("Error parsing HSPT resource: %v", err)
			}
			return
		case constants.StringToUint32(constants.ID_PLST):
			if plstData, err := ParsePLSTResource(output); err == nil {
				p.registry.RegisterPLSTData(uint16(output.ID), plstData)
			} else {
				logger.S().Errorf("Error parsing PLST resource: %v", err)
			}
			return
		case constants.StringToUint32(constants.ID_RMAP):
			if rmapData, err := ParseRMAPResource(output); err == nil {
				p.registry.RegisterRMAPData(uint16(output.ID), rmapData)
				p.registry.BuildGlobalCardMapping(rmapData, output.SourceFile)
			} else {
				logger.S().Errorf("Error parsing RMAP resource: %v", err)
			}
			return
		case constants.StringToUint32(constants.ID_TBMP):
			tbmpName := output.OriginalName
			if tbmpName == "" {
				tbmpName = output.Name
			}
			if tbmpName != "" {
				p.registry.RegisterTBMPName(uint16(output.ID), tbmpName)
			}
			return
		case constants.StringToUint32(constants.ID_NAME):
			p.DumpNameResource(output)
			return
		case constants.StringToUint32(constants.ID_TSCR):
			p.DumpScriptResource(output)
			return
		default:
			return
		}
	}

	DumpRawResource(output)
}

func extractStackNameFromPath(filePath string) string {
	dirName := filepath.Base(filepath.Dir(filePath))

	if strings.HasPrefix(dirName, "go_") {
		stackName := strings.TrimPrefix(dirName, "go_")
		stackName = strings.TrimSuffix(stackName, "_Data")
		stackName = strings.TrimSuffix(stackName, "_Data1")
		stackName = strings.TrimSuffix(stackName, "_Data2")

		switch stackName {
		case "a":
			return "main menu"
		case "b":
			return "boiler island"
		case "g":
			return "gehn lab"
		case "j":
			return "jungle island"
		case "o":
			return "observation island"
		case "p":
			return "prison island"
		case "r":
			return "rebel island"
		case "t":
			return "temple island"
		}
	}

	return "unknown"
}
