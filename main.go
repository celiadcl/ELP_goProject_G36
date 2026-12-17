package main

import (
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"ELP_goProject_G36/filters"
)

func chargerImage (filepath string) (image.Image, error) {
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
	var img, _ = chargerImage("hippo.jpg")
var gray = filters.RgbaToGray(img)

    // Save as gray.png
    f, _ := os.Create("gray.png")
    defer f.Close()
    png.Encode(f, gray)
}