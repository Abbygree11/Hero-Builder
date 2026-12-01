package application

import (
	"net/http"

	"github.com/Abbygree11/Hero-Builder/internal/localization"
)

// These are static public text resources, not gameplay or account data.
func registerLocalization(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/i18n/v1/{locale}", func(w http.ResponseWriter, r *http.Request) {
		locale := localization.Locale(r.PathValue("locale"))
		if !locale.Valid() {
			apiFailure(w, ErrNotFound)
			return
		}
		bundle, err := localization.Load(locale)
		if err != nil {
			apiError(w, 503, "service_unavailable", "")
			return
		}
		authJSON(w, bundle)
	})
	mux.HandleFunc("GET /api/i18n/v1/client.mjs", func(w http.ResponseWriter, _ *http.Request) {
		b, err := localization.ClientModule()
		if err != nil {
			apiError(w, 503, "service_unavailable", "")
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(b)
	})
}
