package main

import (
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func resetGlobals() {
	currentGrid = NewGrid(128, 128)
	gridOps = &GridOps{Ops: make([]GridOp, 0)}
	detector.reset()
}

func TestApiHandlerOK(t *testing.T) {
	resetGlobals()
	req := httptest.NewRequest(http.MethodGet, "/grid.png", nil)
	w := httptest.NewRecorder()
	apiHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	ct := res.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/png") {
		t.Errorf("Content-Type = %q, want image/png", ct)
	}
}

func TestApiHandlerAdvance(t *testing.T) {
	resetGlobals()
	req := httptest.NewRequest(http.MethodGet, "/grid.png?advance=true", nil)
	w := httptest.NewRecorder()
	apiHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if _, err := png.Decode(res.Body); err != nil {
		t.Errorf("response is not a valid PNG: %v", err)
	}
}

func TestAddHandlerRedirect(t *testing.T) {
	resetGlobals()
	form := url.Values{"x": {"10"}, "y": {"10"}, "pattern": {"glider"}}
	req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	addHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusSeeOther {
		t.Errorf("status = %d, want 303", res.StatusCode)
	}
}

func TestAddHandlerInvalidPattern(t *testing.T) {
	resetGlobals()
	form := url.Values{"x": {"10"}, "y": {"10"}, "pattern": {"bogus"}}
	req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	addHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", res.StatusCode)
	}
}

func TestAddHandlerInvalidX(t *testing.T) {
	resetGlobals()
	form := url.Values{"x": {"notanumber"}, "y": {"10"}, "pattern": {"glider"}}
	req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	addHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", res.StatusCode)
	}
}

func TestAddHandlerWrongMethod(t *testing.T) {
	resetGlobals()
	req := httptest.NewRequest(http.MethodGet, "/add", nil)
	w := httptest.NewRecorder()
	addHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", res.StatusCode)
	}
}

func TestClearHandler(t *testing.T) {
	resetGlobals()
	gridOps.Append(NewGridOp(0, 0, Glider{}))

	req := httptest.NewRequest(http.MethodPost, "/clear", nil)
	w := httptest.NewRecorder()
	clearHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusSeeOther {
		t.Errorf("status = %d, want 303", res.StatusCode)
	}
	if len(gridOps.Ops) != 0 {
		t.Errorf("gridOps.Ops len = %d, want 0 after clear", len(gridOps.Ops))
	}
}

func TestRandomizeHandlerRedirect(t *testing.T) {
	resetGlobals()
	gridOps.Append(NewGridOp(0, 0, Glider{}))

	req := httptest.NewRequest(http.MethodPost, "/randomize", nil)
	w := httptest.NewRecorder()
	randomizeHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusSeeOther {
		t.Errorf("status = %d, want 303", res.StatusCode)
	}
	if len(gridOps.Ops) != 0 {
		t.Errorf("gridOps.Ops len = %d, want 0 after randomize", len(gridOps.Ops))
	}
	if countAlive(currentGrid) == 0 {
		t.Error("randomize produced an empty board")
	}
}

func TestRandomizeHandlerWrongMethod(t *testing.T) {
	resetGlobals()
	req := httptest.NewRequest(http.MethodGet, "/randomize", nil)
	w := httptest.NewRecorder()
	randomizeHandler(w, req)

	if res := w.Result(); res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", res.StatusCode)
	}
}

func TestApiHandlerRotation(t *testing.T) {
	for _, r := range []string{"90", "180", "270"} {
		resetGlobals()
		req := httptest.NewRequest(http.MethodGet, "/grid.png?r="+r, nil)
		w := httptest.NewRecorder()
		apiHandler(w, req)

		res := w.Result()
		if res.StatusCode != http.StatusOK {
			t.Errorf("r=%s: status = %d, want 200", r, res.StatusCode)
		}
		if _, err := png.Decode(res.Body); err != nil {
			t.Errorf("r=%s: response is not a valid PNG: %v", r, err)
		}
	}
}

func TestApiHandlerRotationUnknownIgnored(t *testing.T) {
	resetGlobals()
	req := httptest.NewRequest(http.MethodGet, "/grid.png?r=bogus", nil)
	w := httptest.NewRecorder()
	apiHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if _, err := png.Decode(res.Body); err != nil {
		t.Errorf("response is not a valid PNG: %v", err)
	}
}

func TestAddHandlerOutOfBounds(t *testing.T) {
	resetGlobals()
	form := url.Values{"x": {"999"}, "y": {"999"}, "pattern": {"glider"}}
	req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	addHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 for out-of-bounds coords", res.StatusCode)
	}
}
