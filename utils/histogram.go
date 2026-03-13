package utils

import (
	"fmt"
	"image"
	"image/draw"
	"strings"
)

func MakeRGBHistogram(src image.Image) RGBHistogram {
	bounds := src.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, src, bounds.Min, draw.Src)

	var hist RGBHistogram
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			offset := rgba.PixOffset(x, y)
			r := rgba.Pix[offset]
			g := rgba.Pix[offset+1]
			b := rgba.Pix[offset+2]

			hist[0][r]++
			hist[1][g]++
			hist[2][b]++
		}
	}

	return hist

}

func PlotHistogram(hist RGBHistogram) {
	bins := 16

	width := 32

	binSize := 256 / bins

	rBinCounts := make([]int, bins)
	gBinCounts := make([]int, bins)
	bBinCounts := make([]int, bins)

	//for scaling
	maxCount := 0
	for i := 0; i < 256; i++ {
		currentBin := i / binSize

		rBinCounts[currentBin] += int(hist[0][i])
		gBinCounts[currentBin] += int(hist[1][i])
		bBinCounts[currentBin] += int(hist[2][i])
		if rBinCounts[currentBin] > maxCount {
			maxCount = rBinCounts[currentBin]
		}
		if gBinCounts[currentBin] > maxCount {
			maxCount = gBinCounts[currentBin]
		}
		if bBinCounts[currentBin] > maxCount {
			maxCount = bBinCounts[currentBin]
		}
	}
	if maxCount < 1 {
		maxCount = 1
	}
	fmt.Println(maxCount)
	fmt.Println("Red Histogram")

	for i := 0; i < bins; i++ {
		low := i * binSize
		high := (i+1)*binSize - 1
		if i == bins-1 {
			high = 255
		}

		barLength := int(float64(rBinCounts[i]) / float64(maxCount) * float64(width))
		bar := strings.Repeat("#", barLength)

		fmt.Printf("[%3d-%3d] %6d | %s\n", low, high, rBinCounts[i], bar)
	}

	fmt.Println("Green Histogram")

	for i := 0; i < bins; i++ {
		low := i * binSize
		high := (i+1)*binSize - 1
		if i == bins-1 {
			high = 255
		}

		barLength := int(float64(gBinCounts[i]) / float64(maxCount) * float64(width))
		bar := strings.Repeat("#", barLength)
		fmt.Printf("[%3d-%3d] %6d | %s\n", low, high, gBinCounts[i], bar)
	}

	fmt.Println("Blue Histogram")

	for i := 0; i < bins; i++ {
		low := i * binSize
		high := (i+1)*binSize - 1
		if i == bins-1 {
			high = 255
		}

		barLength := int(float64(bBinCounts[i]) / float64(maxCount) * float64(width))
		bar := strings.Repeat("#", barLength)

		fmt.Printf("[%3d-%3d] %6d | %s\n", low, high, bBinCounts[i], bar)
	}
}
