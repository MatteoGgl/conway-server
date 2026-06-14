package main

import (
	"image"
	"image/color"
	"image/draw"
	"math/rand"
)

type Grid struct {
	Cols       int
	Rows       int
	CurrentGen uint
	grid       [][]*Cell
	meta       *MetaGrid
}

func NewGrid(cols int, rows int) *Grid {
	grid := make([][]*Cell, cols)
	for c := range grid {
		grid[c] = make([]*Cell, rows)

		for r := range grid[c] {
			grid[c][r] = &Cell{}
		}
	}

	meta := NewMetaGrid(cols, rows)

	return &Grid{
		Cols:       cols,
		Rows:       rows,
		CurrentGen: 0,
		grid:       grid,
		meta:       meta,
	}
}

func (g *Grid) Image(trails bool) (image.Image, error) {
	i := image.NewRGBA(image.Rect(0, 0, g.Cols, g.Rows))

	draw.Draw(i, i.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	for c, rows := range g.grid {
		for r := range rows {
			i.SetRGBA(c, r, g.meta.color(c, r, trails))
		}
	}

	return i, nil
}

func (g *Grid) Tick() *Grid {
	newGrid := NewGrid(g.Cols, g.Rows)
	newGrid.meta = g.meta

	for c, rows := range g.grid {
		for r, cell := range rows {
			aliveNeighbours := g.aliveNeighbours(c, r)

			if cell.State == Dead {
				if aliveNeighbours == 3 {
					newGrid.giveBirth(c, r)
				}
				continue
			}

			switch {
			case aliveNeighbours < 2, aliveNeighbours > 3:
				newGrid.kill(c, r)
			default:
				newGrid.giveBirth(c, r)
			}
		}
	}

	newGrid.meta.tick()

	newGrid.CurrentGen += 1

	return newGrid
}

func (g *Grid) giveBirth(c int, r int) {
	g.grid[c][r].State = Alive

	g.meta.giveBirth(c, r)
}

func (g *Grid) kill(c int, r int) {
	g.grid[c][r].State = Dead

	g.meta.kill(c, r)
}

func (g *Grid) neighbours(c int, r int) []*Cell {
	cells := make([]*Cell, 0)

	for neighbourColumn := c - 1; neighbourColumn <= c+1; neighbourColumn++ {
		if neighbourColumn < 0 || neighbourColumn > int(g.Cols)-1 {
			continue
		}

		for neighbourRow := r - 1; neighbourRow <= r+1; neighbourRow++ {
			if neighbourRow < 0 || neighbourRow > int(g.Rows)-1 {
				continue
			}

			if neighbourColumn == c && neighbourRow == r {
				continue
			}

			neighbourCell := g.grid[neighbourColumn][neighbourRow]

			cells = append(cells, neighbourCell)
		}
	}

	return cells
}

func (g *Grid) aliveNeighbours(c int, r int) int {
	n := g.neighbours(c, r)

	var living int
	for _, c := range n {
		if c.State == Alive {
			living++
		}
	}

	return living
}

// Randomize fills the grid with random live cells. density is the probability
// (0..1, clamped) that any given cell is born. Meta state is kept in sync so the
// board renders immediately.
func (g *Grid) Randomize(density float64, r *rand.Rand) {
	if density < 0 {
		density = 0
	}
	if density > 1 {
		density = 1
	}

	for c := range g.grid {
		for row := range g.grid[c] {
			if r.Float64() < density {
				g.giveBirth(c, row)
			} else {
				g.grid[c][row].State = Dead
				g.meta.setDead(c, row)
			}
		}
	}
}

func (g *Grid) ConsumeOps(ops []GridOp) {
	for _, op := range ops {
		op.Execute(g)
	}
}
