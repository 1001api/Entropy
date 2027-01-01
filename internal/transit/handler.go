package transit

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"slices"
	"time"
)

type object = map[string]any

func send(w http.ResponseWriter, status int, data any) {
	if observer, ok := w.(interface{ PublicResponse(map[string]any) }); ok {
		// Never expose auth payloads, account data or arbitrary response fields.
		fields, _ := data.(object)
		summary := object{}
		for _, key := range []string{"code", "status", "wait_minutes", "active_buses", "headway_minutes", "fare_idr", "duration_minutes", "transfers", "from", "to", "boarding_route", "rating"} {
			if value, ok := fields[key]; ok {
				summary[key] = value
			}
		}
		if t, ok := fields["ticket"].(*ticket); ok && t != nil {
			summary["from"], summary["to"], summary["fare_idr"] = t.From, t.To, t.Fare
		}
		observer.PublicResponse(summary)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func failure(w http.ResponseWriter, status int, code string) { send(w, status, object{"code": code}) }

type trafficKey struct{}

func WithTraffic(r *http.Request, t Traffic) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), trafficKey{}, t))
}

var regular Traffic = func(time.Time) Conditions { return Conditions{} }

func trafficFor(r *http.Request) Traffic {
	if traffic, ok := r.Context().Value(trafficKey{}).(Traffic); ok {
		return traffic
	}
	return regular
}

type rideTimeKey struct{}

// WithRideTime lets the bundled demo price tickets on the rider's simulated date.
func WithRideTime(r *http.Request, at time.Time) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), rideTimeKey{}, at))
}

func fare(r *http.Request, now time.Time) int {
	day := now
	if at, ok := r.Context().Value(rideTimeKey{}).(time.Time); ok {
		day = at.In(jakarta)
	}
	if day.Month() == time.June && day.Day() == 22 {
		return 1
	}
	if now.Hour() >= 5 && now.Hour() < 7 {
		return 2000
	}
	return 3500
}

func Handler(dir string) http.Handler {
	return handler(dir, func() time.Time { return time.Now().In(jakarta) })
}

