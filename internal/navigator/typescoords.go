package navigator

type AnnotationCoordinates struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type RectangleCoords struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type ArrowCoords struct {
	StartX float64 `json:"startX"`
	StartY float64 `json:"startY"`
	EndX   float64 `json:"endX"`
	EndY   float64 `json:"endY"`
}

type CircleCoords struct {
	CenterX float64 `json:"centerX"`
	CenterY float64 `json:"centerY"`
	Radius  float64 `json:"radius"`
}

type TextCoords struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}
