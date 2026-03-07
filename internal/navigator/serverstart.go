package navigator

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func startServer(viewer *ImageViewer, diffDir, originalDir string) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Image viewer server starting on http://localhost:%s\n", port)
	fmt.Printf("Found %d diff images in %s\n", len(viewer.diffImages), diffDir)
	fmt.Printf("Found %d original images in %s\n", len(viewer.originalImages), originalDir)
	var currentIndex int
	if viewer.state.ViewMode == "originals" {
		currentIndex = viewer.state.OriginalsCurrentIndex
	} else {
		currentIndex = viewer.state.DiffsCurrentIndex
	}
	fmt.Printf("Starting in %s mode from image %d: %s\n", viewer.state.ViewMode, currentIndex+1, viewer.getCurrentImage())
	fmt.Println("Press Ctrl+C to stop the server")

	basePort, _ := strconv.Atoi(port)
	for i := 0; i < 10; i++ {
		currentPort := strconv.Itoa(basePort + i)
		server := &http.Server{Addr: ":" + currentPort}

		go func() {
			sigChan := make(chan os.Signal, 1)
			signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
			<-sigChan

			fmt.Println("\nShutting down server...")
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			server.Shutdown(ctx)
		}()

		fmt.Printf("Server running on http://localhost:%s\n", currentPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			if strings.Contains(err.Error(), "address already in use") ||
				strings.Contains(err.Error(), "Only one usage") {
				fmt.Printf("Port %s is in use, trying next port...\n", currentPort)
				continue
			}
			fmt.Printf("Server error: %v\n", err)
		}
		break
	}
}
