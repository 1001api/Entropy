package dashboard

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"

	"entropy/internal/config"
)

func registerEditor(mux *http.ServeMux, path string) {
	var saveMu sync.Mutex
	handle := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var doc config.EditorDocument
		var err error
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			doc, err = config.ReadEditor(path)
		} else {
			var request struct {
				Version string        `json:"version"`
				Changes []config.Edit `json:"changes"`
			}
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF || request.Version == "" {
				http.Error(w, "Invalid configuration request", http.StatusBadRequest)
				return
			}
			save := r.Method == http.MethodPut
			if save {
				// Serialize the version check and file replacement across browser tabs.
				saveMu.Lock()
			}
			doc, err = config.UpdateEditor(path, request.Version, request.Changes, save)
			if save {
				saveMu.Unlock()
			}
		}
		if errors.Is(err, config.ErrEditorConflict) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(doc)
	}
	mux.HandleFunc("GET /api/config", handle)
	mux.HandleFunc("POST /api/config/validate", handle)
	mux.HandleFunc("PUT /api/config", handle)
}
