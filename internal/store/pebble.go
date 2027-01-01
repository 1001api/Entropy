package store

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	mathrand "math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/simulation"
	"github.com/cockroachdb/pebble/v2"
	"golang.org/x/sync/errgroup"
)

// One Pebble lock per world. Only ephemeral directories created here may be removed.
type Local struct {
	DB           *pebble.DB
	temporary    string
	staging      string
	Population   int
	World        World
	Config       *config.Config
	OpenSessions atomic.Int64
	Runtime      Runtime
	stateMu      sync.RWMutex
	resumeAt     time.Time
	skip         bool
	schedule     Schedule
	shared       []bool
	readers      int
	decisions    []DecisionCount
	resetOnStart bool
}

func (l *Local) DashboardState() (World, *config.Config, int) {
	l.stateMu.RLock()
	defer l.stateMu.RUnlock()
	return l.World, l.Config, l.Population
}

// Freeze anchors the displayed simulation clock after workers drain.
func (l *Local) Freeze(at time.Time) {
	l.stateMu.Lock()
	defer l.stateMu.Unlock()
	world := l.World
	if world.Wall.IsZero() {
		return
	}
	l.World = World{Seed: world.Seed, Wall: at, Virtual: world.At(at)}
}

// ResumeAt excludes the paused wall interval from virtual time and due-time aging.
func (l *Local) ResumeAt(at time.Time) {
	l.stateMu.Lock()
	defer l.stateMu.Unlock()
	l.resumeAt = at
}

// SkipAt is used only after the worker drains.
func (l *Local) SkipAt(at time.Time) {
	l.stateMu.Lock()
	defer l.stateMu.Unlock()
	l.resumeAt, l.skip = at, true
}

// ResetOnStart requests a fresh world for the next Prepare only, after workers and readers drain.
func (l *Local) ResetOnStart() {
	l.stateMu.Lock()
	defer l.stateMu.Unlock()
	l.resetOnStart = true
}

// Suppress routine WAL discovery messages while preserving storage errors.
type localLogger struct{ pebble.Logger }

func (localLogger) Infof(string, ...any) {}

func OpenLocal(root, name string, create, temporary bool) (*Local, error) {
	if create {
		if err := os.MkdirAll(root, 0700); err != nil {
			return nil, err
		}
	}
	dir := filepath.Join(root, "world-"+base64.RawURLEncoding.EncodeToString([]byte(name)))
	l := &Local{}
	if temporary {
		var err error
		dir, err = os.MkdirTemp(root, "temp-")
		if err != nil {
			return nil, err
		}
		l.temporary = dir
	} else if create {
		if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
			return nil, err
		}
	}
	// Leave room for arrival bursts while previous memtables flush.
	db, err := pebble.Open(dir, &pebble.Options{
		MemTableSize: 32 << 20, MemTableStopWritesThreshold: 4,
		ErrorIfNotExists: !create, Logger: localLogger{pebble.DefaultLogger},
	})
	if err != nil {
		if temporary {
			os.RemoveAll(dir)
		}
		return nil, fmt.Errorf("cannot open Pebble world (check path and active runs): %w", err)
	}
	l.DB = db
	// Only the holder of the world lock may discard abandoned staging files.
	l.staging = filepath.Join(dir, ".entropy-prepare")
	if err := os.RemoveAll(l.staging); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

func (l *Local) Close() error {
	if err := l.DB.Close(); err != nil {
		return err
	}
	if l.temporary != "" {
		return os.RemoveAll(l.temporary)
	}
	return nil
}

type LocalUser struct {
	User                simulation.User
	Enabled             bool
	Generation, Session int64
	Due, Retry, Started time.Time
	NaturalDue          time.Time `json:",omitzero"`
}

type Intent struct {
	Step, Iteration   int
	Version           string
	Action, Key, Hash string
	Generation        int64
}

type LocalSession struct {
	UserID  int64      `json:"user_id"`
	ID      int64      `json:"session_id"`
	Started time.Time  `json:"started_at"`
	Ended   *time.Time `json:"ended_at"`
}

type localMeta struct {
	Overrides map[string]config.EventOverride `json:",omitempty"`
	History   bool
	World
	Version int
	Count   int
}

func (l *Local) readMeta(m *localMeta) error {
	if err := l.get([]byte("meta"), m); err != nil {
		return err
	}
	if m.Version != 1 {
		return errors.New("unsupported Pebble world version")
	}
	return nil
}

