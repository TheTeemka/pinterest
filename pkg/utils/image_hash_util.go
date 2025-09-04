package utils

import (
	"image"

	"github.com/corona10/goimagehash"
)

func ComputeAverageHash(img image.Image) (uint64, error) {
	hash, err := goimagehash.AverageHash(img)
	if err != nil {
		return 0, err
	}
	return hash.GetHash(), nil
}

func ComputeDifferenceHash(img image.Image) (uint64, error) {
	hash, err := goimagehash.DifferenceHash(img)
	if err != nil {
		return 0, err
	}
	return hash.GetHash(), nil
}

// func ComputeExtAverageHash(img image.Image) ([]uint64, error) {
// 	hash, err := goimagehash.ExtAverageHash(img, img.Bounds().Dx(), img.Bounds().Dy())
// 	if err != nil {
// 		return nil, err
// 	}
// 	return hash.GetHash(), nil
// }

func ComputePerceptionHash(img image.Image) ([]uint64, error) {
	perceptionHash, err := goimagehash.ExtPerceptionHash(img, 16, 16)
	if err != nil {
		return nil, err
	}

	return perceptionHash.GetHash(), nil
}
