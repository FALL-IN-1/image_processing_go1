package services

import (
	"fmt"
	"image-processing/utils"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ConvertToGray(inputPath, outputPath string) error {
	img, err := utils.LoadImage(inputPath)
	if err != nil {
		return err
	}
	gray := utils.ToGray(img)
	err = utils.SaveImage(outputPath, gray)
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) Equalize(inputPath string, outputPath string) error {
	img, err := utils.LoadImage(inputPath)
	if err != nil {
		return err
	}

	hist := utils.MakeRGBHistogram(img)
	utils.PlotHistogram(hist)

	equalized := utils.EqualizeImg(img)
	err = utils.SaveImage("equalized.png", equalized)
	if err != nil {
		fmt.Println("Error saving equalized image")
		return err

	}

	randomized := utils.RandomizeImg(img)
	err = utils.SaveImage("randomized.png", randomized)
	if err != nil {
		fmt.Println("Error saving randomized image")
		return err
	}
	return nil
}
