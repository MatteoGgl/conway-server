package main

import (
	"testing"
)

func setAlive(g *Grid, coords [][2]int) {
	for _, c := range coords {
		g.grid[c[0]][c[1]].State = Alive
	}
}

func TestTickRules(t *testing.T) {
	tests := []struct {
		name      string
		alive     [][2]int
		checkCol  int
		checkRow  int
		wantState State
	}{
		{
			name:      "underpopulation: live cell with 1 neighbour dies",
			alive:     [][2]int{{5, 5}, {5, 6}},
			checkCol:  5,
			checkRow:  5,
			wantState: Dead,
		},
		{
			name:      "overpopulation: live cell with 4 neighbours dies",
			alive:     [][2]int{{5, 5}, {4, 5}, {6, 5}, {5, 4}, {5, 6}},
			checkCol:  5,
			checkRow:  5,
			wantState: Dead,
		},
		{
			name:      "survival: live cell with 2 neighbours survives",
			alive:     [][2]int{{5, 5}, {4, 5}, {6, 5}},
			checkCol:  5,
			checkRow:  5,
			wantState: Alive,
		},
		{
			name:      "survival: live cell with 3 neighbours survives",
			alive:     [][2]int{{5, 5}, {4, 5}, {6, 5}, {5, 4}},
			checkCol:  5,
			checkRow:  5,
			wantState: Alive,
		},
		{
			name:      "birth: dead cell with exactly 3 neighbours becomes alive",
			alive:     [][2]int{{4, 5}, {6, 5}, {5, 4}},
			checkCol:  5,
			checkRow:  5,
			wantState: Alive,
		},
		{
			name:      "no birth: dead cell with 2 neighbours stays dead",
			alive:     [][2]int{{4, 5}, {6, 5}},
			checkCol:  5,
			checkRow:  5,
			wantState: Dead,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGrid(20, 20)
			setAlive(g, tt.alive)
			next := g.Tick()
			got := next.grid[tt.checkCol][tt.checkRow].State
			if got != tt.wantState {
				t.Errorf("cell [%d][%d]: got %v, want %v", tt.checkCol, tt.checkRow, got, tt.wantState)
			}
		})
	}
}

func TestAliveNeighboursCorner(t *testing.T) {
	g := NewGrid(10, 10)
	setAlive(g, [][2]int{{1, 0}, {0, 1}, {1, 1}})
	n := g.aliveNeighbours(0, 0)
	if n != 3 {
		t.Errorf("corner (0,0): got %d alive neighbours, want 3", n)
	}
}

func TestAliveNeighboursEdge(t *testing.T) {
	g := NewGrid(10, 10)
	setAlive(g, [][2]int{{0, 4}, {0, 6}, {1, 4}, {1, 5}, {1, 6}})
	n := g.aliveNeighbours(0, 5)
	if n != 5 {
		t.Errorf("edge (0,5): got %d alive neighbours, want 5", n)
	}
}

func TestAliveNeighboursNoPanic(t *testing.T) {
	g := NewGrid(10, 10)
	corners := [][2]int{{0, 0}, {9, 0}, {0, 9}, {9, 9}}
	for _, c := range corners {
		g.aliveNeighbours(c[0], c[1])
	}
}

func TestImage(t *testing.T) {
	g := NewGrid(20, 20)
	img, err := g.Image()
	if err != nil {
		t.Fatalf("Image() returned error: %v", err)
	}
	if img == nil {
		t.Fatal("Image() returned nil")
	}
	bounds := img.Bounds()
	if bounds.Dx() != g.Cols || bounds.Dy() != g.Rows {
		t.Errorf("Image() bounds = %v, want %dx%d", bounds, g.Cols, g.Rows)
	}
}
