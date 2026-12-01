package application

import (
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/compendium"
)

func registerCompendium(mux *http.ServeMux, auth *AuthHTTP, catalog *compendium.Catalog) {
	mux.Handle("GET /api/v5/compendium/{edition}/sources", auth.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, ok := catalog.Sources(r.PathValue("edition"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		authJSON(w, s)
	})))
	mux.Handle("GET /api/v5/compendium/{edition}", auth.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, ok := catalog.Summary(r.PathValue("edition"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		authJSON(w, s)
	})))
	mux.Handle("GET /api/v5/compendium/{edition}/{category}", auth.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		offset, limit := 0, 25
		var err error
		if q.Has("offset") {
			offset, err = strconv.Atoi(q.Get("offset"))
			if err != nil || offset < 0 {
				http.Error(w, "invalid offset", http.StatusBadRequest)
				return
			}
		}
		if q.Has("limit") {
			limit, err = strconv.Atoi(q.Get("limit"))
			if err != nil || limit < 1 || limit > 100 {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
		}
		if len(q.Get("q")) > 256 {
			http.Error(w, "query too long", http.StatusBadRequest)
			return
		}
		entries, total, ok := catalog.Search(r.PathValue("edition"), r.PathValue("category"), q.Get("q"), offset, limit)
		if !ok {
			http.NotFound(w, r)
			return
		}
		authJSON(w, struct {
			Coverage string             `json:"coverage"`
			Total    int                `json:"total"`
			Entries  []compendium.Entry `json:"entries"`
		}{Coverage: "reference_only", Total: total, Entries: entries})
	})))
}
