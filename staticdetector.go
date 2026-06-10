package main

import (
	"encoding/binary"
	"hash/fnv"
	"slices"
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

// StaticDetector spots a board that has settled into a cycle of period 1 (still
// life) or period 2 (e.g. a blinker) by comparing each generation's fingerprint
// against the previous two. An empty board is never considered static so the
// user can still paint on it manually.
type StaticDetector struct {
	recent []uint64 // fingerprints of the previous two generations
}

// observe records the fingerprint of the current generation and reports whether
// the board is static: its fingerprint matches the generation one or two ticks
// ago. empty boards always report false.
func (d *StaticDetector) observe(fp uint64, empty bool) bool {
	static := !empty && slices.Contains(d.recent, fp)

	d.recent = append(d.recent, fp)
	if len(d.recent) > 2 {
		d.recent = d.recent[len(d.recent)-2:]
	}

	return static
}

// reset forgets all observed history.
func (d *StaticDetector) reset() {
	d.recent = d.recent[:0]
}
