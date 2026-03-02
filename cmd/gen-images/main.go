package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

const cellSize = 8

var patterns = map[string][][]int{
	"img/glider.png": {
		{0, 0, 1},
		{1, 0, 1},
		{0, 1, 1},
	},
	"img/r-pentomino.png": {
		{0, 1, 1},
		{1, 1, 0},
		{0, 1, 0},
	},
	"img/gosper.png": {
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1},
		{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 1, 1, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	},
}

func renderPNG(path string, cells [][]int) error {
	rows := len(cells)
	cols := 0
	for _, row := range cells {
		if len(row) > cols {
			cols = len(row)
		}
	}
	size := cols
	if rows > size {
		size = rows
	}
	colOffset := (size - cols) / 2
	rowOffset := (size - rows) / 2
	img := image.NewRGBA(image.Rect(0, 0, size*cellSize, size*cellSize))
	for y := range img.Bounds().Max.Y {
		for x := range img.Bounds().Max.X {
			img.Set(x, y, color.Black)
		}
	}
	for r, row := range cells {
		for c, cell := range row {
			if cell == 1 {
				for dy := range cellSize {
					for dx := range cellSize {
						img.Set((colOffset+c)*cellSize+dx, (rowOffset+r)*cellSize+dy, color.White)
					}
				}
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func main() {
	for path, cells := range patterns {
		if err := renderPNG(path, cells); err != nil {
			panic(err)
		}
	}
}
