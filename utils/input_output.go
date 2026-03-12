package utils

import (
	"image"
	"image/png"
	"log"
	"os"
)

func LoadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)

	if err != nil {
		log.Fatalf("Failed to decode image: %v", err)
	}
	return img, nil
}

func SaveImage(path string, img image.Image) error {
	outputFile, err := os.Create(path)
	if err != nil {
		log.Println(err)
		return err
	}
	defer outputFile.Close()

	err = png.Encode(outputFile, img)
	if err != nil {
		log.Println(err)
		return err
	}

	log.Printf("Converted")
	return nil
}
