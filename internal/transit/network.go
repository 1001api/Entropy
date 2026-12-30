package transit

import (
	"fmt"
	"iter"
	"net/http"
	"slices"
	"strings"
	"time"
)

var jakarta = time.FixedZone("WIB", 7*3600)

type route struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	From    string   `json:"from"`
	To      string   `json:"to"`
	Minutes int      `json:"duration_minutes"`
	Stops   []string `json:"stop_ids"`
}

func corridor(id, name string, minutes int, stops string) route {
	from, to, _ := strings.Cut(name, " – ")
	return route{id, name, from, to, minutes, strings.Fields(stops)}
}

// Selected interchange hubs, not a stop-by-stop navigation map.
var routes = []route{
	corridor("1", "Blok M – Kota", 55, "blok-m asean senayan semanggi dukuh-atas bundaran-hi monas harmoni kota"),
	corridor("9", "Pinang Ranti – Pluit", 78, "pinang-ranti cawang pancoran kuningan semanggi grogol pluit"),
	corridor("6", "Ragunan – Galunggung", 44, "ragunan tegal-mampang kuningan rasuna-said galunggung"),
	corridor("2", "Pulo Gadung – Monas", 68, "pulo-gadung pulomas senen gambir monas"),
	corridor("3", "Kalideres – Monas", 62, "kalideres rawa-buaya grogol harmoni monas"),
	corridor("13", "Ciledug – Tegal Mampang", 51, "ciledug puri-beta swadarma kebayoran asean tendean tegal-mampang"),
	corridor("4", "Pulo Gadung – Galunggung", 50, "pulo-gadung pemuda matraman manggarai galunggung"),
	corridor("5", "Kampung Melayu – Ancol", 48, "kampung-melayu matraman senen budi-utomo ancol"),
	corridor("7", "Kampung Melayu – Kampung Rambutan", 43, "kampung-melayu cawang pgc pasar-rebo kampung-rambutan"),
	corridor("8", "Lebak Bulus – Pasar Baru", 74, "lebak-bulus pondok-indah kebayoran grogol harmoni pasar-baru"),
	corridor("10", "Tanjung Priok – PGC", 61, "tanjung-priok sunter pemuda cawang pgc"),
	corridor("11", "Pulo Gebang – Kampung Melayu", 45, "pulo-gebang walikota-jakarta-timur jatinegara kampung-melayu"),
	corridor("12", "Pluit – Tanjung Priok", 56, "pluit kota ancol sunter tanjung-priok"),
	corridor("14", "Jakarta International Stadium – Senen", 39, "jis sunter kemayoran senen"),
	corridor("13B", "Puri Beta – Pancoran", 55, "puri-beta swadarma kebayoran asean tendean pancoran"),
}

func find(id string) (route, bool) {
	for _, v := range routes {
		if v.ID == id {
			return v, true
		}
	}
	return route{}, false
}

func serving(stop string) []string {
	var ids []string
	for _, v := range routes {
		if slices.Contains(v.Stops, stop) {
			ids = append(ids, v.ID)
		}
	}
	return ids
}

func peak(t time.Time) bool {
	h := t.Hour()
	return t.Weekday() != time.Sunday && t.Weekday() != time.Saturday && (h >= 7 && h < 9 || h >= 17 && h < 20)
}

func overnight(t time.Time) bool { return t.Hour() < 5 || t.Hour() >= 22 }

// Service is determined at departure. A zero interval means no new trips.
func (v route) service(t time.Time) (route, int) {
	if overnight(t) {
		switch v.ID {
		case "13B":
			return v, 0
		case "13":
			v.From, v.Name = "Puri Beta", "Puri Beta – Tegal Mampang"
			v.Stops = v.Stops[1:]
			v.Minutes = 43
		case "1":
			return v, 15
		}
	}
	return v, headway(t)
}

func headway(t time.Time) int {
	switch {
	case overnight(t):
		return 20
	case peak(t):
		return 5
	case t.Weekday() == time.Sunday || t.Weekday() == time.Saturday:
		return 12
	default:
		return 10
	}
}

func disrupted(v route, t time.Time) bool {
	return routes[t.Hour()%len(routes)].ID == v.ID && t.Minute() < 15
}

type trip struct {
	Route, Direction, Destination, Crowding string
	Delay                                   int
	start                                   time.Time
	duration                                time.Duration
	stops                                   []string
}

func (b trip) id() string {
	return fmt.Sprintf("TJ-%s-%s-%d", b.Route, b.Direction[:1], b.start.Unix()/60)
}

func (b trip) at(i int) time.Time {
	return b.start.Add(b.duration * time.Duration(i) / time.Duration(len(b.stops)-1))
}

