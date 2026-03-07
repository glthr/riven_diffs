package convert

import "image/color"

func grayscalePalette() color.Palette {
	palette := make(color.Palette, 256)
	for i := 0; i < 256; i++ {
		palette[i] = color.RGBA{uint8(i), uint8(i), uint8(i), 0xFF}
	}
	return palette
}

func expandPalette(palette color.Palette, colorCount int) color.Palette {
	expanded := make(color.Palette, 256)
	copy(expanded, palette)
	last := palette[colorCount-1]
	for i := colorCount; i < 256; i++ {
		expanded[i] = last
	}
	return expanded
}
