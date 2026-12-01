package application

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/localization"
)

func TestLocalizationResourcesHTTP(t *testing.T) {
	mux := http.NewServeMux()
	registerLocalization(mux)
	for _, locale := range []string{"en", "ru"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/i18n/v1/"+locale, nil))
		var b localization.Bundle
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &b) != nil || string(b.Locale) != locale || b.Version != 1 || b.UI["sheet.hit_points"] == "" {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for _, path := range []string{"/api/i18n/v1/fr", "/api/i18n/v1/en-US"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 404 {
			t.Fatal(w.Code)
		}
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/i18n/v1/client.mjs", nil))
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "text/javascript") || !strings.Contains(w.Body.String(), "createLocalizer") {
		t.Fatal(w.Code, w.Header())
	}
}