// Derive the same bus runs for the map, stop boards and journey planner.
// Once a bus leaves, changes to headway or traffic cannot move it backwards.
func runs(v route, now time.Time) iter.Seq[trip] {
	return func(yield func(trip) bool) {
		inbound := slices.Clone(v.Stops)
		slices.Reverse(inbound)
		for start := now.Truncate(time.Hour).Add(-2 * time.Hour); !start.After(now.Add(time.Hour)); {
			line, interval := v.service(start)
			if interval == 0 {
				start = start.Truncate(time.Hour).Add(time.Hour)
				continue
			}
			for _, direction := range []string{"outbound", "inbound"} {
				stops := line.Stops
				if direction == "inbound" {
					stops = inbound[:len(stops)]
				}
				delay, load := 0, "seats"
				if peak(start) {
					delay, load = 6, "standing"
				}
				if disrupted(v, start) {
					delay += 12
					load = "crowded"
				}
				b := trip{v.ID, direction, stops[len(stops)-1], load, delay, start, time.Duration(line.Minutes+delay) * time.Minute, stops}
				if b.at(len(stops)-1).After(now) && !yield(b) {
					return
				}
			}
			start = start.Add(time.Duration(interval) * time.Minute)
		}
	}
}

func minutes(d time.Duration) int { return int((d + time.Minute - 1) / time.Minute) }

type arrival struct {
	Route       string    `json:"route_id"`
	Stop        string    `json:"stop"`
	Vehicle     string    `json:"vehicle_id"`
	Destination string    `json:"destination"`
	Minutes     int       `json:"minutes"`
	At          time.Time `json:"at"`
	Crowding    string    `json:"crowding"`
}

func arrivals(stop string, now time.Time) []arrival {
	var list []arrival
	for _, v := range routes {
		if !slices.Contains(v.Stops, stop) {
			continue
		}
		for b := range runs(v, now) {
			i := slices.Index(b.stops, stop)
			if i < 0 {
				continue
			}
			at := b.at(i)
			if i == len(b.stops)-1 || at.Before(now) || at.After(now.Add(time.Hour)) {
				continue
			}
			list = append(list, arrival{v.ID, stop, b.id(), b.Destination, minutes(at.Sub(now)), at, b.Crowding})
		}
	}
	slices.SortStableFunc(list, func(a, b arrival) int { return a.At.Compare(b.At) })
	return list
}

type leg struct {
	Vehicle   string    `json:"vehicle_id"`
	Route     string    `json:"route_id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Departure time.Time `json:"departure"`
	Arrival   time.Time `json:"arrival"`
}

// Keep the earliest arrival per hub, allowing five minutes to change buses.
func plan(from, to string, now time.Time) []leg {
	best := map[string][]leg{from: nil}
	queue := []string{from}
	for len(queue) > 0 {
		stop := queue[0]
		queue = queue[1:]
		path := best[stop]
		ready := now
		if len(path) > 0 {
			ready = path[len(path)-1].Arrival.Add(5 * time.Minute)
		}
		if end := best[to]; len(end) > 0 && !ready.Before(end[len(end)-1].Arrival) {
			continue
		}
		for _, v := range routes {
			if !slices.Contains(v.Stops, stop) {
				continue
			}
			for b := range runs(v, ready) {
				j := slices.Index(b.stops, stop)
				if j < 0 {
					continue
				}
				dep := b.at(j)
				if dep.Before(ready) {
					continue
				}
				for k := j + 1; k < len(b.stops); k++ {
					next := b.stops[k]
					old := best[next]
					at := b.at(k)
					if next == from || len(old) > 0 && !at.Before(old[len(old)-1].Arrival) {
						continue
					}
					best[next] = append(slices.Clip(path), leg{b.id(), v.ID, stop, next, dep, at})
					if next != to && !slices.Contains(queue, next) {
						queue = append(queue, next)
					}
				}
			}
		}
	}
	return best[to]
}

// Network exposes only public service data from the same timetable as the API.
func Network() []map[string]any {
	return network(time.Now().In(jakarta))
}

func network(now time.Time) []map[string]any {
	var lines []map[string]any
	for _, v := range routes {
		line, interval := v.service(now)
		var buses []float64
		for b := range runs(v, now) {
			if b.start.After(now) {
				continue
			}
			p := float64(now.Sub(b.start)) / float64(b.duration)
			if b.Direction == "inbound" {
				p = 1 - p
			}
			// Keep the full line while a daytime bus is still serving Ciledug.
			if len(b.stops) > len(line.Stops) {
				line = v
			}
			buses = append(buses, (1-p)*float64(len(b.stops)-1))
		}
		if len(buses) == 0 {
			continue
		}
		for i, remaining := range buses {
			buses[i] = 1 - remaining/float64(len(line.Stops)-1)
		}
		if interval == 0 {
			line.Name += " (last trips)"
		}
		lines = append(lines, object{"id": v.ID, "name": line.Name, "stops": line.Stops, "buses": buses, "alert": disrupted(v, now)})
	}
	return lines
}

// PublicPath substitutes only known corridor and station identifiers.
func PublicPath(r *http.Request) string {
	_, path, _ := strings.Cut(r.Pattern, " ")
	if v, ok := find(r.PathValue("id")); ok {
		path = strings.Replace(path, "{id}", v.ID, 1)
	}
	if stop := r.PathValue("stop"); stop != "" && len(serving(stop)) > 0 {
		path = strings.Replace(path, "{stop}", stop, 1)
	}
	return path
}
