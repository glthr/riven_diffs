package navigator

import (
	"html/template"
	"strings"
)

func (iv *ImageViewer) parseViewerTemplate() (*template.Template, error) {
	return template.New("viewer.html").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"mul": func(a, b int) int { return a * b },
		"div": func(a, b int) float64 {
			if b == 0 {
				return 0
			}
			return float64(a) / float64(b)
		},
		"removeExtension": func(filename string) string {
			return strings.TrimSuffix(filename, ".png")
		},
	}).ParseFiles("internal/navigator/templates/viewer.html")
}
