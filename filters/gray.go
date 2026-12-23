package filters

import "image"

// Gray est une image en niveaux de gris.
type Gray struct {
	W, H int     // largeur et hauteur en pixels
	Pix  []uint8 // tous les pixels, ligne après ligne
}

// NewGray crée une image noire de taille w x h.
func NewGray(w, h int) *Gray {
	return &Gray{W: w, H: h, Pix: make([]uint8, w*h)}
}

// At renvoie la valeur du pixel (x, y).
// Si (x, y) sort de l'image, on prend le pixel du bord le plus proche.
func (g *Gray) At(x, y int) uint8 {
	if x < 0 {
		x = 0
	} else if x >= g.W {
		x = g.W - 1
	}
	if y < 0 {
		y = 0
	} else if y >= g.H {
		y = g.H - 1
	}
	return g.Pix[y*g.W+x]
}

// Set change la valeur du pixel (x, y).
func (g *Gray) Set(x, y int, v uint8) {
	g.Pix[y*g.W+x] = v
}

// FromImage convertit une image en Gray,
// en utilisant RgbaToGray (bw.go) pour le passage en noir et blanc.
func FromImage(img image.Image) *Gray {
	gi := RgbaToGray(img)
	b := gi.Bounds()
	g := NewGray(b.Dx(), b.Dy())
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			g.Set(x, y, gi.GrayAt(b.Min.X+x, b.Min.Y+y).Y)
		}
	}
	return g
}

// ToImage convertit une Gray en image Go standard (pour l'enregistrer).
func (g *Gray) ToImage() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, g.W, g.H))
	copy(img.Pix, g.Pix)
	return img
}