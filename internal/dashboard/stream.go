package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Share one overview snapshot per second across viewers, never holding the lock during network writes.
func (d *dashboard) streamSnapshot(ctx context.Context) (json.RawMessage, time.Time, error) {
	d.streamMu.Lock()
	defer d.streamMu.Unlock()
	now := time.Now()
	if now.Before(d.refreshAt) {
		return d.latest, d.refreshAt, nil
	}
	data, err := d.getOverview(ctx)
	if err == nil {
		d.latest = data
		d.refreshAt = now.Add(time.Second)
	}
	return data, d.refreshAt, err
}

func (d *dashboard) stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	ctl := http.NewResponseController(w)
	for {
		data, next, err := d.streamSnapshot(r.Context())
		if err != nil {
			return
		}
		ctl.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil || ctl.Flush() != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(time.Until(next)):
		}
	}
}