func userKey(prefix string, id int64) []byte { return fmt.Appendf(nil, "%s/%020d", prefix, id) }

func put(b *pebble.Batch, k []byte, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return b.Set(k, data, nil)
}

func (l *Local) get(key []byte, dst any) error {
	v, closer, err := l.DB.Get(key)
	if err != nil {
		return err
	}
	defer closer.Close()
	return json.Unmarshal(v, dst)
}

func (l *Local) User(id int64) (LocalUser, error) {
	var u LocalUser
	err := l.get(userKey("u", id), &u)
	if err == nil && (u.User.ID != id || u.Generation < 1) {
		return LocalUser{}, errors.New("invalid Pebble visitor")
	}
	return u, err
}

func (l *Local) Pending(id int64) (*Intent, error) {
	var intent Intent
	err := l.get(userKey("i", id), &intent)
	if errors.Is(err, pebble.ErrNotFound) {
		return nil, nil
	}
	return &intent, err
}

func (l *Local) BeginWrite(c *config.Config, s *Step) error {
	e := s.Event
	intent := Intent{Generation: e.Generation, Action: e.Action, Step: e.Step, Iteration: e.Iteration, Version: c.Actions[e.Action].Version, Hash: fingerprint(c, e.Action, e.Step)}
	if intent.Hash != "" {
		intent.Key = rand.Text()
	}
	s.User.IdempotencyKey = intent.Key
	data, err := json.Marshal(intent)
	if err != nil {
		return err
	}
	return l.DB.Set(userKey("i", e.UserID), data, pebble.Sync)
}

func (i *Intent) Matches(c *config.Config, action string) bool {
	return i.Action == action && i.Key != "" && i.Hash != "" && i.Version == c.Actions[action].Version && i.Hash == fingerprint(c, action, i.Step)
}

func (u *LocalUser) session(b *pebble.Batch, ended *time.Time) error {
	key := fmt.Appendf(nil, "s/%020d/%020d", u.Started.UnixNano(), u.User.ID)
	row := LocalSession{u.User.ID, u.Session, u.Started, ended}
	if ended != nil {
		u.Session = 0
		u.Started = time.Time{}
	}
	return put(b, key, row)
}

// Backfill retained events once. Generation keys make interrupted upgrades repeatable.
func (l *Local) indexHistory(ctx context.Context) error {
	it, err := l.DB.NewIter(&pebble.IterOptions{LowerBound: []byte("e/"), UpperBound: []byte("e0")})
	if err != nil {
		return err
	}
	defer it.Close()
	b := l.DB.NewBatch()
	defer b.Close()
	for ok := it.First(); ok; ok = it.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var e metrics.Event
		if err := json.Unmarshal(it.Value(), &e); err != nil {
			return err
		}
		if err := b.Set(historyKey(e), it.Value(), nil); err != nil {
			return err
		}
		if b.Count() >= 4096 {
			if err := b.Commit(pebble.Sync); err != nil {
				return err
			}
			b.Reset()
		}
	}
	if err := it.Error(); err != nil {
		return err
	}
	return b.Commit(pebble.Sync)
}

func historyKey(e metrics.Event) []byte {
	return fmt.Appendf(nil, "h/%020d/%020d", e.UserID, e.Generation)
}

func (a *Activity) recordLocal(b *pebble.Batch, e metrics.Event) error {
	a.add(e)
	e.Endpoint, _, _ = strings.Cut(e.Endpoint, "?")
	if strings.Contains(e.Endpoint, "://") {
		return errors.New("invalid endpoint template")
	}
	key := fmt.Appendf(nil, "e/%020d/%020d/%020d", e.Wall.UnixNano(), e.UserID, e.Generation)
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err = b.Set(key, data, nil); err != nil {
		return err
	}
	return b.Set(historyKey(e), data, nil)
}

type LocalResult struct {
	User        *LocalUser
	Event       metrics.Event
	ClearIntent bool
}

