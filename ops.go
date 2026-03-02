package main

type GridOpPattern interface {
	name() string
	pattern() [][]int
}

type Glider struct{}

func (g Glider) name() string {
	return "glider"
}

func (g Glider) pattern() [][]int {
	return [][]int{
		{0, 0, 1},
		{1, 0, 1},
		{0, 1, 1},
	}
}

type RPentomino struct{}

func (r RPentomino) name() string {
	return "r-pentomino"
}

func (r RPentomino) pattern() [][]int {
	return [][]int{
		{0, 1, 1},
		{1, 1, 0},
		{0, 1, 0},
	}
}

type GosperGliderGun struct{}

func (ggg GosperGliderGun) name() string {
	return "gosper-glider-gun"
}

func (ggg GosperGliderGun) pattern() [][]int {
	return [][]int{
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1},
		{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 1, 1, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
}

type GridOps struct {
	Ops []GridOp
}

func (g *GridOps) Append(op GridOp) {
	g.Ops = append(g.Ops, op)
}

type GridOp struct {
	c       int
	r       int
	pattern GridOpPattern
}

func NewGridOp(x int, y int, pattern GridOpPattern) GridOp {
	return GridOp{
		c:       x,
		r:       y,
		pattern: pattern,
	}
}

func (op GridOp) Execute(g *Grid) {
	for r, row := range op.pattern.pattern() {
		for c, cell := range row {
			col := op.c + c
			row_ := op.r + r
			if col < 0 || col >= g.Cols || row_ < 0 || row_ >= g.Rows {
				continue
			}
			if cell == 1 {
				g.grid[col][row_].State = Alive
			} else {
				g.grid[col][row_].State = Dead
			}
		}
	}
}
