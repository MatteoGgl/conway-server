package main

import (
	"image/png"
	"log"
	"math/rand"
	"net/http"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/disintegration/imaging"
)

const defaultRandomizeDensity = 0.3

var (
	mu          sync.Mutex
	currentGrid *Grid
	gridOps     *GridOps = &GridOps{
		Ops: make([]GridOp, 0),
	}
)

func apiHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	i, err := currentGrid.Image()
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
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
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

	currentGrid = NewGrid(128, 128)
	currentGrid.Randomize(density, rand.New(rand.NewSource(time.Now().UnixNano())))
	gridOps = &GridOps{
		Ops: make([]GridOp, 0),
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	currentGrid = NewGrid(128, 128)

	http.HandleFunc("/img/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("img", r.URL.Path[4:]))
	})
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
