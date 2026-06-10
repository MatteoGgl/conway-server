package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func advanceOnce() {
	req := httptest.NewRequest(http.MethodGet, "/grid.png?advance=true", nil)
	apiHandler(httptest.NewRecorder(), req)
}

func TestFingerprintSameConfigSameHash(t *testing.T) {
	g1 := NewGrid(20, 20)
	g2 := NewGrid(20, 20)
	setAlive(g1, [][2]int{{1, 1}, {2, 3}, {5, 5}})
	setAlive(g2, [][2]int{{1, 1}, {2, 3}, {5, 5}})
	if g1.fingerprint() != g2.fingerprint() {
		t.Error("identical configs produced different fingerprints")
	}
}

func TestFingerprintDifferentConfigDifferentHash(t *testing.T) {
	g1 := NewGrid(20, 20)
	g2 := NewGrid(20, 20)
	setAlive(g1, [][2]int{{1, 1}})
	setAlive(g2, [][2]int{{1, 2}})
	if g1.fingerprint() == g2.fingerprint() {
		t.Error("different configs produced equal fingerprints")
	}
}

func TestIsEmpty(t *testing.T) {
	g := NewGrid(20, 20)
	if !g.isEmpty() {
		t.Error("fresh grid should be empty")
	}
	setAlive(g, [][2]int{{3, 3}})
	if g.isEmpty() {
		t.Error("grid with a live cell should not be empty")
	}
}

func TestDetectorPeriod2Oscillator(t *testing.T) {
	var d StaticDetector
	// blinker: states A, B, A, B ...
	a, b := uint64(111), uint64(222)
	if d.observe(a, false) {
		t.Error("gen 1 should not be static")
	}
	if d.observe(b, false) {
		t.Error("gen 2 should not be static")
	}
	if !d.observe(a, false) {
		t.Error("gen 3 (A repeats after period 2) should be detected static")
	}
}

func TestDetectorPeriod1StillLife(t *testing.T) {
	var d StaticDetector
	a := uint64(999)
	if d.observe(a, false) {
		t.Error("gen 1 should not be static")
	}
	if !d.observe(a, false) {
		t.Error("gen 2 (unchanged still life) should be detected static")
	}
}

func TestDetectorEmptyBoardNeverStatic(t *testing.T) {
	var d StaticDetector
	empty := uint64(0)
	for i := 0; i < 5; i++ {
		if d.observe(empty, true) {
			t.Fatalf("empty board must never be reported static (iteration %d)", i)
		}
	}
}

func TestDetectorChangingBoardNotStatic(t *testing.T) {
	var d StaticDetector
	for i := 0; i < 6; i++ {
		if d.observe(uint64(i), false) {
			t.Fatalf("strictly changing board must not be static (iteration %d)", i)
		}
	}
}

func TestDetectorResetClearsHistory(t *testing.T) {
	var d StaticDetector
	a := uint64(7)
	d.observe(a, false)
	d.reset()
	if d.observe(a, false) {
		t.Error("after reset, a single observation must not be static")
	}
}

func TestApiHandlerReseedsBlinker(t *testing.T) {
	resetGlobals()
	// vertical 3-cell blinker: oscillates with period 2
	setAlive(currentGrid, [][2]int{{10, 10}, {10, 11}, {10, 12}})

	for i := 0; i < 3; i++ {
		advanceOnce()
	}

	if got := countAlive(currentGrid); got <= 3 {
		t.Errorf("period-2 blinker should trigger reseed; alive = %d, want a randomized (large) board", got)
	}
}

func TestApiHandlerReseedsStillLife(t *testing.T) {
	resetGlobals()
	// 2x2 block: stable still life (period 1)
	setAlive(currentGrid, [][2]int{{10, 10}, {10, 11}, {11, 10}, {11, 11}})

	for i := 0; i < 2; i++ {
		advanceOnce()
	}

	if got := countAlive(currentGrid); got <= 4 {
		t.Errorf("still life should trigger reseed; alive = %d, want a randomized (large) board", got)
	}
}

func TestApiHandlerEmptyBoardNotReseeded(t *testing.T) {
	resetGlobals() // empty board

	for i := 0; i < 5; i++ {
		advanceOnce()
	}

	if got := countAlive(currentGrid); got != 0 {
		t.Errorf("empty board must not be reseeded; alive = %d, want 0", got)
	}
}
