package services

import "image-processing/utils"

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
