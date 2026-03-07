package convert

import (
	"fmt"
	"image"
	"image/color"
)

func decodeTBMP(data []byte) (image.Image, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("tBMP data too short")
	}

	reader := &byteReader{data: data}
	width := int(reader.readUint16BE() & 0x3fff)
	height := int(reader.readUint16BE() & 0x3fff)
	bytesPerRow := int(reader.readUint16BE() & 0x3ffe)
	format := reader.readUint16BE()

	if width <= 0 || height <= 0 || width > 4096 || height > 4096 {
		return nil, fmt.Errorf("invalid tBMP dimensions %dx%d", width, height)
	}
	if bytesPerRow <= 0 {
		return nil, fmt.Errorf("invalid tBMP bytesPerRow %d", bytesPerRow)
	}

	bitsPerPixel := int(format & 0x0007)
	pack := format & 0x0f00
	draw := format & 0x00f0

	palette, err := readPalette(reader, pack, bitsPerPixel, format)
	if err != nil {
		return nil, err
	}

	decoded, err := decodeBitmapPayload(reader.remaining(), pack, bytesPerRow, height)
	if err != nil {
		return nil, err
	}
	if draw != 0x0000 {
		return nil, fmt.Errorf("unsupported tBMP draw format 0x%04x", draw)
	}

	switch bitsPerPixel {
	case 2:
		return drawPaletted(decoded, palette, width, height, bytesPerRow)
	case 4:
		return drawRGB(decoded, width, height, bytesPerRow)
	default:
		return nil, fmt.Errorf("unsupported tBMP bpp %d", bitsPerPixel)
	}
}

func readPalette(reader *byteReader, pack uint16, bitsPerPixel int, format uint16) (color.Palette, error) {
	if (format&0x0008) == 0 && !(pack == 0x0400 && bitsPerPixel == 2) {
		return nil, nil
	}

	_ = reader.readUint16BE()
	_ = reader.readByte()
	colorCount := int(reader.readByte()) + 1
	palette := make(color.Palette, colorCount)
	for i := 0; i < colorCount; i++ {
		b := reader.readByte()
		g := reader.readByte()
		r := reader.readByte()
		palette[i] = color.RGBA{R: r, G: g, B: b, A: 0xFF}
	}
	if colorCount < 256 {
		return expandPalette(palette, colorCount), nil
	}
	return palette, nil
}

func decodeBitmapPayload(data []byte, pack uint16, bytesPerRow int, height int) ([]byte, error) {
	switch pack {
	case 0x0000:
		return data, nil
	case 0x0400:
		return unpackRiven(data, bytesPerRow, height)
	default:
		return nil, fmt.Errorf("unsupported tBMP pack format 0x%04x", pack)
	}
}
