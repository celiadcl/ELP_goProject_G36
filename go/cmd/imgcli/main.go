package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"elp/imgproc"
)

func main() {
	in := flag.String("in", "", "image d'entrée")
	out := flag.String("out", "resultat.png", "image de sortie")
	filters := flag.String("filters", "invert", "filtres séparés par des virgules")
	workers := flag.Int("workers", 4, "nombre de goroutines")
	flag.Parse()

	img, err := imgproc.Load(*in)
	if err != nil {
		fmt.Println("Erreur de lecture :", err)
		os.Exit(1)
	}

	debut := time.Now()
	for _, nom := range strings.Split(*filters, ",") {
		switch nom {
		case "invert":
			img = imgproc.Invert(img, *workers)
		// Célia et Karim ajouteront leurs filtres ici, par exemple :
		// case "blur":
		//	img = imgproc.Blur(img, *workers)
		default:
			fmt.Println("Filtre inconnu :", nom)
			os.Exit(1)
		}
	}
	fmt.Printf("Filtres appliqués en %v avec %d goroutines\n", time.Since(debut), *workers)

	if err := img.Save(*out); err != nil {
		fmt.Println("Erreur d'écriture :", err)
		os.Exit(1)
	}
	fmt.Println("Image enregistrée :", *out)
}