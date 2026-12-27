package filters

import (
	"image"
	"image/color"
)

// Mediane applique un filtre médian de rayon donné sur l'image, en parallèle.
// Pour rayon = 1, la fenêtre est de 3x3 ; pour rayon = 2, de 5x5, etc.
func Mediane(src *image.Gray, rayon int, workers int) *image.Gray {
	// Sécurité : un rayon négatif est ramené à 0 (image inchangée).
	if rayon < 0 {
		rayon = 0
	}

	bounds := src.Bounds()
	res := image.NewGray(bounds)
	// Côté du carré de voisins (toujours impair pour avoir un milieu exact).
	taille := 2*rayon + 1

	ParallelRows(bounds.Dy(), workers, func(y0, y1 int) {
		// Un tableau par goroutine (évite les conflits) réutilisé pour chaque pixel.
		voisins := make([]uint8, taille*taille)

		for y := bounds.Min.Y + y0; y < bounds.Min.Y+y1; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				// 1. Récupérer les pixels de la fenêtre en répétant le bord si on sort de l'image.
				k := 0
				for dy := -rayon; dy <= rayon; dy++ {
					ny := y + dy
					if ny < bounds.Min.Y {
						ny = bounds.Min.Y
					} else if ny >= bounds.Max.Y {
						ny = bounds.Max.Y - 1
					}

					for dx := -rayon; dx <= rayon; dx++ {
						nx := x + dx
						if nx < bounds.Min.X {
							nx = bounds.Min.X
						} else if nx >= bounds.Max.X {
							nx = bounds.Max.X - 1
						}

						voisins[k] = src.GrayAt(nx, ny).Y
						k++
					}
				}

				// 2. Tri à bulles par ordre croissant.
				for i := 0; i < len(voisins)-1; i++ {
					// À chaque tour, le plus grand élément est placé à la fin (d'où le -i).
					for j := 0; j < len(voisins)-1-i; j++ {
						if voisins[j] > voisins[j+1] {
							voisins[j], voisins[j+1] = voisins[j+1], voisins[j]
						}
					}
				}

				// 3. Remplacer le pixel central par la valeur du milieu (la médiane).
				res.SetGray(x, y, color.Gray{Y: voisins[len(voisins)/2]})
			}
		}
	})

	return res
}
