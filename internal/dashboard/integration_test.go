package dashboard

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/store"
)

func TestStream(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.OpenLocal(t.TempDir(), "stream", true, false)
	check(err)
	defer db.Close()
	var u *store.LocalUser
	_, err = db.Prepare(ctx, &config.Config{Size: 1, Scale: 1, Zone: time.UTC}, store.World{}, func(visitor *store.LocalUser, _ *store.Intent) { u = visitor })
	check(err)
	u.User.Token = "canary"
	u.User.Active = true
	h := LocalHandler(db, "")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/users/2", nil))
	if w.Code != 404 {
		t.Fatalf("missing visitor returned %d", w.Code)
	}
	// A stalled viewer must not hold up checkpoints or other viewers.
	stalled := &blockedWriter{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(stalled, httptest.NewRequestWithContext(ctx, "GET", "/api/events/stream", nil))
	}()
	select {
	case <-stalled.writing:
	case <-ctx.Done():
		t.Fatal("stream did not start")
	}
	func() {
		defer close(stalled.resume)
		u.Generation++
		check(db.Save(store.LocalResult{User: u, Event: metrics.Event{UserID: 1, Generation: 1, Action: "wake", Wall: time.Now()}}))
	}()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("stream did not disconnect")
	}
	server := httptest.NewServer(h)
	defer server.Close()
	client := server.Client()
	client.Timeout = 3 * time.Second
	for i := range 2 {
		resp, err := client.Get(server.URL + "/api/events/stream")
		check(err)
		t.Cleanup(func() { resp.Body.Close() })
		reader := bufio.NewReader(resp.Body)
		line, err := reader.ReadString('\n')
		check(err)
		if !strings.HasPrefix(line, "data: ") || !json.Valid([]byte(line[6:])) || strings.Contains(line, "canary") {
			t.Fatal("invalid stream")
		}
		if i == 0 {
			_, err = reader.ReadString('\n') // SSE separator
			check(err)
			next, err := reader.ReadString('\n')
			check(err)
			if next == line || !strings.Contains(next, `"active_visitors":1`) {
				t.Fatal("expected a fresh snapshot with the saved visit")
			}
		}
		resp.Body.Close()
	}
}

type blockedWriter struct {
	*httptest.ResponseRecorder
	writing, resume chan struct{}
}

func (b *blockedWriter) Write(p []byte) (int, error) {
	close(b.writing)
	<-b.resume
	return 0, context.Canceled
}
