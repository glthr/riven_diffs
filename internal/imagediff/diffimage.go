package imagediff

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// DiffImage returns a visual diff image with red diff pixels and grayscale base.
func DiffImage(img1 image.Image, img2 image.Image) (image.Image, error) {
	b1 := img1.Bounds()
	b2 := img2.Bounds()
	if b1.Dx() != b2.Dx() || b1.Dy() != b2.Dy() {
		return nil, fmt.Errorf("image sizes differ: %dx%d vs %dx%d", b1.Dx(), b1.Dy(), b2.Dx(), b2.Dy())
	}

	out := image.NewNRGBA(image.Rect(0, 0, b1.Dx(), b1.Dy()))
	threshold := uint8(1)

	for y := 0; y < b1.Dy(); y++ {
		for x := 0; x < b1.Dx(); x++ {
			r1, g1, b1c, _ := img1.At(x, y).RGBA()
			r2, g2, b2c, _ := img2.At(x, y).RGBA()
			r1u := uint8(r1 >> 8)
			g1u := uint8(g1 >> 8)
			b1u := uint8(b1c >> 8)
			if absU8(r1u, uint8(r2>>8)) > threshold ||
				absU8(g1u, uint8(g2>>8)) > threshold ||
				absU8(b1u, uint8(b2c>>8)) > threshold {
				out.Set(x, y, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
				continue
			}
			gray := uint8(math.Round(0.299*float64(r1u) + 0.587*float64(g1u) + 0.114*float64(b1u)))
			out.Set(x, y, color.NRGBA{R: gray, G: gray, B: gray, A: 255})
		}
	}
	return out, nil
}

func absU8(a, b uint8) uint8 {
	if a > b {
		return uint8(a - b)
	}
	return uint8(b - a)
}
