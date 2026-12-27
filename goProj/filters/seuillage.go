package filters

import (
	"image"
	"image/color"
)

// Seuillage binarise l'image en noir (0) ou blanc (255) selon le seuil donné, en parallèle.
func Seuillage(src *image.Gray, seuil uint8, workers int) *image.Gray {
	bounds := src.Bounds()
	res := image.NewGray(bounds)

	ParallelRows(bounds.Dy(), workers, func(y0, y1 int) {
		for y := bounds.Min.Y + y0; y < bounds.Min.Y+y1; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				var val uint8
				if src.GrayAt(x, y).Y >= seuil {
					val = 255
				} else {
					val = 0
				}
				res.SetGray(x, y, color.Gray{Y: val})
			}
		}
	})

	return res
}
