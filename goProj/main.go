package main

import (
	"ELP_goProject_G36/filters"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"strings"
	"time"
)

var(
	nbGoroutines = 4
)

func chargerImage(filepath string) (image.Image, error) {
	infile, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer infile.Close()
	img, _, err := image.Decode(infile)
	if err != nil {
		return nil, err
	}
	return img, nil
}

//prend en entrée une image Go standard et renvoie une Gray (pour appliquer les filtres)
func fromImage(img image.Image) (*image.Gray, image.Rectangle) {
	bounds := img.Bounds()
	newImGray := image.NewGray(bounds)
	for x := 0; x < bounds.Max.X; x++ {
        for y := 0; y < bounds.Max.Y; y++ {
			newImGray.Set(x, y, img.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}
	return newImGray, bounds
}

// ToImage convertit une Gray en image Go standard (pour l'enregistrer).
func toImage(g *image.Gray) image.Image {
	img := image.NewGray(image.Rect(0, 0, g.Bounds().Dx(), g.Bounds().Dy()))
	copy(img.Pix, g.Pix)
	return img
}

func main() {
	in := flag.String("in", "", "image d'entrée")
	out := flag.String("out", "resultat.png", "image de sortie")
	noms := flag.String("filters", "invert", "filtres séparés par des virgules")
	workers := flag.Int("workers", nbGoroutines, "nombre de goroutines")
	flag.Parse()

	imgSrc, err := chargerImage(*in)
	if err != nil {
		fmt.Println("Erreur de lecture :", err)
		os.Exit(1)
	}
	img, bounds := fromImage(imgSrc)

	debut := time.Now()
	for _, nom := range strings.Split(*noms, ",") {
		switch nom {
		case "invert":
			img = filters.Invert(img, *workers)
		case "bw":
			img = filters.RgbaToGray(img, bounds)
		// Ajoutez vos filtres ici, par exemple :
		// case "blur":
		//	img = filters.Blur(img, *workers)
		default:
			fmt.Println("Filtre inconnu :", nom)
			os.Exit(1)
		}
	}
	fmt.Printf("Filtres appliqués en %v avec %d goroutines\n", time.Since(debut), *workers)

	f, err := os.Create(*out)
	if err != nil {
		fmt.Println("Erreur d'écriture :", err)
		os.Exit(1)
	}
	defer f.Close()
	png.Encode(f, toImage(img))
	fmt.Println("Image enregistrée :", *out)
}