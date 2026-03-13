package main

import "image-processing/services"

func main() {

	inputPath := "input.png"
	outputPath := "output.png"
	service := services.NewService()
	//service.ConvertToGray(inputPath, outputPath)
	service.Equalize(inputPath, outputPath)
}