// Each visitor remains exclusively owned by its result until the batch commits.
func (l *Local) Save(results ...LocalResult) error {
	b := l.DB.NewBatch()
	defer b.Close()
	activity, err := l.Activity()
	if err != nil {
		return err
	}
	var opened int64
	for _, result := range results {
		u, e := result.User, result.Event
		previous := u.Session
		if e.Action == "wake" {
			u.Session, u.Started = e.Generation, e.Wall
			e.SessionID = u.Session
			if err := u.session(b, nil); err != nil {
				return err
			}
		} else if !u.User.Active && u.Session != 0 {
			if err := u.session(b, &e.Wall); err != nil {
				return err
			}
		}
		if result.ClearIntent {
			if err := b.Delete(userKey("i", e.UserID), nil); err != nil {
				return err
			}
		}
		if err := activity.recordLocal(b, e); err != nil {
			return err
		}
		if err := put(b, userKey("u", u.User.ID), u); err != nil {
			return err
		}

		if previous == 0 && u.Session != 0 {
			opened++
		} else if previous != 0 && u.Session == 0 {
			opened--
		}
	}
	if err := put(b, []byte("activity"), activity); err != nil {
		return err
	}
	if err := b.Commit(pebble.Sync); err != nil {
		return err
	}
	l.stateMu.Lock()
	for _, r := range results {
		a := r.User.Appointment()
		if a.ID > 0 && a.ID <= int64(l.schedule.Len()) {
			*l.writable(int(a.ID - 1)) = a
		}
		if len(l.decisions) > 0 && !r.Event.Wall.IsZero() {
			second := r.Event.Wall.Unix()
			bin := &l.decisions[(second%HistorySeconds+HistorySeconds)%HistorySeconds]
			if bin.Second != second {
				*bin = DecisionCount{Second: second}
			}
			bin.Count++
		}
	}
	l.stateMu.Unlock()
	l.OpenSessions.Add(opened)
	return nil
}

func (l *Local) loadChunk(ctx context.Context, c *config.Config, m localMeta, base int, visitors []LocalUser) error {
	group, genCtx := errgroup.WithContext(ctx)
	group.SetLimit(runtime.GOMAXPROCS(0))
	for offset := 0; offset < len(visitors); offset += 128 {
		group.Go(func() error {
			end := min(offset+128, len(visitors))
			if base < m.Count {
				return l.readVisitors(genCtx, int64(base+offset+1), visitors[offset:end])
			}
			for i := offset; i < end; i++ {
				if err := genCtx.Err(); err != nil {
					return err
				}
				id := int64(base + i + 1)
				u, err := simulation.NewUser(c, id, m.Seed)
				if err != nil {
					return err
				}
				due := m.Wall.Add(simulation.Delay(u.FirstVisit(c, m.Virtual), c.Scale))
				visitors[i] = LocalUser{User: u, Generation: 1, Enabled: true, Due: due}
				visitors[i].ScheduleEvent(m.World, c, m.Wall)
			}
			return nil
		})
	}
	return group.Wait()
}

