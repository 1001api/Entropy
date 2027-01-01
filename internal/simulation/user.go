package simulation

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"maps"
	"math"
	mathrand "math/rand"
	randv2 "math/rand/v2"
	"net/http"
	"net/url"
	"sync"
	"time"

	"entropy/internal/config"
)

// Progress is the part of a visitor that can change during ordinary reads.
// Embedding keeps the persisted JSON flat, including zero values that clear old state.
type Progress struct {
	VisitStart           time.Time `json:",omitzero"`
	Sequence             *Sequence `json:",omitempty"`
	Draw                 int64
	Pending, Last        string
	Goal, Reason         string `json:",omitempty"`
	Fatigue, Frustration float64
	Habit, Satisfaction  float32            `json:",omitempty"`
	Churned              bool               `json:",omitempty"`
	Rewards              map[string]float64 `json:",omitempty"`
	LastStep             time.Time
	History              map[string]time.Time
	Registered           bool
	Token, Refresh       string
	Expires              time.Time
	Cookies              []*http.Cookie
}

type User struct {
	Progress
	ID, Seed          int64
	Vars              map[string]any
	Persona, Origin   string
	Active, Imported  bool
	WakeHour, BedHour int
	Blocked           map[string]bool
	IdempotencyKey    string `json:"-"`
}

func (u *User) UnmarshalJSON(b []byte) error {
	type state User
	return config.DecodeJSON(b, (*state)(u))
}

// WorldSeed reverses the identity mapping in NewUser, including for saved visitors.
func (u *User) WorldSeed() int64 { return u.Seed ^ u.ID }

var draws = sync.Pool{New: func() any { return mathrand.New(mathrand.NewSource(1)) }}

func (u *User) rng() *mathrand.Rand {
	u.Draw++
	r := draws.Get().(*mathrand.Rand)
	r.Seed(int64(randv2.NewPCG(uint64(u.Seed), uint64(u.Draw)).Uint64()))
	return r
}

func (u *User) uniform() float64 {
	r := u.rng()
	defer draws.Put(r)
	return r.Float64()
}

func (u *User) jitter(d time.Duration) time.Duration {
	r := u.rng()
	defer draws.Put(r)
	return time.Duration(r.Int63n(int64(d)))
}

func origin(c *config.Config) string {
	v, err := url.Parse(c.BaseURL)
	if err != nil {
		return ""
	}
	return v.Scheme + "://" + v.Host
}

func NewUser(c *config.Config, id, seed int64) (User, error) {
	if id < 1 {
		return User{}, errors.New("invalid user ordinal")
	}
	u := User{ID: id, Seed: seed ^ id, Origin: origin(c), Progress: Progress{History: map[string]time.Time{}}, Blocked: map[string]bool{}}
	r := u.rng()
	defer draws.Put(r)
	u.WakeHour = 6 + r.Intn(4)
	u.BedHour = 21 + r.Intn(3)
	traits := map[string]any{}
	for _, k := range []string{"curiosity", "patience", "impulsiveness", "engagement", "sociability", "consistency"} {
		// Invert the Beta(2,2) CDF 3x² − 2x³ with one draw to preserve the seeded identity stream.
		traits[k] = .5 + math.Sin(math.Asin(2*r.Float64()-1)/3)
	}
	var share float64
	for _, p := range c.Personas {
		share += p.Share
		if float64(id) <= share*float64(c.Size) {
			u.Persona = p.Name
			if len(p.Awake) == 2 {
				u.WakeHour, u.BedHour = p.Awake[0], p.Awake[1]
			}
			for k, v := range p.Traits {
				traits[k] = v
			}
			break
		}
	}
	identity := fake(c.Locale, r)
	identity["password"] = rand.Text()
	if id <= int64(len(c.Imported)) {
		maps.Copy(identity, c.Imported[id-1])
		u.Registered, u.Imported = true, true
	}
	identity["id"] = id
	u.Vars = map[string]any{"user": identity, "traits": traits, "memory": map[string]any{}, "session": map[string]any{}}
	return u, nil
}

func (u *User) trait(name string) float64 {
	raw := u.Vars["traits"].(map[string]any)[name]
	if n, ok := raw.(json.Number); ok {
		v, _ := n.Float64()
		return v
	}
	v, _ := raw.(float64)
	return v
}

func (u *User) learn(category string, success bool, rate float64) {
	target := -1.0
	if success {
		target = 1
	}
	u.Satisfaction += .1 * (float32(target) - u.Satisfaction)
	if rate == 0 {
		return
	}
	if u.Rewards == nil {
		u.Rewards = make(map[string]float64)
	}
	q := u.Rewards[category]
	u.Rewards[category] = q + rate*(target-q)
}

func (u *User) Leave() {
	u.stopSequence()
	u.Active = false
	u.VisitStart = time.Time{}
	u.Pending = ""
	u.Vars["session"] = map[string]any{}
}

func (u *User) Reconcile() {
	u.Leave()
	u.Goal, u.Reason = "", ""
	u.Rewards = nil
	u.Habit, u.Satisfaction, u.Churned = 0, 0, false
	u.Vars["memory"] = map[string]any{}
	u.Registered = u.Imported
	u.Token, u.Refresh, u.Cookies, u.Expires = "", "", nil, time.Time{}
	u.Blocked = map[string]bool{}
}

func (u *User) Block(decision string) {
	if u.Sequence != nil && u.Sequence.Name == decision {
		u.Sequence = nil
	}
	if u.Blocked == nil {
		u.Blocked = map[string]bool{}
	}
	u.Blocked[decision] = true
	u.Pending = ""
}
