package convert

import (
	"fmt"
	"image"
	"image/color"
)

func drawPaletted(decoded []byte, palette color.Palette, width, height, bytesPerRow int) (image.Image, error) {
	if palette == nil {
		palette = grayscalePalette()
	}
	img := image.NewPaletted(image.Rect(0, 0, width, height), palette)
	for y := 0; y < height; y++ {
		srcStart := y * bytesPerRow
		if srcStart+width > len(decoded) {
			return nil, fmt.Errorf("decoded data too short for row %d", y)
		}
		copy(img.Pix[y*img.Stride:y*img.Stride+width], decoded[srcStart:srcStart+width])
	}
	return img, nil
}

func drawRGB(decoded []byte, width, height, bytesPerRow int) (image.Image, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		rowStart := y * bytesPerRow
		for x := 0; x < width; x++ {
			off := rowStart + x*3
			if off+2 >= len(decoded) {
				return nil, fmt.Errorf("decoded data too short at %d,%d", x, y)
			}
			b := decoded[off]
			g := decoded[off+1]
			r := decoded[off+2]
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 0xFF})
		}
	}
	return img, nil
}
