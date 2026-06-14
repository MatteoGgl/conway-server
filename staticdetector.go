package main

import (
	"encoding/binary"
	"hash/fnv"
)

// scan walks the grid once, returning a hash of the live-cell configuration and
// whether the board is empty. Two grids with the same set of live cells (at the
// same positions) hash equal; any difference in live cells changes the hash.
func (g *Grid) scan() (fp uint64, empty bool) {
	h := fnv.New64a()
	var buf [8]byte
	empty = true
	for c := range g.grid {
		for r := range g.grid[c] {
			if g.grid[c][r].State == Alive {
				empty = false
				idx := uint64(c)*uint64(g.Rows) + uint64(r)
				binary.LittleEndian.PutUint64(buf[:], idx)
				h.Write(buf[:])
			}
		}
	}
	return h.Sum64(), empty
}

// fingerprint returns a hash of the live-cell configuration.
func (g *Grid) fingerprint() uint64 {
	fp, _ := g.scan()
	return fp
}

// isEmpty reports whether the grid has no live cells.
func (g *Grid) isEmpty() bool {
	_, empty := g.scan()
	return empty
}

// StaticDetector spots a board that has settled into a cycle of any period by
// remembering every fingerprint seen since the last reset. Game of Life is
// deterministic, so the moment a fingerprint recurs the board is provably stuck
// in a loop forever (still life, blinker, or longer oscillator alike). An empty
// board is never considered static so the user can still paint on it manually.
type StaticDetector struct {
	seen map[uint64]struct{} // every fingerprint observed since the last reset
}

// observe records the fingerprint of the current generation and reports whether
// the board is static: a non-empty fingerprint that has been seen before. Empty
// boards always report false and are not recorded.
func (d *StaticDetector) observe(fp uint64, empty bool) bool {
	if empty {
		return false
	}
	if d.seen == nil {
		d.seen = make(map[uint64]struct{})
	}

	_, repeat := d.seen[fp]
	d.seen[fp] = struct{}{}

	return repeat
}

// reset forgets all observed history.
func (d *StaticDetector) reset() {
	clear(d.seen)
}

// len reports how many distinct fingerprints are currently remembered.
func (d *StaticDetector) len() int {
	return len(d.seen)
}
