package diffextractor

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/disintegration/imaging"

	"mhk_extractor/internal/imagediff"
	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/utils"
)

func processHTMLDiffs(htmlFile string, outputDir string, imageCache map[string]string, cardIndex map[string]string) (int, error) {
	content, err := os.ReadFile(htmlFile)
	if err != nil {
		return 0, fmt.Errorf("read html: %w", err)
	}

	imageNames := extractImageNamesFromHTML(string(content))
	if len(imageNames) < 2 {
		if cardPath := resolveCardPath(htmlFile, cardIndex); cardPath != "" {
			cardNames, err := extractImageNamesFromCard(cardPath)
			if err != nil {
				logger.S().Warnf("card image extraction failed for %s: %v", cardPath, err)
			} else if len(cardNames) > len(imageNames) {
				imageNames = cardNames
			}
		}
	}
	if len(imageNames) < 2 {
		return 0, nil
	}

	stackName, cardId, err := resolveStackAndCard(htmlFile, outputDir, cardIndex)
	if err != nil {
		return 0, fmt.Errorf("resolve stack/card: %w", err)
	}

	imagePaths := resolveImagePaths(imageNames, imageCache)
	if len(imagePaths) < 2 {
		return 0, nil
	}

	return compareImagePairs(stackName, cardId, outputDir, imagePaths)
}

func resolveImagePaths(imageNames []string, cache map[string]string) []string {
	var paths []string
	for _, name := range imageNames {
		if path, ok := cache[name]; ok {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}

func compareImagePairs(stackName, cardLabel, outputDir string, imagePaths []string) (int, error) {
	type pairTask struct {
		left  string
		right string
		index int
	}

	n := len(imagePaths)
	if n < 2 {
		return 0, nil
	}

	tasks := make([]pairTask, 0, (n*(n-1))/2)
	for i := 0; i < n; i++ {
		prefix := i * (2*n - i - 1) / 2
		for j := i + 1; j < n; j++ {
			index := prefix + (j - i)
			tasks = append(tasks, pairTask{
				left:  imagePaths[i],
				right: imagePaths[j],
				index: index,
			})
		}
	}

	workerCount := runtime.GOMAXPROCS(0)
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > len(tasks) {
		workerCount = len(tasks)
	}

	var total int64
	jobs := make(chan pairTask)
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range jobs {
				if err := writeDiffPair(stackName, cardLabel, outputDir, task.left, task.right, task.index); err != nil {
					logger.S().Warnf("diff failed for %s vs %s: %v", filepath.Base(task.left), filepath.Base(task.right), err)
					continue
				}
				atomic.AddInt64(&total, 1)
			}
		}()
	}

	for _, task := range tasks {
		jobs <- task
	}
	close(jobs)
	wg.Wait()

	return int(total), nil
}

func writeDiffPair(stackName, cardLabel, outputDir, leftPath, rightPath string, index int) error {
	left, err := imaging.Open(leftPath)
	if err != nil {
		return fmt.Errorf("open image %s: %w", leftPath, err)
	}
	right, err := imaging.Open(rightPath)
	if err != nil {
		return fmt.Errorf("open image %s: %w", rightPath, err)
	}
	if left.Bounds().Dx() != right.Bounds().Dx() || left.Bounds().Dy() != right.Bounds().Dy() {
		return fmt.Errorf("dimension mismatch")
	}

	diffImg, err := imagediff.DiffImage(left, right)
	if err != nil {
		return err
	}

	baseName := fmt.Sprintf("%s_%s_diff_%d", stackName, cardLabel, index)
	diffPath := filepath.Join(outputDir, baseName+".png")
	if err := os.MkdirAll(filepath.Dir(diffPath), 0755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}
	if err := imaging.Save(diffImg, diffPath); err != nil {
		return fmt.Errorf("save image %s: %w", diffPath, err)
	}

	if err := utils.CopyFile(leftPath, filepath.Join(outputDir, baseName+"_original_1.png")); err != nil {
		return err
	}
	return utils.CopyFile(rightPath, filepath.Join(outputDir, baseName+"_original_2.png"))
}
