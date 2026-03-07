package navigator

import _ "modernc.org/sqlite"

func Run(args []string) error {
	diffDir, originalDir := resolveDirs()
	if handleRefresh(args, diffDir, originalDir) || handleReindex(args, diffDir, originalDir) {
		return nil
	}

	viewer, err := NewImageViewer(diffDir, originalDir)
	if err != nil {
		return err
	}

	registerRoutes(viewer)
	startServer(viewer, diffDir, originalDir)
	return nil
}
