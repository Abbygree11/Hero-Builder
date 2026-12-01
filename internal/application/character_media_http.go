package application

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/media"
)

type characterMediaHTTP struct {
	store   *CharacterMediaStore
	uploads chan struct{}
}

// Only registered under the existing development starter-preview flag.
func registerCharacterMedia(mux *http.ServeMux, auth *AuthHTTP, store *CharacterMediaStore) {
	h := &characterMediaHTTP{store: store, uploads: make(chan struct{}, 2)}
	const root = "/api/v5/characters/{id}/starter-preview/media"
	mux.Handle("GET "+root, auth.Require(http.HandlerFunc(h.manifest)))
	mux.Handle("GET "+root+"/assets/{asset}", auth.Require(http.HandlerFunc(h.read)))
	mux.Handle("PUT "+root+"/slots/{section}/{position}", auth.Require(http.HandlerFunc(h.mutate)))
	mux.Handle("DELETE "+root+"/slots/{section}/{position}", auth.Require(http.HandlerFunc(h.mutate)))
}

func mediaRequestScope(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return "", "", false
	}
	id := r.PathValue("id")
	if !mediaScope(owner, id) || r.URL.RawQuery != "" {
		apiFailure(w, ErrInvalid)
		return "", "", false
	}
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	return owner, id, true
}

func (h *characterMediaHTTP) manifest(w http.ResponseWriter, r *http.Request) {
	owner, id, ok := mediaRequestScope(w, r)
	if !ok {
		return
	}
	v, err := h.store.Manifest(r.Context(), owner, id)
	if err != nil {
		apiFailure(w, err)
		return
	}
	authJSON(w, v)
}

func (h *characterMediaHTTP) read(w http.ResponseWriter, r *http.Request) {
	owner, id, ok := mediaRequestScope(w, r)
	if !ok {
		return
	}
	v, err := h.store.Read(r.Context(), owner, id, r.PathValue("asset"))
	if err != nil {
		apiFailure(w, err)
		return
	}
	w.Header().Set("X-HB-Media-Owner", owner)
	w.Header().Set("Content-Type", v.MIME)
	w.Header().Set("Content-Length", strconv.Itoa(len(v.Bytes)))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; sandbox")
	w.Header().Set("Content-Disposition", "inline")
	_, _ = w.Write(v.Bytes)
}

func mediaMutationHeaders(r *http.Request) (string, int64, MediaSlot, error) {
	ops := r.Header.Values("X-HB-Operation-ID")
	revisions := r.Header.Values("X-HB-Media-Revision")
	if len(ops) != 1 || len(revisions) != 1 || !apiCharacterID(ops[0]) {
		return "", 0, MediaSlot{}, ErrInvalid
	}
	rev, err := strconv.ParseInt(revisions[0], 10, 64)
	if err != nil || rev < 0 || strconv.FormatInt(rev, 10) != revisions[0] {
		return "", 0, MediaSlot{}, ErrInvalid
	}
	position, err := strconv.Atoi(r.PathValue("position"))
	slot := MediaSlot{Section: r.PathValue("section"), Position: position}
	if err != nil || strconv.Itoa(position) != r.PathValue("position") || !slot.valid() {
		return "", 0, MediaSlot{}, ErrInvalid
	}
	return ops[0], rev, slot, nil
}

func (h *characterMediaHTTP) mutate(w http.ResponseWriter, r *http.Request) {
	owner, id, ok := mediaRequestScope(w, r)
	if !ok {
		return
	}
	op, rev, slot, err := mediaMutationHeaders(r)
	if err != nil {
		apiFailure(w, err)
		return
	}
	if err := h.store.CheckOwner(r.Context(), owner, id); err != nil {
		apiFailure(w, err)
		return
	}
	var v MediaMutation
	if r.Method == http.MethodPut {
		types := r.Header.Values("Content-Type")
		if len(types) != 1 || (types[0] != "image/png" && types[0] != "image/jpeg" && types[0] != "application/octet-stream") {
			apiError(w, 415, "unsupported_media_type", "")
			return
		}
		if r.ContentLength > media.MaxImageBytes {
			apiError(w, 413, "body_too_large", "")
			return
		}
		// Cap concurrent body reads and decodes, not just decoded pixel size.
		select {
		case h.uploads <- struct{}{}:
			defer func() { <-h.uploads }()
		default:
			apiError(w, 503, "service_unavailable", "")
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, media.MaxImageBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				apiError(w, 413, "body_too_large", "")
			} else {
				apiFailure(w, ErrInvalid)
			}
			return
		}
		v, err = h.store.Put(r.Context(), owner, id, op, rev, slot, data)
		if err != nil {
			apiFailure(w, err)
			return
		}
	} else {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1))
		if err != nil || len(data) != 0 {
			apiFailure(w, ErrInvalid)
			return
		}
		v, err = h.store.Delete(r.Context(), owner, id, op, rev, slot)
		if err != nil {
			apiFailure(w, err)
			return
		}
	}
	authJSON(w, v)
}
