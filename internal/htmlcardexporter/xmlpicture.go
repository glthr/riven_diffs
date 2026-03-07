package htmlcardexporter

type XMLPictureList struct {
	Count   int             `xml:"count,attr"`
	Records []XMLPLSTRecord `xml:"record"`
	Comment string          `xml:"comment,omitempty"`
}

type XMLPLSTRecord struct {
	ID        int          `xml:"id,attr"`
	Index     uint16       `xml:"index"`
	Image     XMLImage     `xml:"image"`
	Rectangle XMLRectangle `xml:"rectangle"`
}

type XMLImage struct {
	Name   string `xml:"name,attr,omitempty"`
	TBmpID uint16 `xml:"tBmpId,attr"`
}
