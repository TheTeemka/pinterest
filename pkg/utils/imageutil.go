package utils

import (
	"fmt"
	"image"
	"image/color"
	"io"

	_ "image/jpeg"
	_ "image/png"
)

func AverageColor(r io.Reader) (color.Color, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}

	var rSum, gSum, bSum, count uint64
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			rSum += uint64(r)
			gSum += uint64(g)
			bSum += uint64(b)
			count++
		}
	}

	if count == 0 {
		return color.RGBA{0, 0, 0, 255}, nil
	}

	// RGBA returns values in 16-bit, so shift right by 8 to get 8-bit values
	return color.RGBA{
		uint8((rSum / count) >> 8),
		uint8((gSum / count) >> 8),
		uint8((bSum / count) >> 8),
		255,
	}, nil
}

func ImageDimentsions(r io.Reader) (width int, height int, err error) {
	img, _, err := image.DecodeConfig(r)
	if err != nil {
		return 0, 0, err
	}
	width = img.Width
	height = img.Height
	return
}

func ColorToHex(c color.Color) string {
	r, g, b, _ := c.RGBA()

	return fmt.Sprintf("#%02X%02X%02X", uint8(r>>8), uint8(g>>8), uint8(b>>8))
}
