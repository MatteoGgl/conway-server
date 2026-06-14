package main

import (
	"embed"
	"image/png"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/disintegration/imaging"
)

const defaultRandomizeDensity = 0.3

//go:embed index.html
var indexHTML []byte

//go:embed img
var imgFS embed.FS

var (
	mu          sync.Mutex
	currentGrid *Grid
	gridOps     *GridOps = &GridOps{
		Ops: make([]GridOp, 0),
	}
	detector StaticDetector
)

// reseed replaces the board with a freshly randomized one and clears pending
// ops and detector history.
func reseed(density float64) {
	currentGrid = NewGrid(128, 128)
	currentGrid.Randomize(density, rand.New(rand.NewSource(time.Now().UnixNano())))
	gridOps = &GridOps{
		Ops: make([]GridOp, 0),
	}
	detector.reset()
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	trails := r.URL.Query().Get("trails") != "false"

	i, err := currentGrid.Image(trails)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	switch r.URL.Query().Get("r") {
	case "90":
		i = imaging.Rotate90(i)
	case "180":
		i = imaging.Rotate180(i)
	case "270":
		i = imaging.Rotate270(i)
	}

	advance := r.URL.Query().Get("advance") == "true"

	if err := png.Encode(w, i); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if advance {
		currentGrid = currentGrid.Tick()
		currentGrid.ConsumeOps(gridOps.Ops)
		gridOps.Ops = gridOps.Ops[:0]

		// A board whose state recurs has entered a cycle of some period and is
		// stuck forever; reseed it. An empty board is left alone so the user
		// can keep painting on it.
		fp, empty := currentGrid.scan()
		if detector.observe(fp, empty) {
			reseed(defaultRandomizeDensity)
		}
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	x, err := strconv.Atoi(r.FormValue("x"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	y, err := strconv.Atoi(r.FormValue("y"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if x < 0 || x >= currentGrid.Cols || y < 0 || y >= currentGrid.Rows {
		http.Error(w, "coordinates out of bounds", http.StatusBadRequest)
		return
	}

	var p GridOpPattern
	switch r.FormValue("pattern") {
	case "glider":
		p = Glider{}
	case "rpentomino":
		p = RPentomino{}
	case "gosper":
		p = GosperGliderGun{}
	default:
		http.Error(w, "Pattern is required", http.StatusBadRequest)
		return
	}
	gridOps.Append(NewGridOp(x, y, p))
	detector.reset()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func clearHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	currentGrid = NewGrid(128, 128)
	gridOps = &GridOps{
		Ops: make([]GridOp, 0),
	}
	detector.reset()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func randomizeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	density := defaultRandomizeDensity
	if v := r.FormValue("density"); v != "" {
		d, err := strconv.ParseFloat(v, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		density = d
	}

	mu.Lock()
	defer mu.Unlock()

	reseed(density)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	currentGrid = NewGrid(128, 128)

	http.Handle("/img/", http.FileServer(http.FS(imgFS)))
	http.HandleFunc("/grid.png", apiHandler)
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/clear", clearHandler)
	http.HandleFunc("/randomize", randomizeHandler)

	log.Println("Starting HTTP server on :8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}
