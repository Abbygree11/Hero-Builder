package application

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStarterUIAssets(t *testing.T) {
	mux := http.NewServeMux()
	registerStarterUI(mux)
	for _, path := range []string{"/", "/ui/classic.css", "/ui/classic.mjs", "/ui/controller.mjs", "/ui/sheet-inputs.mjs", "/ui/theme.mjs", "/ui/media-controller.mjs", "/ui/media-cache.mjs", "/creator", "/ui/creator.css", "/ui/creator.mjs", "/ui/creator-model.mjs"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 200 || w.Body.Len() == 0 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(path, w.Code, w.Header())
		}
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ui/controller.test.mjs", nil))
	if w.Code != 404 {
		t.Fatal("unregistered asset exposed", w.Code)
	}
}
