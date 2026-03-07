package htmlcardexporter

type XMLScript struct {
	HandlerCount int          `xml:"handlerCount"`
	Handlers     []XMLHandler `xml:"handler"`
	Error        string       `xml:"error,omitempty"`
}

type XMLHandler struct {
	ID           int          `xml:"id,attr"`
	EventType    uint16       `xml:"eventType,attr"`
	EventName    string       `xml:"eventName,attr"`
	CommandCount int          `xml:"commandCount"`
	Commands     []XMLCommand `xml:"command"`
}

type XMLCommand struct {
	ID       int    `xml:"id,attr"`
	Cmd      uint16 `xml:"cmd,attr"`
	ArgCount uint16 `xml:"argCount,attr"`
	Text     string `xml:",chardata"`
}

type XMLMainScript struct {
	HexDump      XMLHexDump `xml:"hexDump"`
	ParsedScript XMLScript  `xml:"parsedScript"`
}
