package filters

// Invert crée le négatif de l'image (255 - v), en parallèle.
func Invert(src *Gray, workers int) *Gray {
	dst := NewGray(src.W, src.H)
	ParallelRows(src.H, workers, func(y0, y1 int) {
		for y := y0; y < y1; y++ {
			for x := 0; x < src.W; x++ {
				dst.Set(x, y, 255-src.At(x, y))
			}
		}
	})
	return dst
}