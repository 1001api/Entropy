package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type route struct {
	ID, Name, From, To string
	Stops, Buses       int
	Minutes            int
}

var routes = []route{
	{"1", "Blok M – Kota", "Blok M", "Kota", 18, 24, 55},
	{"2", "Pulo Gadung – Monas", "Pulo Gadung", "Monas", 22, 18, 68},
	{"3", "Kalideres – Monas", "Kalideres", "Monas", 20, 16, 62},
	{"6", "Ragunan – Galunggung", "Ragunan", "Galunggung", 15, 12, 44},
	{"9", "Pinang Ranti – Pluit", "Pinang Ranti", "Pluit", 28, 20, 78},
	{"13", "Ciledug – Tendean", "Ciledug", "Tendean", 17, 10, 51},
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /routes", func(w http.ResponseWriter, _ *http.Request) {
		out := make([]map[string]any, 0, len(routes))
		for _, v := range routes {
			out = append(out, map[string]any{"id": v.ID, "name": v.Name, "from": v.From, "to": v.To, "stops": v.Stops, "buses": v.Buses, "duration_minutes": v.Minutes, "next_arrival_minutes": (int(time.Now().Unix()/60)+len(v.ID)*3)%12 + 1, "sample_stop": strings.ToLower(strings.ReplaceAll(v.From, " ", "-"))})
		}
		json.NewEncoder(w).Encode(map[string]any{"routes": out})
	})
	mux.HandleFunc("GET /routes/{id}", func(w http.ResponseWriter, r *http.Request) {
		for _, v := range routes {
			if v.ID == r.PathValue("id") {
				json.NewEncoder(w).Encode(v)
				return
			}
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("GET /routes/{id}/vehicles", func(w http.ResponseWriter, r *http.Request) {
		v, ok := find(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		now := time.Now().In(time.FixedZone("WIB", 7*3600))
		minute := now.Unix() / 60
		buses := v.Buses
		if now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
			buses = buses * 3 / 4
		}
		vehicles := make([]map[string]any, buses)
		for i := range vehicles {
			progress := float64((minute*2+int64(i*v.Minutes/buses))%int64(v.Minutes)) / float64(v.Minutes)
			vehicles[i] = map[string]any{"id": fmt.Sprintf("TJ-%s-%02d", v.ID, i+1), "route_id": v.ID, "progress": progress, "direction": []string{"outbound", "inbound"}[i%2], "next_arrival_minutes": (i*3+int(minute%7)+2)%15 + 1}
		}
		json.NewEncoder(w).Encode(map[string]any{"route_id": v.ID, "active_buses": buses, "vehicles": vehicles})
	})
	mux.HandleFunc("GET /stops/{stop}/arrivals", func(w http.ResponseWriter, r *http.Request) {
		stop := r.PathValue("stop")
		result := []map[string]any{}
		for _, v := range routes {
			for i := 1; i <= 3; i++ {
				result = append(result, map[string]any{"route_id": v.ID, "stop": stop, "vehicle_id": fmt.Sprintf("TJ-%s-%02d", v.ID, i), "minutes": (i*4+int(time.Now().Unix()/60)%8)%18 + 1})
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"stop": stop, "arrivals": result})
	})
	mux.HandleFunc("GET /service", func(w http.ResponseWriter, _ *http.Request) {
		now := time.Now().In(time.FixedZone("WIB", 7*3600))
		level := "normal"
		if now.Weekday() >= time.Monday && now.Weekday() <= time.Friday && (now.Hour() >= 7 && now.Hour() < 9 || now.Hour() >= 17 && now.Hour() < 20) {
			level = "busy"
		}
		json.NewEncoder(w).Encode(map[string]any{"status": level, "updated_at": now.Format(time.RFC3339), "alerts": []any{}})
	})
	port := 18080
	if p, e := strconv.Atoi(os.Getenv("PORT")); e == nil && p > 0 && p < 65536 {
		port = p
	}
	fmt.Printf("TransJakarta example API on http://127.0.0.1:%d\n", port)
	if err := http.ListenAndServe("127.0.0.1:"+strconv.Itoa(port), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
	})); err != nil {
		panic(err)
	}
}

func find(id string) (route, bool) {
	for _, v := range routes {
		if v.ID == id {
			return v, true
		}
	}
	return route{}, false
}
