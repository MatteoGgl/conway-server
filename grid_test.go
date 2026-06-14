package main

import (
	"math/rand"
	"testing"
)

func countAlive(g *Grid) int {
	var n int
	for c := range g.grid {
		for r := range g.grid[c] {
			if g.grid[c][r].State == Alive {
				n++
			}
		}
	}
	return n
}

func TestRandomizeDensityZeroAllDead(t *testing.T) {
	g := NewGrid(20, 20)
	setAlive(g, [][2]int{{1, 1}, {2, 2}})
	g.Randomize(0, rand.New(rand.NewSource(1)))
	if got := countAlive(g); got != 0 {
		t.Errorf("density 0: got %d alive, want 0", got)
	}
}

func TestRandomizeDensityOneAllAlive(t *testing.T) {
	g := NewGrid(20, 20)
	g.Randomize(1, rand.New(rand.NewSource(1)))
	if got, want := countAlive(g), g.Cols*g.Rows; got != want {
		t.Errorf("density 1: got %d alive, want %d", got, want)
	}
}

func TestRandomizeDensityClamped(t *testing.T) {
	g := NewGrid(20, 20)
	g.Randomize(5, rand.New(rand.NewSource(1)))
	if got, want := countAlive(g), g.Cols*g.Rows; got != want {
		t.Errorf("density >1 should clamp to 1: got %d alive, want %d", got, want)
	}

	g2 := NewGrid(20, 20)
	setAlive(g2, [][2]int{{1, 1}})
	g2.Randomize(-2, rand.New(rand.NewSource(1)))
	if got := countAlive(g2); got != 0 {
		t.Errorf("density <0 should clamp to 0: got %d alive, want 0", got)
	}
}

func TestRandomizeDeterministicWithSeed(t *testing.T) {
	g1 := NewGrid(30, 30)
	g2 := NewGrid(30, 30)
	g1.Randomize(0.5, rand.New(rand.NewSource(42)))
	g2.Randomize(0.5, rand.New(rand.NewSource(42)))
	for c := range g1.grid {
		for r := range g1.grid[c] {
			if g1.grid[c][r].State != g2.grid[c][r].State {
				t.Fatalf("same seed produced different boards at [%d][%d]", c, r)
			}
		}
	}
}

func TestRandomizeUpdatesMeta(t *testing.T) {
	g := NewGrid(20, 20)
	g.Randomize(1, rand.New(rand.NewSource(1)))
	if g.meta.grid[0][0].State != MetaCellStateAlive {
		t.Errorf("meta not updated: cell [0][0] state = %v, want alive", g.meta.grid[0][0].State)
	}
}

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
	img, err := g.Image(true)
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
