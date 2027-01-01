package dashboard

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"
	"sync"
	"time"

	"entropy/internal/store"
	"github.com/cockroachdb/pebble/v2"
)

//go:embed web/dist
var frontend embed.FS

type dashboard struct {
	local     *store.Local
	reportMu  sync.Mutex
	reports   map[int]cachedReport
	streamMu  sync.Mutex
	latest    json.RawMessage
	refreshAt time.Time
}

func LocalHandler(local *store.Local, configPath string) http.Handler {
	d := &dashboard{local: local}
	mux := http.NewServeMux()
	if configPath != "" {
		registerEditor(mux, configPath)
	}
	assets, err := fs.Sub(frontend, "web/dist")
	if err != nil {
		panic(err)
	}
	files := http.FileServerFS(assets)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
	mux.Handle("GET /assets/{file}", files)
	mux.HandleFunc("GET /api/events/stream", d.stream)
	mux.HandleFunc("GET /api/schedule", d.schedule)
	mux.HandleFunc("GET /api/behavior", func(w http.ResponseWriter, r *http.Request) {
		if !validWindow(r) {
			http.Error(w, "invalid minutes", 400)
			return
		}
		data, err := d.behavior(r.Context(), r.URL.Query())
		respond(w, data, err)
	})
	mux.HandleFunc("GET /api/report", func(w http.ResponseWriter, r *http.Request) {
		minutes, _ := strconv.Atoi(r.URL.Query().Get("minutes"))
		if !validWindow(r) {
			http.Error(w, "invalid minutes", 400)
			return
		}
		q := r.URL.Query()
		if q.Has("end") {
			end, err := time.Parse(time.RFC3339Nano, q.Get("end"))
			if err != nil || end.After(time.Now()) || time.Since(end) > 6*time.Hour {
				http.Error(w, "invalid end", 400)
				return
			}
		}
		if q.Has("since") {
			since, err := time.Parse(time.RFC3339Nano, q.Get("since"))
			end := time.Now()
			if q.Has("end") {
				end, _ = time.Parse(time.RFC3339Nano, q.Get("end"))
			}
			if err != nil || since.After(end) {
				http.Error(w, "invalid since", 400)
				return
			}
		}
		if q.Has("bucket") {
			i, err := strconv.Atoi(q.Get("bucket"))
			if err != nil || i < 0 || i >= bucketCount {
				http.Error(w, "invalid bucket", 400)
				return
			}
		}
		data, err := d.report(r.Context(), minutes, r.URL.Query())
		respond(w, data, err)
	})
	for _, path := range []string{"overview", "users/{id}", "users", "blocked", "sessions", "users/{id}/events", "events", "errors", "features", "actions", "endpoints", "metrics", "health"} {
		mux.HandleFunc("GET /api/"+path, func(w http.ResponseWriter, r *http.Request) {
			grain := r.URL.Query().Get("grain")
			if path == "metrics" && grain != "" && grain != "day" && grain != "hour" && grain != "minute" {
				http.Error(w, "invalid grain", 400)
				return
			}
			var userID int64
			if id := r.PathValue("id"); id != "" {
				n, err := strconv.ParseInt(id, 10, 64)
				if err != nil {
					http.NotFound(w, r)
					return
				}
				userID = n
			}
			if path == "overview" {
				data, err := d.getOverview(r.Context())
				respond(w, data, err)
				return
			}
			if path == "users/{id}" {
				data, err := d.localUser(userID)
				respond(w, data, err)
				return
			}
			limit, err := number(r, "limit", 50, 100)
			offset, e := number(r, "offset", 0, 1<<31-1)
			if err != nil || e != nil || limit == 0 {
				http.Error(w, "invalid pagination", 400)
				return
			}
			if r.URL.Query().Has("minutes") && !validWindow(r) {
				http.Error(w, "invalid minutes", 400)
				return
			}
			data, err := d.localPage(r.Context(), path, userID, grain, limit, offset, r.URL.Query())
			respond(w, data, err)
		})
	}
	return mux
}

func number(r *http.Request, key string, fallback, max int) (int, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > max {
		return 0, errors.New("invalid number")
	}
	return n, nil
}

func respond(w http.ResponseWriter, data json.RawMessage, err error) {
	if errors.Is(err, pebble.ErrNotFound) {
		http.Error(w, "missing user", 404)
		return
	}
	if err != nil {
		http.Error(w, "snapshot unavailable", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func validWindow(r *http.Request) bool {
	switch r.URL.Query().Get("minutes") {
	case "1", "5", "15", "60", "360":
		return true
	}
	return false
}
