package imgproc
import (
	"image"
	"image/color"
	_ "image/jpeg" // permet de lire les JPEG
	"image/png"
	"os"
)

type Gray struct {
	W, H int 
	Pix  []uint8 
}

func NewGray(w, h int) *Gray{
	return &Gray{W: w, H: h, Pix:
	make([]uint8, w*h)}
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

// FromImage convertit n'importe quelle image Go en Gray.
func FromImage(img image.Image) *Gray {
	b := img.Bounds()
	g := NewGray(b.Dx(), b.Dy())
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := color.GrayModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.Gray)
			g.Set(x, y, c.Y)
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

// Load lit un fichier PNG ou JPEG et le convertit en gris.
func Load(path string) (*Gray, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return FromImage(img), nil
}

// Save enregistre l'image en PNG.
func (g *Gray) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, g.ToImage())
}