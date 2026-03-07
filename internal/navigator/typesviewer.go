package navigator

import "mhk_extractor/internal/navigator/database"

type (
	User       = database.User
	Session    = database.Session
	Annotation = database.Annotation
	Comment    = database.Comment
	Bookmark   = database.Bookmark
)

type State struct {
	ViewMode              string `json:"view_mode"`
	DiffsCurrentIndex     int    `json:"diffs_current_index"`
	OriginalsCurrentIndex int    `json:"originals_current_index"`
}

type ImageViewer struct {
	diffImages     []string
	originalImages []string
	state          *State
	db             *database.Store
	diffDir        string
	originalDir    string
	currentUser    *User
}

type ImageSortInfo struct {
	StackName string
	CardID    int
	DiffID    int
	Filename  string
}
