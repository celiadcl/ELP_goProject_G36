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

func main() {
	in := flag.String("in", "", "image d'entrée")
	out := flag.String("out", "resultat.png", "image de sortie")
	noms := flag.String("filters", "invert", "filtres séparés par des virgules")
	workers := flag.Int("workers", 4, "nombre de goroutines")
	flag.Parse()

	src, err := chargerImage(*in)
	if err != nil {
		fmt.Println("Erreur de lecture :", err)
		os.Exit(1)
	}
	img := filters.FromImage(src)

	debut := time.Now()
	for _, nom := range strings.Split(*noms, ",") {
		switch nom {
		case "invert":
			img = filters.Invert(img, *workers)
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
	png.Encode(f, img.ToImage())
	fmt.Println("Image enregistrée :", *out)
}