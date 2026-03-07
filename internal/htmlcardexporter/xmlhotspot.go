package htmlcardexporter

type XMLHotspots struct {
	Count    int          `xml:"count,attr"`
	Hotspots []XMLHotspot `xml:"hotspot"`
	Comment  string       `xml:"comment,omitempty"`
}

type XMLHotspot struct {
	ID          int          `xml:"id,attr"`
	BLSTID      uint16       `xml:"blstId"`
	NameRecord  int16        `xml:"nameRecord"`
	Rectangle   XMLRectangle `xml:"rectangle"`
	MouseCursor uint16       `xml:"mouseCursor"`
	Index       uint16       `xml:"index"`
	Type        string       `xml:"type"`
	ScriptSize  uint32       `xml:"scriptSize"`
	HexDump     XMLHexDump   `xml:"hexDump,omitempty"`
	Script      *XMLScript   `xml:"script,omitempty"`
}

type XMLRectangle struct {
	Left   int16 `xml:"left"`
	Top    int16 `xml:"top"`
	Right  int16 `xml:"right"`
	Bottom int16 `xml:"bottom"`
}

type XMLHexDump struct {
	Data string `xml:",chardata"`
}
