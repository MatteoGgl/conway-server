package main

import "testing"

var gliderAliveCells = [][2]int{{2, 0}, {0, 1}, {2, 1}, {1, 2}, {2, 2}}

func TestGliderExecuteAliveCells(t *testing.T) {
	g := NewGrid(10, 10)
	op := NewGridOp(0, 0, Glider{})
	op.Execute(g)

	for _, coord := range gliderAliveCells {
		col, row := coord[0], coord[1]
		if g.grid[col][row].State != Alive {
			t.Errorf("glider at (0,0): cell [%d][%d] want Alive, got Dead", col, row)
		}
	}
}

func TestGliderExecuteDeadCells(t *testing.T) {
	g := NewGrid(10, 10)
	g.grid[0][0].State = Alive
	g.grid[1][0].State = Alive
	g.grid[1][1].State = Alive

	op := NewGridOp(0, 0, Glider{})
	op.Execute(g)

	deadCells := [][2]int{{0, 0}, {1, 0}, {1, 1}}
	for _, coord := range deadCells {
		col, row := coord[0], coord[1]
		if g.grid[col][row].State != Dead {
			t.Errorf("glider at (0,0): cell [%d][%d] want Dead, got Alive", col, row)
		}
	}
}

func TestGliderExecuteOutOfBounds(t *testing.T) {
	g := NewGrid(10, 10)
	op := NewGridOp(999, 999, Glider{})
	op.Execute(g)
}
