package navigator

import "time"

type viewerTemplateData struct {
	CurrentImage   string
	CurrentIndex   int
	Images         []string
	ViewMode       string
	DeployTime     string
	ScriptVersion  string
	StylesVersion  string
	OriginalImages []string
	IsDiffImage    bool
}

func (iv *ImageViewer) buildTemplateData(currentImage string, currentIndex int, originalImages []string, isDiffImage bool) viewerTemplateData {
	return viewerTemplateData{
		CurrentImage:   currentImage,
		CurrentIndex:   currentIndex,
		Images:         iv.getCurrentImages(),
		ViewMode:       iv.state.ViewMode,
		DeployTime:     time.Now().Format("2006-01-02 15:04:05"),
		ScriptVersion:  iv.getFileHash("internal/navigator/static/script.js") + iv.getFileHash("internal/navigator/static/slideshow.js"),
		StylesVersion:  iv.getFileHash("internal/navigator/static/styles.css"),
		OriginalImages: originalImages,
		IsDiffImage:    isDiffImage,
	}
}
