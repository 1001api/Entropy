package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigEditor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom.yaml")
	original, err := os.ReadFile("../../cmd/entropy/starter.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	h := LocalHandler(nil, path)
	request := func(method, route, body string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, route, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, route, w.Code, status, w.Body)
		}
		return w.Body.String()
	}
	var doc struct {
		Version string
		YAML    string
	}
	if err := json.Unmarshal([]byte(request("GET", "/api/config", "", 200)), &doc); err != nil || doc.YAML != string(original) || doc.Version == "" {
		t.Fatalf("unexpected editor response: %+v, %v", doc, err)
	}
	edit := fmt.Sprintf(`{"version":%q,"changes":[{"path":["population","size"],"value":12}]}`, doc.Version)
	request("PUT", "/api/config", edit+"{}", 400)
	request("PUT", "/api/config", strings.Replace(edit, ":12", ":0", 1), 422)
	preview := request("POST", "/api/config/validate", edit, 200)
	if !strings.Contains(preview, "size: 12") {
		t.Fatal(preview)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != string(original) {
		t.Fatal("preview or invalid edit changed the file", err)
	}
	request("PUT", "/api/config", edit, 200)
	request("PUT", "/api/config", edit, 409)
	if b, err := os.ReadFile(path); err != nil || !strings.Contains(string(b), "size: 12") {
		t.Fatal("change not persisted", err)
	}
}