func (l *Local) Prepare(ctx context.Context, c *config.Config, initial World, schedule func(*LocalUser, *Intent)) (World, error) {
	now := initial.Wall
	l.stateMu.Lock()
	resumeAt, frozen, reset := l.resumeAt, l.World, l.resetOnStart
	skip := l.skip
	l.resumeAt, l.resetOnStart, l.skip = time.Time{}, false, false
	l.stateMu.Unlock()
	var pauseShift, advance time.Duration
	if skip {
		// Retry-After is a wall deadline and cannot be reached by jumping the simulation clock.
		var next time.Time
		for i := range l.schedule.Len() {
			a := l.schedule.At(i)
			if !a.Churned && !a.Retry && (next.IsZero() || a.Due.Before(next)) {
				next = a.Due
			}
		}
		advance = max(0, next.Sub(frozen.Wall))
	}
	if !resumeAt.IsZero() {
		now = resumeAt
		pauseShift = max(0, now.Sub(frozen.Wall))
	}
	if now.IsZero() {
		now = time.Now()
		initial = World{Seed: mathrand.Int64(), Wall: now, Virtual: now}
	}
	initial.Scale = c.Scale
	b := l.DB.NewBatch()
	defer b.Close()
	var m localMeta
	err := l.readMeta(&m)
	if err != nil && !errors.Is(err, pebble.ErrNotFound) {
		return World{}, err
	}
	if reset || errors.Is(err, pebble.ErrNotFound) {
		m = localMeta{World: initial, Version: 1, History: true}
	}
	// Restore manual occurrences on a private copy. A live control supplies a newer override.
	if len(m.Overrides) > 0 {
		next := *c
		next.Events = slices.Clone(c.Events)
		for i := range next.Events {
			e := &next.Events[i]
			if e.Override.SkipBefore.IsZero() {
				e.Override = m.Overrides[e.Name]
			}
		}
		c = &next
	}
	m.Overrides = map[string]config.EventOverride{}
	for _, e := range c.Events {
		if !e.Override.SkipBefore.IsZero() {
			m.Overrides[e.Name] = e.Override
		}
	}
	var activity Activity
	if reset {
		activity = Activity{Actions: map[string]int64{}, Visitors: []RecentVisitor{}}
	} else {
		if !m.History {
			if err := l.indexHistory(ctx); err != nil {
				return World{}, err
			}
			m.History = true
		}
		activity, err = l.loadActivity(ctx)
		if err != nil {
			return World{}, err
		}
	}
	var open int64
	oldScale := m.Scale
	if !resumeAt.IsZero() {
		m.Virtual = frozen.Virtual.Add(time.Duration(float64(advance) * oldScale))
	} else {
		m.Virtual = m.At(now)
	}
	m.Wall, m.Scale = now, c.Scale
	staged := population{dir: l.staging}
	defer staged.close()
	appointments := newSchedule(c.Size)
	intents, err := l.DB.NewIter(&pebble.IterOptions{LowerBound: []byte("i/"), UpperBound: []byte("i0")})
	if err != nil {
		return World{}, err
	}
	defer intents.Close()
	intents.First()
	// Publish new IDs first as before. Each range is sorted independently.
	for _, ids := range [][2]int{{m.Count, c.Size}, {0, m.Count}} {
		for base := ids[0]; base < ids[1]; base += 4096 {
			visitors := make([]LocalUser, min(4096, ids[1]-base))
			if err := l.loadChunk(ctx, c, m, base, visitors); err != nil {
				return World{}, err
			}
			for i := range visitors {
				if err := ctx.Err(); err != nil {
					return World{}, err
				}
				u := &visitors[i]
				id := u.User.ID
				if id > int64(m.Count) {
					if err := staged.user(u); err != nil {
						return World{}, err
					}
					appointments.set(int(id-1), u.Appointment())
					schedule(u, nil)
					continue
				}
				enabled := id <= int64(c.Size)
				if !enabled && !u.Enabled {
					continue
				}
				u.User.Resume(c, m.Virtual)
				if !enabled {
					u.User.Leave()
				}
				if !u.User.Active && u.Session != 0 {
					if err := u.session(b, &now); err != nil {
						return World{}, err
					}
				}
				pending, err := nextIntent(intents, id)
				if err != nil {
					return World{}, err
				}
				if pending != nil {
					if pending.Generation != u.Generation {
						return World{}, errors.New("mismatched Pebble intent generation")
					}
					if !u.User.Active || !pending.Matches(c, pending.Action) {
						u.User.Block(pending.Action)
						e := metrics.Event{UserID: id, Generation: u.Generation, SessionID: u.Session, Action: pending.Action, Step: pending.Step, Iteration: pending.Iteration, Method: simulation.RequestAction(c, pending.Action, pending.Step).Method, Endpoint: simulation.RequestAction(c, pending.Action, pending.Step).Path, Outcome: "uncertain", Wall: now, Virtual: m.Virtual}
						if err := activity.recordLocal(b, e); err != nil {
							return World{}, err
						}
						if err := b.Delete(userKey("i", id), nil); err != nil {
							return World{}, err
						}
						pending = nil
					}
				}
				u.Enabled = enabled
				if u.User.Churned {
					if enabled {
						appointments.set(int(id-1), u.Appointment())
					}
					if err := staged.user(u); err != nil {
						return World{}, err
					}
					continue
				}
				// Keep already-due responses on skip. Recompute future ones from the displaced visit.
				if !u.NaturalDue.IsZero() && u.Due.Add(pauseShift-advance).After(now) {
					u.Due = u.NaturalDue
				}
				u.NaturalDue = time.Time{}
				if !resumeAt.IsZero() {
					u.Due = u.Due.Add(pauseShift - advance)
				}
				if pending == nil {
					u.Generation++
				}
				if pending != nil {
					// Reuse the interrupted decision's random draw. Arrival would advance the sequence.
					u.Due = now
				} else if !resumeAt.IsZero() && !u.Due.After(now) {
					u.Due = now
				} else if !u.Due.After(now) {
					u.Due = now.Add(simulation.Delay(u.User.Arrival(c, m.Virtual), c.Scale))
				} else {
					u.Due = now.Add(simulation.Delay(u.Due.Sub(now), c.Scale/oldScale))
				}
				if enabled && pending == nil {
					u.ScheduleEvent(m.World, c, now)
				}
				if u.Retry.After(u.Due) {
					u.Due = u.Retry
				}
				if err := staged.user(u); err != nil {
					return World{}, err
				}
				if enabled {
					if u.Session != 0 {
						open++
					}
					appointments.set(int(id-1), u.Appointment())
					schedule(u, pending)
				}
			}
		}
		if err := staged.finish(); err != nil {
			return World{}, err
		}
	}
	if err := put(b, []byte("activity"), activity); err != nil {
		return World{}, err
	}
	m.Count = max(c.Size, m.Count)
	if err := put(b, []byte("meta"), m); err != nil {
		return World{}, err
	}
	if err := ctx.Err(); err != nil {
		return World{}, err
	}
	if err := staged.commit(ctx, l.DB, b, reset); err != nil {
		return World{}, err
	}
	l.stateMu.Lock()
	if reset {
		l.Runtime = Runtime{}
	}
	l.schedule = appointments
	l.shared = make([]bool, len(appointments.pages))
	if reset || l.decisions == nil {
		l.decisions = make([]DecisionCount, HistorySeconds)
	}
	l.Population = c.Size
	l.World, l.Config = m.World, c
	l.stateMu.Unlock()
	l.OpenSessions.Store(open)
	return m.World, nil
}

