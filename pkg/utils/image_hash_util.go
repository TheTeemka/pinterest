package utils

import (
	"fmt"
	"image"
	"io"

	"github.com/corona10/goimagehash"
)

func ComputeAverageHash(img *image.Image) ([]uint64, error) {
	hash, err := goimagehash.ExtAverageHash(*img, 16, 16)
	if err != nil {
		return nil, err
	}
	return hash.GetHash(), nil
}

func ComputeDifferenceHash(img *image.Image) ([]uint64, error) {
	hash, err := goimagehash.ExtDifferenceHash(*img, 16, 16)
	if err != nil {
		return nil, err
	}
	return hash.GetHash(), nil
}

func ComputePerceptionHash(img *image.Image) ([]uint64, error) {
	hash, err := goimagehash.ExtPerceptionHash(*img, 16, 16)
	if err != nil {
		return nil, err
	}
	return hash.GetHash(), nil
}

func ComputeColorHistogram(img image.Image, bins int) []float64 {
	hist := make([]float64, bins*3) // R, G, B
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			rBin := int((r >> 8) * uint32(bins) / 256)
			gBin := int((g >> 8) * uint32(bins) / 256)
			bBin := int((b >> 8) * uint32(bins) / 256)
			hist[rBin]++
			hist[bins+gBin]++
			hist[2*bins+bBin]++
		}
	}
	// Normalize
	total := float64((bounds.Max.X - bounds.Min.X) * (bounds.Max.Y - bounds.Min.Y))
	for i := range hist {
		hist[i] /= total
	}
	return hist
}

// Combined function to compute all hashes from one image
func ComputeAllStructureHashes(r io.Reader) ([]uint64, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}
	avg, err := ComputeAverageHash(&img)
	if err != nil {
		return nil, err
	}
	diff, err := ComputeDifferenceHash(&img)
	if err != nil {
		return nil, err
	}
	perc, err := ComputePerceptionHash(&img)
	if err != nil {
		return nil, err
	}
	return append(avg, append(diff, perc...)...), nil
}

func HashToBitString(hash []uint64) string {
	bitString := ""
	for _, part := range hash {
		bitString += fmt.Sprintf("%064b", part)
	}
	return bitString
}
