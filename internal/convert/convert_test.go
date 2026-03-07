package convert

import (
	"image"
	"image/color"
	"testing"
)

func TestDecodeTBMPPaletteCount(t *testing.T) {
	palette := []color.RGBA{
		{R: 0xff, G: 0x00, B: 0x00, A: 0xff}, // red
		{R: 0x00, G: 0xff, B: 0x00, A: 0xff}, // green
	}
	pixels := []byte{
		0, 1,
		1, 0,
	}

	data := buildRawTBMP(2, 2, 2, 0x000a, palette, pixels)
	img, err := decodeTBMP(data)
	if err != nil {
		t.Fatalf("decodeTBMP failed: %v", err)
	}

	paletted, ok := img.(*image.Paletted)
	if !ok {
		t.Fatalf("expected paletted image, got %T", img)
	}

	if got := len(paletted.Palette); got != 256 {
		t.Fatalf("expected palette length 256, got %d", got)
	}

	assertColor(t, paletted.Palette[0], palette[0], "palette[0]")
	assertColor(t, paletted.Palette[1], palette[1], "palette[1]")
	assertColor(t, paletted.Palette[2], palette[1], "palette[2]")

	assertColor(t, paletted.At(0, 0), palette[0], "pixel(0,0)")
	assertColor(t, paletted.At(1, 0), palette[1], "pixel(1,0)")
	assertColor(t, paletted.At(0, 1), palette[1], "pixel(0,1)")
	assertColor(t, paletted.At(1, 1), palette[0], "pixel(1,1)")
}

func buildRawTBMP(width, height, bytesPerRow uint16, format uint16, palette []color.RGBA, pixels []byte) []byte {
	data := make([]byte, 0, 32+len(pixels))
	data = appendUint16BE(data, width)
	data = appendUint16BE(data, height)
	data = appendUint16BE(data, bytesPerRow)
	data = appendUint16BE(data, format)

	if (format & 0x0008) != 0 {
		tableSize := uint16(len(palette) * 3)
		data = appendUint16BE(data, tableSize)
		data = append(data, 24)                   // rgb bits
		data = append(data, byte(len(palette)-1)) // 0-based count
		for _, c := range palette {
			data = append(data, c.B, c.G, c.R)
		}
	}

	data = append(data, pixels...)
	return data
}

func appendUint16BE(buf []byte, value uint16) []byte {
	return append(buf, byte(value>>8), byte(value))
}

func assertColor(t *testing.T, got color.Color, want color.RGBA, label string) {
	t.Helper()
	r, g, b, a := got.RGBA()
	if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(b>>8) != want.B || uint8(a>>8) != want.A {
		t.Fatalf("%s: expected %#v, got rgba(%d,%d,%d,%d)", label, want, r>>8, g>>8, b>>8, a>>8)
	}
}
