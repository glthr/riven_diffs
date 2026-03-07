package navigator

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

func registerRoutes(viewer *ImageViewer) {
	staticHandler := buildStaticHandler()
	apiHandler := buildAPIHandler(viewer)

	registerStaticRoutes(staticHandler)
	registerAPIRoutes(apiHandler, viewer)
	registerPageRoutes(viewer)
}

func registerStaticRoutes(staticHandler http.Handler) {
	http.Handle("/static/", compressionMiddleware(staticHandler))
}

func registerAPIRoutes(apiHandler http.Handler, viewer *ImageViewer) {
	http.Handle("/image/", compressionMiddleware(http.HandlerFunc(viewer.serveImage)))
	http.Handle("/api", compressionMiddleware(apiHandler))
	http.Handle("/api/", compressionMiddleware(apiHandler))
}

func registerPageRoutes(viewer *ImageViewer) {
	http.Handle("/", compressionMiddleware(http.HandlerFunc(viewer.serveHTML)))
}

func buildStaticHandler() http.Handler {
	fileServer := http.StripPrefix("/static/", http.FileServer(http.Dir("internal/navigator/static")))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".js") || strings.HasSuffix(r.URL.Path, ".css") {
			if r.URL.Query().Get("v") != "" {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "public, max-age=3600")
			}
			w.Header().Set("ETag", fmt.Sprintf(`"%d"`, time.Now().Unix()))
		}
		fileServer.ServeHTTP(w, r)
	})
}

func buildAPIHandler(viewer *ImageViewer) http.Handler {
	routes := map[string]http.HandlerFunc{
		"/api/next":            viewer.handleNext,
		"/api/prev":            viewer.handlePrev,
		"/api/next-annotated":  viewer.handleNextAnnotated,
		"/api/prev-annotated":  viewer.handlePrevAnnotated,
		"/api/next-hundred":    viewer.handleNextHundred,
		"/api/prev-hundred":    viewer.handlePrevHundred,
		"/api/next-card":       viewer.handleNextCard,
		"/api/prev-card":       viewer.handlePrevCard,
		"/api/beginning":       viewer.handleGoToBeginning,
		"/api/end":             viewer.handleGoToEnd,
		"/api/goto":            viewer.handleGoTo,
		"/api/switch-mode":     viewer.handleSwitchMode,
		"/api/annotations":     viewer.handleGetAnnotations,
		"/api/annotations/add": viewer.handleAddAnnotation,
		"/api/annotations/update": viewer.handleUpdateAnnotation,
		"/api/annotations/delete": viewer.handleDeleteAnnotation,
		"/api/annotated-images":   viewer.handleGetAnnotatedImages,
		"/api/bookmarks":          viewer.handleBookmarks,
		"/api/bookmark/add":       viewer.handleAddBookmark,
		"/api/bookmark/remove":    viewer.handleRemoveBookmark,
		"/api/bookmark/check":     viewer.handleCheckBookmark,
		"/api/login":              viewer.handleLogin,
		"/api/logout":             viewer.handleLogout,
		"/api/current-user":       viewer.handleGetCurrentUser,
		"/api/current-state":      viewer.handleGetCurrentState,
	}
	prefixRoutes := []struct {
		prefix  string
		handler http.HandlerFunc
	}{
		{prefix: "/api/comments/", handler: viewer.handleAnnotationComments},
		{prefix: "/api/comment-image/", handler: viewer.handleCommentImage},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handler, ok := routes[r.URL.Path]; ok {
			handler(w, r)
			return
		}
		if handler := matchPrefixRoute(prefixRoutes, r.URL.Path); handler != nil {
			handler(w, r)
			return
		}
		http.NotFound(w, r)
	})
}

func matchPrefixRoute(routes []struct {
	prefix  string
	handler http.HandlerFunc
}, path string) http.HandlerFunc {
	for _, route := range routes {
		if strings.HasPrefix(path, route.prefix) {
			return route.handler
		}
	}
	return nil
}