func (l *Local) Reconcile(ctx context.Context) error {
	var m localMeta
	if err := l.readMeta(&m); err != nil {
		return err
	}
	b := l.DB.NewBatch()
	defer b.Close()
	staged := population{dir: l.staging}
	defer staged.close()
	now := time.Now()
	for base := 0; base < m.Count; base += 128 {
		visitors := make([]LocalUser, min(128, m.Count-base))
		if err := l.readVisitors(ctx, int64(base+1), visitors); err != nil {
			return err
		}
		for i := range visitors {
			u := &visitors[i]
			u.User.Reconcile()
			u.Generation++
			u.Due, u.Retry, u.NaturalDue = now, now, time.Time{}
			if u.Session != 0 {
				if err := u.session(b, &now); err != nil {
					return err
				}
			}
			if err := staged.user(u); err != nil {
				return err
			}
			if err := b.Delete(userKey("i", u.User.ID), nil); err != nil {
				return err
			}
		}
	}
	return staged.commit(ctx, l.DB, b, false)
}

func (l *Local) Unblock(id int64, action string) error {
	var m localMeta
	if err := l.readMeta(&m); err != nil {
		return err
	}
	u, err := l.User(id)
	if err != nil {
		return err
	}
	pending, err := l.Pending(id)
	if err != nil {
		return err
	}
	if pending != nil || !u.User.Blocked[action] {
		return errors.New("no matching blocked action or visitor has a pending write")
	}
	delete(u.User.Blocked, action)
	b := l.DB.NewBatch()
	defer b.Close()
	if err := put(b, userKey("u", id), &u); err != nil {
		return err
	}
	return b.Commit(pebble.Sync)
}

// Local reports use the same six-hour window as the underlying event history.
// Keep open sessions even when their start predates the window.
func (l *Local) Prune(ctx context.Context, now time.Time) error {
	cutoff := now.Add(-6 * time.Hour)
	if err := l.DB.DeleteRange([]byte("e/"), userKey("e", cutoff.UnixNano()), pebble.Sync); err != nil {
		return err
	}
	it, err := l.DB.NewIter(&pebble.IterOptions{LowerBound: []byte("s/"), UpperBound: userKey("s", cutoff.UnixNano())})
	if err != nil {
		return err
	}
	defer it.Close()
	b := l.DB.NewBatch()
	defer b.Close()
	for ok := it.First(); ok; ok = it.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var session LocalSession
		if err := json.Unmarshal(it.Value(), &session); err != nil {
			return err
		}
		if session.Ended != nil && session.Ended.Before(cutoff) {
			if err := b.Delete(it.Key(), nil); err != nil {
				return err
			}
			if b.Count() >= 10000 {
				break
			}
		}
	}
	if err := it.Error(); err != nil {
		return err
	}
	if b.Count() == 0 {
		return nil
	}
	return b.Commit(pebble.Sync)
}
