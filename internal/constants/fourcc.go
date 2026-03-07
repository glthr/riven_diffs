package constants

import "encoding/binary"

// Riven archive FourCCs
const (
	ID_MHWK = "MHWK"
	ID_RSRC = "RSRC"
)

// Riven resource FourCCs
const (
	ID_BLST = "BLST"
	ID_CARD = "CARD"
	ID_FLST = "FLST"
	ID_HSPT = "HSPT"
	ID_MLST = "MLST"
	ID_NAME = "NAME"
	ID_PLST = "PLST"
	ID_RMAP = "RMAP"
	ID_SFXE = "SFXE"
	ID_SLST = "SLST"
	ID_TMOV = "tMOV"
)

// Riven saved game FourCCs
const (
	ID_VARS = "VARS"
	ID_VERS = "VERS"
	ID_ZIPS = "ZIPS"
)

// Mohawk resource FourCCs
const (
	ID_WAVE = "WAVE"
	ID_ADPC = "ADPC"
	ID_DATA = "Data"
	ID_CUE  = "Cue#"
	ID_MIDI = "MIDI"
	ID_PRG  = "Prg#"
	ID_WAV  = "WAV "
	ID_BMAP = "BMAP"
)

// Common resource FourCCs
const (
	ID_TBMP = "tBMP"
	ID_TWAV = "tWAV"
	ID_TPAL = "tPAL"
	ID_TCNT = "tCNT"
	ID_TSCR = "tSCR"
	ID_STRL = "STRL"
	ID_TBMH = "tBMH"
	ID_TMID = "tMID"
	ID_REGS = "REGS"
	ID_BYTS = "BYTS"
	ID_INTS = "INTS"
	ID_BBOX = "BBOX"
	ID_SYSX = "SYSX"
)

func StringToUint32(s string) uint32 {
	if len(s) != 4 {
		return 0
	}
	return binary.BigEndian.Uint32([]byte(s))
}

func Uint32ToString(u uint32) string {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, u)
	return string(b)
}
