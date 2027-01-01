package transit

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Synthetic accounts only. Serialize each read-modify-rename so concurrent taps
// cannot spend the same balance or overwrite a newer ticket.
type accounts struct {
	dir   string
	clock func() time.Time
	locks [32]sync.Mutex
}

type account struct {
	Secret, Access, Refresh [32]byte
	Expires                 time.Time
	Balance                 int
	Favorite                string
	Tickets                 []ticket
	Receipts                []receipt
}

type ticket struct {
	ID       string    `json:"id"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Duration int       `json:"duration_minutes"`
	Fare     int       `json:"fare_idr"`
	Issued   time.Time `json:"issued_at"`
	Rating   int       `json:"rating,omitempty"`
}

type receipt struct {
	Key, Path string
	Input     purchase
	Balance   int
	Ticket    *ticket
}

type purchase struct {
	From, To string
	Amount   int
}

func (p receipt) response() object {
	return object{"balance": p.Balance, "ticket": p.Ticket, "amount": p.Input.Amount}
}

func save(path string, a *account) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".rider-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(a)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil || d.Decode(new(any)) != io.EOF {
		failure(w, 400, "INVALID_BODY")
		return false
	}
	return true
}

func (a *accounts) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var id, secret string
	password := r.URL.Path == "/register" || r.URL.Path == "/login"
	if password {
		var body struct{ Email, Password string }
		if !decode(w, r, &body) {
			return
		}
		if !strings.HasSuffix(body.Email, "@example.invalid") || len(body.Password) < 24 {
			failure(w, 400, "SYNTHETIC_CREDENTIALS_REQUIRED")
			return
		}
		id = fmt.Sprintf("%x", sha256.Sum256([]byte(body.Email)))
		secret = body.Password
	} else {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		id, secret, _ = strings.Cut(token, ".")
		if !ok || len(id) != 64 || secret == "" {
			failure(w, 401, "SIGN_IN")
			return
		}
		if _, err := hex.DecodeString(id); err != nil {
			failure(w, 401, "SIGN_IN")
			return
		}
	}
	path := filepath.Join(a.dir, id+".json")
	digest := sha256.Sum256([]byte(secret))
	// The same account always uses the same lock, even after token rotation.
	lock := &a.locks[id[0]%byte(len(a.locks))]
	lock.Lock()
	defer lock.Unlock()
	now := a.clock()
	data, err := os.ReadFile(path)
	var rider account
	switch {
	case errors.Is(err, os.ErrNotExist):
		if r.URL.Path != "/register" {
			failure(w, 401, "SIGN_IN")
			return
		}
		rider = account{Secret: digest, Balance: 5000, Tickets: []ticket{}}
	case err != nil || json.Unmarshal(data, &rider) != nil:
		failure(w, 500, "ACCOUNT_UNAVAILABLE")
		return
	}
	expected := rider.Access
	if password {
		expected = rider.Secret
	} else if r.URL.Path == "/refresh" {
		expected = rider.Refresh
	} else if !now.Before(rider.Expires) {
		failure(w, 401, "EXPIRED")
		return
	}
	if subtle.ConstantTimeCompare(digest[:], expected[:]) != 1 {
		failure(w, 401, "SIGN_IN")
		return
	}
	status := 200
	var out object
	switch r.Pattern {
	case "POST /register", "POST /login", "POST /refresh":
		access, refresh := rand.Text(), rand.Text()
		rider.Access = sha256.Sum256([]byte(access))
		rider.Refresh = sha256.Sum256([]byte(refresh))
		rider.Expires = now.Add(15 * time.Minute)
		out = object{"access_token": id + "." + access, "refresh_token": id + "." + refresh, "expires_in": 900}
	case "GET /me":
		send(w, 200, object{"balance": rider.Balance, "favorite": rider.Favorite, "trips": len(rider.Tickets)})
		return
	case "GET /me/tickets":
		send(w, 200, object{"tickets": rider.Tickets})
		return
	case "PUT /me/favorite/{id}":
		v, ok := find(r.PathValue("id"))
		if !ok {
			failure(w, 404, "UNKNOWN_ROUTE")
			return
		}
		rider.Favorite = v.ID
		out = object{"route_id": v.ID}
	case "DELETE /me/favorite":
		rider.Favorite = ""
		out = object{"removed": true}
	case "POST /me/feedback":
		var feedback struct {
			ID     string
			Rating int
		}
		if !decode(w, r, &feedback) {
			return
		}
		i := slices.IndexFunc(rider.Tickets, func(t ticket) bool { return t.ID == feedback.ID })
		if i < 0 || feedback.Rating < 1 || feedback.Rating > 5 {
			failure(w, 422, "INVALID_RATING")
			return
		}
		rider.Tickets[i].Rating = feedback.Rating
		out = object{"rating": feedback.Rating}
	case "POST /me/topups", "POST /me/tickets":
		out = rider.purchase(w, r, now)
		if out == nil {
			return
		}
		status = 201
	default:
		failure(w, 404, "NOT_FOUND")
		return
	}
	if err := save(path, &rider); err != nil {
		failure(w, 500, "ACCOUNT_UNAVAILABLE")
		return
	}
	send(w, status, out)
}

func (rider *account) purchase(w http.ResponseWriter, r *http.Request, now time.Time) object {
	p := receipt{Path: r.URL.Path, Key: r.Header.Get("Idempotency-Key")}
	if !decode(w, r, &p.Input) {
		return nil
	}
	if p.Key == "" || len(p.Key) > 128 {
		failure(w, 400, "KEY_REQUIRED")
		return nil
	}
	for _, old := range rider.Receipts {
		if old.Key != p.Key {
			continue
		}
		if old.Input != p.Input || old.Path != p.Path {
			failure(w, 409, "KEY_REUSED")
			return nil
		}
		send(w, 201, old.response())
		return nil
	}
	if p.Path == "/me/topups" {
		if p.Input.Amount != 20000 || p.Input.From != "" || p.Input.To != "" || rider.Balance > 80000 {
			failure(w, 422, "INVALID_TOPUP")
			return nil
		}
		rider.Balance += p.Input.Amount
	} else {
		from, to := p.Input.From, p.Input.To
		if from == to || len(serving(from)) == 0 || len(serving(to)) == 0 || p.Input.Amount != 0 {
			failure(w, 422, "INVALID_STOPS")
			return nil
		}
		price := fare(r, now)
		if rider.Balance < price {
			send(w, 422, object{"code": "LOW_BALANCE", "balance": rider.Balance})
			return nil
		}
		legs := trafficFor(r).plan(from, to, now)
		if len(legs) == 0 {
			failure(w, 422, "NO_CONNECTION")
			return nil
		}
		rider.Balance -= price
		t := ticket{ID: rand.Text(), From: from, To: to, Fare: price, Issued: now, Duration: minutes(legs[len(legs)-1].Arrival.Sub(now))}
		rider.Tickets = append([]ticket{t}, rider.Tickets[:min(len(rider.Tickets), 9)]...)
		p.Ticket = &t
	}
	p.Balance = rider.Balance
	// shortcut: retain 16 receipts per rider, use a durable ledger for longer replay windows.
	rider.Receipts = append([]receipt{p}, rider.Receipts[:min(len(rider.Receipts), 15)]...)
	return p.response()
}
