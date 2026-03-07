package processor

import "sync"

type HTMLExporter struct {
	registry *Registry

	allCards  []NavigationItem
	cardsLock sync.RWMutex

	imagePathCache            map[string]string
	imagePathCacheMutex       sync.RWMutex
	imagePathCacheInitialized bool

	htmlOutputRoot  string
	cardsOutputRoot string
}

func NewHTMLExporter(registry *Registry) *HTMLExporter {
	return &HTMLExporter{
		registry:       registry,
		allCards:       []NavigationItem{},
		imagePathCache: make(map[string]string),
	}
}
