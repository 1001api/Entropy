package dashboard

import (
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadOnlyOverview(t *testing.T) {
	w := httptest.NewRecorder()
	LocalHandler(nil, "").ServeHTTP(w, httptest.NewRequest("POST", "/api/overview", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}

func TestInvalidQueries(t *testing.T) {
	h := LocalHandler(nil, "")
	for path, code := range map[string]int{"/": 200, "/api/metrics?grain=week": 400, "/api/users?offset=-1": 400, "/api/users?limit=101": 400, "/api/users/no": 404, "/api/users/0/events?limit=0": 400} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code {
			t.Errorf("%s got %d", path, w.Code)
		}
	}
}

func TestEmbeddedDashboard(t *testing.T) {
	h := LocalHandler(nil, "")
	index := httptest.NewRecorder()
	h.ServeHTTP(index, httptest.NewRequest("GET", "/", nil))
	if index.Header().Get("Cache-Control") != "no-cache" {
		t.Error("dashboard HTML must revalidate on reload")
	}
	for path, mime := range map[string]string{"/": "text/html", "/assets/main.css": "text/css", "/assets/main.js": "javascript"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Body.Len() == 0 || !strings.Contains(w.Header().Get("Content-Type"), mime) {
			t.Errorf("%s returned %d, %s", path, w.Code, w.Header().Get("Content-Type"))
		}
		if path != "/" {
			sum := sha256.Sum256(w.Body.Bytes())
			if !strings.Contains(index.Body.String(), fmt.Sprintf("%s?v=%x", path, sum[:8])) {
				t.Errorf("missing or stale asset version for %s", path)
			}
		}
	}
}
