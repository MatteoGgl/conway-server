package main

import (
	"image/color"
)

const (
	maxDeadFor = 3
)

type MetaCellState int

const (
	MetaCellStateAlive MetaCellState = iota
	MetaCellStateDying
	MetaCellStateDead
)

type MetaCell struct {
	State   MetaCellState
	DeadFor int
}

// color renders the cell. When trails is false, dying cells render black
// (pure Conway) instead of fading red.
func (mc *MetaCell) color(trails bool) color.RGBA {
	switch mc.State {
	case MetaCellStateAlive:
		return color.RGBA{255, 255, 255, 255}
	case MetaCellStateDying:
		if !trails {
			return color.RGBA{0, 0, 0, 255}
		}

		alpha := uint8(255 - (255/maxDeadFor)*mc.DeadFor)

		return color.RGBA{alpha, 0, 0, 255}
	case MetaCellStateDead:
		return color.RGBA{0, 0, 0, 255}
	default:
		return color.RGBA{0, 0, 0, 255}
	}
}

func (mc *MetaCell) tick() {
	if mc.State == MetaCellStateDying {
		mc.DeadFor++
	}

	if mc.DeadFor > maxDeadFor {
		mc.State = MetaCellStateDead
	}
}

func (mc *MetaCell) kill() {
	mc.State = MetaCellStateDying
	mc.DeadFor = 0
}

func (mc *MetaCell) giveBirth() {
	mc.State = MetaCellStateAlive
	mc.DeadFor = 0
}

type MetaGrid struct {
	Cols int
	Rows int
	grid [][]MetaCell
}

func NewMetaGrid(cols int, rows int) *MetaGrid {
	grid := make([][]MetaCell, cols)
	for c := range grid {
		grid[c] = make([]MetaCell, rows)

		for r := range grid[c] {
			grid[c][r] = MetaCell{
				State:   MetaCellStateDead,
				DeadFor: 0,
			}
		}
	}

	return &MetaGrid{
		Cols: cols,
		Rows: rows,
		grid: grid,
	}
}

func (g *MetaGrid) tick() {
	for c := range g.grid {
		for r := range g.grid[c] {
			g.grid[c][r].tick()
		}
	}
}

func (g *MetaGrid) kill(c int, r int) {
	g.grid[c][r].kill()
}

func (g *MetaGrid) giveBirth(c int, r int) {
	g.grid[c][r].giveBirth()
}

func (g *MetaGrid) setDead(c int, r int) {
	g.grid[c][r].State = MetaCellStateDead
	g.grid[c][r].DeadFor = 0
}

func (g *MetaGrid) color(c int, r int, trails bool) color.RGBA {
	return g.grid[c][r].color(trails)
}
