package htmlcardexporter

import "encoding/xml"

// XML structures for parsing CARD files.
// In Riven, cards are screens with scripts, similar to HyperCard stacks.
type XMLCard struct {
	XMLName     xml.Name       `xml:"card"`
	Metadata    XMLMetadata    `xml:"metadata"`
	Structure   XMLStructure   `xml:"structure"`
	Hotspots    XMLHotspots    `xml:"hotspots"`
	PictureList XMLPictureList `xml:"pictureList"`
	MainScript  *XMLMainScript `xml:"mainScript,omitempty"`
}

type XMLMetadata struct {
	Name        string `xml:"name"`
	SourceStack string `xml:"sourceStack,omitempty"`
	ID          uint32 `xml:"id"`
	CardCode    uint32 `xml:"cardCode,omitempty"` // RMAP 32-bit card code
	Tag         string `xml:"tag"`
	Size        uint32 `xml:"size"`
}

type XMLStructure struct {
	NameRecord   int16  `xml:"nameRecord"`
	ZipModePlace uint16 `xml:"zipModePlace"`
	ScriptSize   uint32 `xml:"scriptSize"`
}
