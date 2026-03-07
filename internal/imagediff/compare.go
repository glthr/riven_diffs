package imagediff

import (
	"fmt"
	"image"

	"github.com/corona10/goimagehash"
)

// Compare returns a percentage difference between two images using perceptual hashing.
func Compare(img1 image.Image, img2 image.Image) (float64, error) {
	hash1, err := goimagehash.PerceptionHash(img1)
	if err != nil {
		return -1, fmt.Errorf("hash image 1: %w", err)
	}
	hash2, err := goimagehash.PerceptionHash(img2)
	if err != nil {
		return -1, fmt.Errorf("hash image 2: %w", err)
	}
	dist, err := hash1.Distance(hash2)
	if err != nil {
		return -1, fmt.Errorf("hash distance: %w", err)
	}
	bits := hash1.Bits()
	if bits == 0 {
		return 0, nil
	}
	return (float64(dist) / float64(bits)) * 100.0, nil
}