func handler(dir string, clock func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { send(w, 200, object{"status": "ok"}) })
	mux.HandleFunc("GET /maintenance", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!doctype html><html lang="en"><title>TransJakarta maintenance</title><h1>Under maintenance</h1><p>Please try again later.</p></html>`))
	})
	mux.HandleFunc("GET /routes", func(w http.ResponseWriter, r *http.Request) {
		now := clock()
		out := []object{}
		for _, v := range routes {
			v, interval := trafficFor(r)(now).service(v, now)
			if interval == 0 {
				continue
			}
			out = append(out, object{
				"id": v.ID, "name": v.Name, "from": v.From, "to": v.To,
				"stops": len(v.Stops), "duration_minutes": v.Minutes,
				"sample_stop": v.Stops[0], "headway_minutes": interval,
			})
		}
		send(w, 200, object{"routes": out})
	})
	mux.HandleFunc("GET /routes/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := find(r.PathValue("id"))
		if !ok {
			failure(w, 404, "UNKNOWN_ROUTE")
			return
		}
		now := clock()
		v, interval := trafficFor(r)(now).service(v, now)
		if interval == 0 {
			failure(w, 422, "ROUTE_CLOSED")
			return
		}
		stops := slices.Clone(v.Stops)
		if now.Hour() >= 15 {
			slices.Reverse(stops)
		}
		destinations := slices.Clone(stops[1:])
		for _, hub := range []string{"monas", "kota", "senen", "kuningan"} {
			if !slices.Contains(stops, hub) {
				destinations = append(destinations, hub)
			}
		}
		send(w, 200, struct {
			route
			Origin       string   `json:"origin"`
			Destinations []string `json:"destinations"`
		}{v, stops[0], destinations})
	})
	mux.HandleFunc("GET /routes/{id}/vehicles", func(w http.ResponseWriter, r *http.Request) {
		v, ok := find(r.PathValue("id"))
		if !ok {
			failure(w, 404, "UNKNOWN_ROUTE")
			return
		}
		now := clock()
		if disrupted(v, now) && now.Minute() == 0 {
			w.Header().Set("Retry-After", "60")
			failure(w, 503, "TRACKING_OFFLINE")
			return
		}
		vehicles := []object{}
		traffic := trafficFor(r)
		for b := range traffic.runs(v, now) {
			if b.start.After(now) {
				continue
			}
			i := 1
			for i < len(b.stops) && (!b.at(i).After(now) || traffic(b.at(i)).closed(b.stops[i])) {
				i++
			}
			if i == len(b.stops) {
				continue
			}
			vehicles = append(vehicles, object{
				"id": b.id(), "route_id": b.Route, "direction": b.Direction, "destination": b.Destination,
				"progress":  float64(now.Sub(b.start)) / float64(b.duration),
				"next_stop": b.stops[i], "next_arrival_minutes": minutes(b.at(i).Sub(now)),
				"crowding": b.Crowding, "delay_minutes": b.Delay,
			})
		}
		send(w, 200, object{"route_id": v.ID, "active_buses": len(vehicles), "vehicles": vehicles})
	})
	mux.HandleFunc("GET /stops/{stop}", func(w http.ResponseWriter, r *http.Request) {
		stop := r.PathValue("stop")
		ids := serving(stop)
		if len(ids) == 0 {
			failure(w, 404, "UNKNOWN_STOP")
			return
		}
		now := clock()
		ids = slices.DeleteFunc(ids, func(id string) bool {
			v, _ := find(id)
			line, interval := trafficFor(r)(now).service(v, now)
			return interval == 0 || !slices.Contains(line.Stops, stop)
		})
		send(w, 200, object{"id": stop, "routes": ids, "interchange": len(ids) > 1})
	})
	mux.HandleFunc("GET /stops/{stop}/arrivals", func(w http.ResponseWriter, r *http.Request) {
		stop := r.PathValue("stop")
		list := trafficFor(r).arrivals(stop, clock())
		if len(list) == 0 && len(serving(stop)) > 0 {
			send(w, 200, object{"stop": stop, "arrivals": []arrival{}})
			return
		}
		if len(list) == 0 {
			failure(w, 404, "UNKNOWN_STOP")
			return
		}
		send(w, 200, object{"stop": stop, "arrivals": list[:min(len(list), 12)], "wait_minutes": list[0].Minutes})
	})
	mux.HandleFunc("GET /plan", func(w http.ResponseWriter, r *http.Request) {
		from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
		if from == to || len(serving(from)) == 0 || len(serving(to)) == 0 {
			failure(w, 400, "INVALID_STOPS")
			return
		}
		now := clock()
		legs := trafficFor(r).plan(from, to, now)
		if len(legs) == 0 {
			failure(w, 422, "NO_CONNECTION")
			return
		}
		send(w, 200, object{
			"from": from, "to": to, "legs": legs, "boarding_route": legs[0].Route,
			"transfers": len(legs) - 1, "duration_minutes": minutes(legs[len(legs)-1].Arrival.Sub(now)),
			"fare_idr": fare(r, now),
		})
	})
	mux.HandleFunc("GET /service", func(w http.ResponseWriter, r *http.Request) {
		now := clock()
		status := "normal"
		if peak(now) {
			status = "busy"
		} else if overnight(now) {
			status = "overnight"
		}
		conditions := trafficFor(r)(now)
		alerts := []object{}
		for _, v := range routes {
			if delay, reason := conditions.impact(v); delay > 0 {
				status = "disrupted"
				if disrupted(v, now) {
					delay += 12
				}
				alerts = append(alerts, object{"route_id": v.ID, "delay_minutes": delay, "message": reason})
			} else if disrupted(v, now) {
				alerts = append(alerts, object{"route_id": v.ID, "delay_minutes": 12, "message": "Roadworks slowing departures", "until": now.Truncate(time.Hour).Add(15 * time.Minute)})
			}
		}
		send(w, 200, object{"status": status, "updated_at": now, "headway_minutes": conditions.interval(headway(now)), "fare_idr": fare(r, now), "alerts": alerts})
	})
	a := &accounts{dir: dir, clock: clock}
	for _, pattern := range []string{
		"POST /register", "POST /login", "POST /refresh", "GET /me",
		"PUT /me/favorite/{id}", "DELETE /me/favorite", "POST /me/topups",
		"POST /me/tickets", "GET /me/tickets", "POST /me/feedback",
	} {
		mux.Handle(pattern, a)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			delay := 15 + rand.IntN(40)
			now := clock()
			if r.URL.Path != "/maintenance" && trafficFor(r)(now).Maintenance {
				_, r.Pattern = mux.Handler(r)
				w.Header().Set("Cache-Control", "no-store")
				http.Redirect(w, r, "/maintenance", http.StatusSeeOther)
				return
			}
			if peak(now) {
				delay += rand.IntN(120)
			}
			select {
			case <-r.Context().Done():
				return
			case <-time.After(time.Duration(delay) * time.Millisecond):
			}
		}
		mux.ServeHTTP(w, r)
	})
}
