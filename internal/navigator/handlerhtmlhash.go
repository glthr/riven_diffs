package navigator

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"
)

func (iv *ImageViewer) getFileHash(filePath string) string {
	file, err := os.Open(filePath)
	if err != nil {
		return "v1"
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "v1"
	}

	return fmt.Sprintf("%x", hash.Sum(nil))[:8]
}
