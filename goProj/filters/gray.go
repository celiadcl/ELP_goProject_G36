package filters

import "image"

//petit rappel : rgba = rouge, vert, bleu, alpha (transparence)
//cf le cours go pour comprendre les bounds (included upper left et excluded lower right points) mais attention avec ce code on perd la donnée de transparence (alpha) car on convertit en gris
//image.Image represente une grille rect de couleurs
func RgbaToGray(img *image.Gray, bounds image.Rectangle) *image.Gray {
    for x := 0; x < bounds.Max.X; x++ {
        for y := 0; y < bounds.Max.Y; y++ {
            var colorPixRgba = img.GrayAt(x, y) //At renvoie la couleur du pixel (x,y) sous forme d'une interface Color
            img.SetGray(x, y, colorPixRgba) //Set modifie la couleur du pixel (x,y) de l'image nvlleImGray
        }
    }
    return img
}

