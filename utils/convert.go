package utils

import (
	"image"
	"image/draw"
)

type RGBHistogram [3][256]uint64

func ToGray(src image.Image) *image.Gray {
	bounds := src.Bounds()
	grayImg := image.NewGray(bounds)
	rgbaImg := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	a := 0.0
	b := 0.0
	c := 0.0
	k := 0
	draw.Draw(rgbaImg, rgbaImg.Bounds(), src, bounds.Min, draw.Src)
	for round := 0; round < 3; round++ {

		for i := 10; i >= 0; i-- {
			for j := 0; i+j <= 10; j++ {
				k = 10 - (i + j)
				if round == 0 {
					a = float64(i)
					b = float64(j)
					c = float64(k)
				} else if round == 1 {
					b = float64(i)
					c = float64(j)
					a = float64(k)
				} else {
					c = float64(i)
					a = float64(j)
					b = float64(k)
				}

				println(a, b, c)
			}
		}
	}
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {

			srcOffset := rgbaImg.PixOffset(x+bounds.Min.X, y+bounds.Min.Y)
			r := rgbaImg.Pix[srcOffset+0]
			g := rgbaImg.Pix[srcOffset+1]
			b := rgbaImg.Pix[srcOffset+2]

			gray := uint8(0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b))

			dstOffset := grayImg.PixOffset(x, y)
			grayImg.Pix[dstOffset] = gray
		}
	}

	return grayImg

}
