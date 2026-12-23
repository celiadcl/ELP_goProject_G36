package filters

import (
	"image"
	"image/color"
)

// Invert crée le négatif de l'image (255 - v), en parallèle.
func Invert(src *image.Gray, workers int) *image.Gray {
	bounds := src.Bounds()
	dst := image.NewGray(bounds)

	ParallelRows(bounds.Dy(), workers, func(y0, y1 int) {
		for y := y0; y < y1; y++ {
			py := bounds.Min.Y + y
			for x := 0; x < bounds.Dx(); x++ {
				px := bounds.Min.X + x
				v := 255 - src.GrayAt(px, py).Y
				dst.SetGray(px, py, color.Gray{Y: v})
			}
		}
	})
	return dst
}