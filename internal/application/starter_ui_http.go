package application

import (
	"net/http"

	"github.com/Abbygree11/Hero-Builder/internal/webui"
)

// Static shell contains no account or character data. Every gameplay read and
// write still uses the authenticated owner-scoped starter preview API.
func registerStarterUI(mux *http.ServeMux) {
	for _, asset := range []struct {
		path string
		name string
		mime string
	}{
		{"/{$}", "index.html", "text/html; charset=utf-8"},
		{"/ui/classic.css", "classic.css", "text/css; charset=utf-8"},
		{"/ui/classic.mjs", "classic.mjs", "text/javascript; charset=utf-8"},
		{"/ui/controller.mjs", "controller.mjs", "text/javascript; charset=utf-8"},
		{"/ui/sheet-inputs.mjs", "sheet-inputs.mjs", "text/javascript; charset=utf-8"},
		{"/ui/theme.mjs", "theme.mjs", "text/javascript; charset=utf-8"},
		{"/ui/media-controller.mjs", "media-controller.mjs", "text/javascript; charset=utf-8"},
		{"/ui/media-cache.mjs", "media-cache.mjs", "text/javascript; charset=utf-8"},
		{"/creator", "creator.html", "text/html; charset=utf-8"},
		{"/ui/creator.css", "creator.css", "text/css; charset=utf-8"},
		{"/ui/creator.mjs", "creator.mjs", "text/javascript; charset=utf-8"},
		{"/ui/creator-model.mjs", "creator-model.mjs", "text/javascript; charset=utf-8"},
	} {
		mux.HandleFunc("GET "+asset.path, func(w http.ResponseWriter, _ *http.Request) {
			authHeaders(w)
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' blob:; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
			b, err := webui.Read(asset.name)
			if err != nil {
				apiError(w, 503, "service_unavailable", "")
				return
			}
			w.Header().Set("Content-Type", asset.mime)
			_, _ = w.Write(b)
		})
	}
}
